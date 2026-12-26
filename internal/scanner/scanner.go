package scanner

import (
	"context"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"

	"github.com/sonora-music/sonora/internal/config"
	"github.com/sonora-music/sonora/internal/db"
	"github.com/sonora-music/sonora/internal/media"
	"github.com/sonora-music/sonora/internal/metadata"
)

// Status describes the live state of the library scanner.
type Status struct {
	Scanning      bool   `json:"scanning"`
	ScannedFiles  int    `json:"scannedFiles"`
	AddedOrUpdated int   `json:"addedOrUpdated"`
	RemovedFiles  int    `json:"removedFiles"`
	ErrorCount    int    `json:"errorCount"`
	LastScanAt    int64  `json:"lastScanAt"`
	LastDurationMs int64 `json:"lastDurationMs"`
	CurrentFile   string `json:"currentFile,omitempty"`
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

// TriggerAsync starts a scan if one is not already running.
func (s *Scanner) TriggerAsync(ctx context.Context, full bool) bool {
	s.mu.Lock()
	if s.status.Scanning {
		s.mu.Unlock()
		return false
	}
	s.status.Scanning = true
	s.mu.Unlock()

	go func() {
		s.runScan(ctx, full)
	}()
	return true
}

func (s *Scanner) runScan(ctx context.Context, full bool) {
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

	if _, err := os.Stat(s.cfg.MusicDir); os.IsNotExist(err) {
		log.Printf("[scanner] music directory does not exist yet: %s", s.cfg.MusicDir)
		return
	}

	indexed, err := s.db.GetIndexedFiles()
	if err != nil {
		log.Printf("[scanner] failed reading indexed files: %v", err)
		return
	}

	seen := make(map[string]bool, len(indexed))
	folderArtCache := make(map[string][2]string) // dir -> [artID, dominantColor]

	err = filepath.WalkDir(s.cfg.MusicDir, func(path string, d fs.DirEntry, walkErr error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if walkErr != nil {
			return nil
		}
		if d.IsDir() {
			// Skip hidden directories
			if d.Name() != "." && len(d.Name()) > 1 && d.Name()[0] == '.' {
				return filepath.SkipDir
			}
			return nil
		}
		if !media.IsAudioFile(path) {
			return nil
		}

		info, err := d.Info()
		if err != nil {
			return nil
		}
		seen[path] = true
		mtime := info.ModTime().Unix()

		s.mu.Lock()
		s.status.ScannedFiles++
		s.status.CurrentFile = filepath.Base(path)
		s.mu.Unlock()

		if !full {
			if prevMtime, ok := indexed[path]; ok && prevMtime == mtime {
				return nil
			}
		}

		if err := s.indexFile(ctx, path, info.Size(), mtime, folderArtCache); err != nil {
			log.Printf("[scanner] skip %s: %v", path, err)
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
		log.Printf("[scanner] walk error: %v", err)
	}

	// Prune deleted files
	var toDelete []string
	for p := range indexed {
		if !seen[p] {
			toDelete = append(toDelete, p)
		}
	}
	if len(toDelete) > 0 {
		if err := s.db.DeleteTracksByPaths(toDelete); err != nil {
			log.Printf("[scanner] prune deleted tracks: %v", err)
		} else {
			s.mu.Lock()
			s.status.RemovedFiles = len(toDelete)
			s.mu.Unlock()
		}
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

func (s *Scanner) indexFile(ctx context.Context, filePath string, size, mtime int64, folderArtCache map[string][2]string) error {
	probed, err := media.ProbeFile(ctx, s.cfg.FFprobePath, filePath, s.cfg.MusicDir)
	if err != nil {
		return err
	}

	// Resolve artwork: 1) embedded image in track, 2) cover.jpg / folder.png in same folder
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

// StartBackground runs initial scan, periodic rescans, and live filesystem watching.
func (s *Scanner) StartBackground(ctx context.Context) {
	// Initial startup scan
	s.TriggerAsync(ctx, false)

	// Periodic scan loop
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

	// Live fsnotify watcher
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
