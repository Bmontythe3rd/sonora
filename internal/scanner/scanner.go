package scanner

import (
	"context"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"

	"github.com/sonora-music/sonora/internal/auth"
	"github.com/sonora-music/sonora/internal/config"
	"github.com/sonora-music/sonora/internal/db"
	"github.com/sonora-music/sonora/internal/media"
	"github.com/sonora-music/sonora/internal/metadata"
	"github.com/sonora-music/sonora/internal/storage"
)

// Status describes the live state of the library scanner.
type Status struct {
	Scanning       bool   `json:"scanning"`
	ScannedFiles   int    `json:"scannedFiles"`
	AddedOrUpdated int    `json:"addedOrUpdated"`
	RemovedFiles   int    `json:"removedFiles"`
	ErrorCount     int    `json:"errorCount"`
	LastScanAt     int64  `json:"lastScanAt"`
	LastDurationMs int64  `json:"lastDurationMs"`
	CurrentFile    string `json:"currentFile,omitempty"`
}

type Scanner struct {
	cfg      *config.Config
	db       *db.DB
	art      *metadata.ArtworkStore
	enricher *metadata.Enricher

	mu     sync.RWMutex
	status Status
}

func New(cfg *config.Config, database *db.DB, art *metadata.ArtworkStore, enricher *metadata.Enricher) *Scanner {
	return &Scanner{
		cfg:      cfg,
		db:       database,
		art:      art,
		enricher: enricher,
	}
}

func (s *Scanner) Status() Status {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.status
}

// TriggerAsync starts a scan across the default music dir and all enabled Music Sources (NAS & local).
func (s *Scanner) TriggerAsync(ctx context.Context, full bool) bool {
	s.mu.Lock()
	if s.status.Scanning {
		s.mu.Unlock()
		return false
	}
	s.status.Scanning = true
	s.mu.Unlock()

	go func() {
		s.runScan(ctx, full, "")
	}()
	return true
}

// TriggerSourceAsync scans a single configured Music Source (e.g. an SMB NAS share) immediately.
func (s *Scanner) TriggerSourceAsync(ctx context.Context, sourceID string, full bool) bool {
	s.mu.Lock()
	if s.status.Scanning {
		s.mu.Unlock()
		return false
	}
	s.status.Scanning = true
	s.mu.Unlock()

	go func() {
		s.runScan(ctx, full, sourceID)
	}()
	return true
}

func (s *Scanner) runScan(ctx context.Context, full bool, onlySourceID string) {
	start := time.Now()
	defer func() {
		s.mu.Lock()
		s.status.Scanning = false
		s.status.CurrentFile = ""
		s.status.LastScanAt = time.Now().Unix()
		s.status.LastDurationMs = time.Since(start).Milliseconds()
		s.mu.Unlock()
	}()

	s.mu.Lock()
	s.status.ScannedFiles = 0
	s.status.AddedOrUpdated = 0
	s.status.RemovedFiles = 0
	s.status.ErrorCount = 0
	s.mu.Unlock()

	// 1. Scan default configured local MusicDir (source_id = "")
	if onlySourceID == "" {
		if _, err := os.Stat(s.cfg.MusicDir); err == nil {
			s.scanLocalDirectory(ctx, "", s.cfg.MusicDir, full)
		}
	}

	// 2. Scan all enabled Music Sources (SMB NAS shares & additional local/NFS folders)
	sources, err := s.db.ListMusicSources()
	if err != nil {
		log.Printf("[scanner] list music sources: %v", err)
	} else {
		for _, src := range sources {
			if ctx.Err() != nil {
				break
			}
			if onlySourceID != "" && src.ID != onlySourceID {
				continue
			}
			if !src.Enabled && onlySourceID == "" {
				continue
			}
			switch src.Type {
			case "smb":
				if err := s.scanSMBSource(ctx, src, full); err != nil {
					log.Printf("[scanner] SMB source %q failed: %v", src.Name, err)
					s.db.UpdateMusicSourceSyncStatus(src.ID, err.Error())
				} else {
					s.db.UpdateMusicSourceSyncStatus(src.ID, "")
				}
			case "local":
				if _, statErr := os.Stat(src.LocalPath); statErr != nil {
					msg := fmt.Sprintf("directory not accessible: %s", src.LocalPath)
					log.Printf("[scanner] local source %q: %s", src.Name, msg)
					s.db.UpdateMusicSourceSyncStatus(src.ID, msg)
				} else {
					s.scanLocalDirectory(ctx, src.ID, src.LocalPath, full)
					s.db.UpdateMusicSourceSyncStatus(src.ID, "")
				}
			}
		}
	}

	if merged, err := s.db.ConsolidateSplitAlbums(); err != nil {
		log.Printf("[scanner] consolidate split albums: %v", err)
	} else if merged > 0 {
		log.Printf("[scanner] consolidated %d split soundtrack/compilation album entries", merged)
	}

	_ = s.db.CleanupOrphans()

	st := s.Status()
	log.Printf("[scanner] completed in %dms: scanned=%d updated=%d removed=%d errors=%d",
		time.Since(start).Milliseconds(), st.ScannedFiles, st.AddedOrUpdated, st.RemovedFiles, st.ErrorCount)

	// Kick off keyless online enrichment for missing covers & artist portraits
	if s.enricher != nil && s.enricher.IsEnabled() {
		go s.enricher.RunBatch(ctx)
	}
}

func (s *Scanner) scanLocalDirectory(ctx context.Context, sourceID, rootDir string, full bool) {
	indexed, err := s.db.GetIndexedFilesBySource(sourceID)
	if err != nil {
		log.Printf("[scanner] read indexed files (%s): %v", sourceID, err)
		return
	}

	seen := make(map[string]bool, len(indexed))
	folderArtCache := make(map[string][2]string)

	err = filepath.WalkDir(rootDir, func(p string, d fs.DirEntry, walkErr error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if walkErr != nil {
			return nil
		}
		if d.IsDir() {
			if d.Name() != "." && len(d.Name()) > 1 && d.Name()[0] == '.' {
				return filepath.SkipDir
			}
			return nil
		}
		if !media.IsAudioFile(p) {
			return nil
		}

		info, err := d.Info()
		if err != nil {
			return nil
		}
		seen[p] = true
		mtime := info.ModTime().Unix()

		s.mu.Lock()
		s.status.ScannedFiles++
		s.status.CurrentFile = filepath.Base(p)
		s.mu.Unlock()

		if !full {
			if prevMtime, ok := indexed[p]; ok && prevMtime == mtime {
				return nil
			}
		}

		if err := s.indexLocalFile(ctx, sourceID, rootDir, p, info.Size(), mtime, folderArtCache); err != nil {
			log.Printf("[scanner] skip %s: %v", p, err)
			s.mu.Lock()
			s.status.ErrorCount++
			s.mu.Unlock()
			return nil
		}

		s.mu.Lock()
		s.status.AddedOrUpdated++
		s.mu.Unlock()
		return nil
	})
	if err != nil && ctx.Err() == nil {
		log.Printf("[scanner] walk %s error: %v", rootDir, err)
	}

	// Prune deleted tracks for this source only
	var toDelete []string
	for p := range indexed {
		if !seen[p] {
			toDelete = append(toDelete, p)
		}
	}
	if len(toDelete) > 0 {
		if err := s.db.DeleteTracksByPaths(toDelete); err == nil {
			s.mu.Lock()
			s.status.RemovedFiles += len(toDelete)
			s.mu.Unlock()
		}
	}
}

func safeJoinUnder(baseDir, relSlashPath string) (string, error) {
	cleanBase, err := filepath.Abs(baseDir)
	if err != nil {
		return "", err
	}
	cleanedRel := filepath.Clean(filepath.FromSlash(strings.TrimLeft(relSlashPath, `/\`)))
	if cleanedRel == "." || cleanedRel == ".." || strings.HasPrefix(cleanedRel, ".."+string(os.PathSeparator)) || filepath.IsAbs(cleanedRel) {
		return "", fmt.Errorf("unsafe relative path %q", relSlashPath)
	}
	full := filepath.Join(cleanBase, cleanedRel)
	relCheck, err := filepath.Rel(cleanBase, full)
	if err != nil || relCheck == ".." || strings.HasPrefix(relCheck, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("path escapes mirror root: %q", relSlashPath)
	}
	return full, nil
}

func (s *Scanner) scanSMBSource(ctx context.Context, src db.MusicSource, full bool) error {
	encKey := s.cfg.EncryptionKey
	if encKey == "" {
		encKey = s.cfg.JWTSecret
	}
	password, err := auth.DecryptSecretWithFallback(encKey, s.cfg.JWTSecret, "nas", src.PasswordEnc)
	if err != nil {
		return fmt.Errorf("decrypt credentials: %w", err)
	}

	sess, err := storage.DialSMB(storage.SMBConfig{
		Host:     src.Host,
		Port:     src.Port,
		Share:    src.Share,
		Subpath:  src.Subpath,
		Username: src.Username,
		Password: password,
		Domain:   src.Domain,
	})
	if err != nil {
		return err
	}
	defer sess.Close()

	indexed, err := s.db.GetIndexedFilesBySource(src.ID)
	if err != nil {
		return err
	}

	mirrorMode := src.SyncMode == "mirror"
	mirrorRoot := filepath.Join(s.cfg.NASMirrorDir(), src.ID)
	if mirrorMode {
		if err := os.MkdirAll(mirrorRoot, 0o755); err != nil {
			return err
		}
	}

	seen := make(map[string]bool, len(indexed))
	folderArtCache := make(map[string][2]string)

	walkErr := sess.WalkFiles(src.Subpath, func(entry storage.SMBEntry) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if !media.IsAudioFile(entry.Name) {
			return nil
		}

		mtime := entry.ModTime.Unix()
		var storedPath string
		if mirrorMode {
			safePath, err := safeJoinUnder(mirrorRoot, entry.RelPath)
			if err != nil {
				log.Printf("[scanner] skip unsafe SMB path %q: %v", entry.RelPath, err)
				s.recordError()
				return nil
			}
			storedPath = safePath
		} else {
			if strings.Contains(entry.RelPath, "..") {
				log.Printf("[scanner] skip unsafe SMB path %q", entry.RelPath)
				s.recordError()
				return nil
			}
			storedPath = fmt.Sprintf("smb://%s/%s", src.ID, entry.RelPath)
		}
		seen[storedPath] = true

		s.mu.Lock()
		s.status.ScannedFiles++
		s.status.CurrentFile = fmt.Sprintf("[%s] %s", src.Name, entry.Name)
		s.mu.Unlock()

		if !full {
			if prevMtime, ok := indexed[storedPath]; ok && prevMtime == mtime {
				if !mirrorMode {
					return nil
				}
				if _, statErr := os.Stat(storedPath); statErr == nil {
					return nil
				}
			}
		}

		// Copy to mirror path (permanent) or temp file (deleted immediately after ffprobe)
		var diskFile string
		if mirrorMode {
			if err := os.MkdirAll(filepath.Dir(storedPath), 0o755); err != nil {
				return nil
			}
			f, err := os.Create(storedPath)
			if err != nil {
				s.recordError()
				return nil
			}
			copyErr := sess.CopyToWriter(entry.RelPath, f)
			_ = f.Close()
			if copyErr != nil {
				_ = os.Remove(storedPath)
				s.recordError()
				return nil
			}
			_ = os.Chtimes(storedPath, entry.ModTime, entry.ModTime)
			diskFile = storedPath
		} else {
			tmpF, err := os.CreateTemp("", "sonora-smb-*"+filepath.Ext(entry.Name))
			if err != nil {
				s.recordError()
				return nil
			}
			tmpPath := tmpF.Name()
			copyErr := sess.CopyToWriter(entry.RelPath, tmpF)
			_ = tmpF.Close()
			if copyErr != nil {
				_ = os.Remove(tmpPath)
				s.recordError()
				return nil
			}
			defer os.Remove(tmpPath)
			diskFile = tmpPath
		}

		virtualPath := filepath.Join("/smb-root", filepath.FromSlash(entry.RelPath))
		probed, err := media.ProbeFileWithVirtualPath(ctx, s.cfg.FFprobePath, diskFile, virtualPath, "/smb-root")
		if err != nil {
			log.Printf("[scanner] probe SMB %s: %v", entry.RelPath, err)
			s.recordError()
			return nil
		}

		// Check sidecar .lrc lyrics on SMB share
		if probed.Lyrics == "" {
			lrcRel := strings.TrimSuffix(entry.RelPath, path.Ext(entry.RelPath)) + ".lrc"
			if b, err := sess.ReadFileBytes(lrcRel, 256*1024); err == nil && len(b) > 0 {
				probed.Lyrics = strings.TrimSpace(string(b))
			}
		}

		// Extract embedded artwork or SMB folder cover art
		var artID, dominantColor string
		if probed.HasEmbedded {
			if imgBytes, err := media.ExtractEmbeddedArt(ctx, s.cfg.FFmpegPath, diskFile); err == nil {
				if id, col, saveErr := s.art.Save(imgBytes); saveErr == nil {
					artID, dominantColor = id, col
				}
			}
		}
		if artID == "" {
			smbDir := path.Dir(entry.RelPath)
			if cached, ok := folderArtCache[smbDir]; ok {
				artID, dominantColor = cached[0], cached[1]
			} else {
				artID, dominantColor = s.findSMBFolderArtwork(sess, smbDir)
				folderArtCache[smbDir] = [2]string{artID, dominantColor}
			}
		}

		if err := s.saveProbedTrack(src.ID, storedPath, entry.Size, mtime, probed, artID, dominantColor); err != nil {
			s.recordError()
			return nil
		}

		s.mu.Lock()
		s.status.AddedOrUpdated++
		s.mu.Unlock()
		return nil
	})
	if walkErr != nil {
		return walkErr
	}

	// Prune removed SMB tracks
	var toDelete []string
	for p := range indexed {
		if !seen[p] {
			toDelete = append(toDelete, p)
			if mirrorMode {
				_ = os.Remove(p)
			}
		}
	}
	if len(toDelete) > 0 {
		if err := s.db.DeleteTracksByPaths(toDelete); err == nil {
			s.mu.Lock()
			s.status.RemovedFiles += len(toDelete)
			s.mu.Unlock()
		}
	}
	return nil
}

func (s *Scanner) findSMBFolderArtwork(sess *storage.SMBSession, smbDir string) (string, string) {
	entries, err := sess.ReadDir(smbDir)
	if err != nil {
		return "", ""
	}
	lowerMap := make(map[string]string, len(entries))
	var anyImg string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		ln := strings.ToLower(e.Name())
		fullRel := path.Join(smbDir, e.Name())
		lowerMap[ln] = fullRel
		if anyImg == "" && (strings.HasSuffix(ln, ".jpg") || strings.HasSuffix(ln, ".jpeg") || strings.HasSuffix(ln, ".png")) {
			anyImg = fullRel
		}
	}
	candidates := []string{"cover.jpg", "cover.jpeg", "cover.png", "folder.jpg", "folder.png", "front.jpg", "front.png", "album.jpg"}
	chosen := ""
	for _, c := range candidates {
		if rel, ok := lowerMap[c]; ok {
			chosen = rel
			break
		}
	}
	if chosen == "" {
		chosen = anyImg
	}
	if chosen == "" {
		return "", ""
	}
	b, err := sess.ReadFileBytes(chosen, 15*1024*1024)
	if err != nil || len(b) < 128 {
		return "", ""
	}
	id, color, err := s.art.Save(b)
	if err != nil {
		return "", ""
	}
	return id, color
}

func (s *Scanner) indexLocalFile(ctx context.Context, sourceID, rootDir, filePath string, size, mtime int64, folderArtCache map[string][2]string) error {
	probed, err := media.ProbeFile(ctx, s.cfg.FFprobePath, filePath, rootDir)
	if err != nil {
		return err
	}

	var artID, dominantColor string
	if probed.HasEmbedded {
		if imgBytes, err := media.ExtractEmbeddedArt(ctx, s.cfg.FFmpegPath, filePath); err == nil {
			if id, col, saveErr := s.art.Save(imgBytes); saveErr == nil {
				artID, dominantColor = id, col
			}
		}
	}
	if artID == "" {
		dir := filepath.Dir(filePath)
		if cached, ok := folderArtCache[dir]; ok {
			artID, dominantColor = cached[0], cached[1]
		} else {
			artID, dominantColor = s.art.FindFolderArtwork(dir)
			folderArtCache[dir] = [2]string{artID, dominantColor}
		}
	}

	return s.saveProbedTrack(sourceID, filePath, size, mtime, probed, artID, dominantColor)
}

func (s *Scanner) saveProbedTrack(sourceID, filePath string, size, mtime int64, probed *media.ProbedTrack, artID, dominantColor string) error {
	albumArtistName := probed.AlbumArtist
	if albumArtistName == "" {
		albumArtistName = probed.Artist
	}
	albumArtistID, err := s.db.UpsertArtist(albumArtistName)
	if err != nil {
		return err
	}
	trackArtistID := albumArtistID
	if probed.Artist != "" && probed.Artist != albumArtistName {
		if id, err := s.db.UpsertArtist(probed.Artist); err == nil {
			trackArtistID = id
		}
	}

	albumID, err := s.db.UpsertAlbum(albumArtistID, probed.Album, probed.Year, probed.Genre, artID, dominantColor)
	if err != nil {
		return err
	}

	track := &db.Track{
		AlbumID:     albumID,
		ArtistID:    trackArtistID,
		AlbumArtist: albumArtistName,
		Title:       probed.Title,
		TrackNumber: probed.TrackNumber,
		DiscNumber:  probed.DiscNumber,
		DurationSec: probed.DurationSec,
		Year:        probed.Year,
		Genre:       probed.Genre,
		FilePath:    filePath,
		SourceID:    sourceID,
		FileSize:    size,
		FileMtime:   mtime,
		Format:      probed.Format,
		Codec:       probed.Codec,
		Bitrate:     probed.Bitrate,
		SampleRate:  probed.SampleRate,
		BitDepth:    probed.BitDepth,
		Channels:    probed.Channels,
		ArtworkID:   artID,
		Lyrics:      probed.Lyrics,
	}
	return s.db.UpsertTrack(track)
}

func (s *Scanner) recordError() {
	s.mu.Lock()
	s.status.ErrorCount++
	s.mu.Unlock()
}

// StartBackground runs initial scan, periodic rescans, and live filesystem watching.
func (s *Scanner) StartBackground(ctx context.Context) {
	s.TriggerAsync(ctx, false)

	if s.cfg.ScanIntervalMin > 0 {
		go func() {
			ticker := time.NewTicker(time.Duration(s.cfg.ScanIntervalMin) * time.Minute)
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					s.TriggerAsync(ctx, false)
				}
			}
		}()
	}

	if s.cfg.WatchMusicDir {
		go s.watchLoop(ctx)
	}
}

func (s *Scanner) watchLoop(ctx context.Context) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		log.Printf("[watcher] init failed: %v", err)
		return
	}
	defer watcher.Close()

	addRecursive := func(root string) {
		_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err == nil && d.IsDir() {
				if d.Name() != "." && len(d.Name()) > 1 && d.Name()[0] == '.' {
					return filepath.SkipDir
				}
				_ = watcher.Add(p)
			}
			return nil
		})
	}
	addRecursive(s.cfg.MusicDir)

	var timer *time.Timer
	scheduleScan := func() {
		if timer != nil {
			timer.Stop()
		}
		timer = time.AfterFunc(4*time.Second, func() {
			s.TriggerAsync(ctx, false)
		})
	}

	for {
		select {
		case <-ctx.Done():
			return
		case ev, ok := <-watcher.Events:
			if !ok {
				return
			}
			if ev.Op&fsnotify.Create != 0 {
				if info, err := os.Stat(ev.Name); err == nil && info.IsDir() {
					addRecursive(ev.Name)
				}
			}
			if ev.Op&(fsnotify.Create|fsnotify.Write|fsnotify.Remove|fsnotify.Rename) != 0 {
				scheduleScan()
			}
		case _, ok := <-watcher.Errors:
			if !ok {
				return
			}
		}
	}
}
