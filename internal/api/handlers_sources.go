package api

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/sonora-music/sonora/internal/auth"
	"github.com/sonora-music/sonora/internal/db"
	"github.com/sonora-music/sonora/internal/media"
	"github.com/sonora-music/sonora/internal/storage"
)

type sourcePayload struct {
	Name      string `json:"name"`
	Type      string `json:"type"`     // "smb" or "local"
	SyncMode  string `json:"syncMode"` // "stream" or "mirror"
	LocalPath string `json:"localPath"`
	Host      string `json:"host"`
	Port      int    `json:"port"`
	Share     string `json:"share"`
	Subpath   string `json:"subpath"`
	Username  string `json:"username"`
	Password  string `json:"password"`
	Domain    string `json:"domain"`
	Enabled   *bool  `json:"enabled"`
	ScanNow   *bool  `json:"scanNow"`
}

func (s *Server) handleListSources(w http.ResponseWriter, r *http.Request) {
	sources, err := s.db.ListMusicSources()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list music sources")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"sources":    sources,
		"defaultDir": s.cfg.MusicDir,
	})
}

func (s *Server) handleTestSource(w http.ResponseWriter, r *http.Request) {
	var req sourcePayload
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if strings.EqualFold(req.Type, "smb") {
		if req.Port != 0 && req.Port != 445 && req.Port != 139 {
			writeError(w, http.StatusBadRequest, "SMB port must be 445 or 139")
			return
		}
		count, err := storage.TestSMB(storage.SMBConfig{
			Host:     req.Host,
			Port:     req.Port,
			Share:    req.Share,
			Subpath:  req.Subpath,
			Username: req.Username,
			Password: req.Password,
			Domain:   req.Domain,
		})
		if err != nil {
			log.Printf("[sources] SMB test failed for %s/%s: %v", req.Host, req.Share, err)
			writeError(w, http.StatusBadRequest, "failed to connect to SMB share (check host, share name, credentials, and firewall)")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":      true,
			"message": fmt.Sprintf("Connected to \\\\%s\\%s (%d top-level entries found)", req.Host, req.Share, count),
		})
		return
	}

	p := strings.TrimSpace(req.LocalPath)
	if p == "" {
		writeError(w, http.StatusBadRequest, "directory path is required")
		return
	}
	entries, err := os.ReadDir(p)
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("cannot access %s: %v", p, err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"message": fmt.Sprintf("Directory accessible (%d top-level entries found)", len(entries)),
	})
}

func (s *Server) handleCreateSource(w http.ResponseWriter, r *http.Request) {
	var req sourcePayload
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		writeError(w, http.StatusBadRequest, "source name is required")
		return
	}

	srcType := strings.ToLower(strings.TrimSpace(req.Type))
	if srcType == "smb" {
		if strings.TrimSpace(req.Host) == "" || strings.TrimSpace(req.Share) == "" {
			writeError(w, http.StatusBadRequest, "NAS host and share name are required")
			return
		}
		if req.Port != 0 && req.Port != 445 && req.Port != 139 {
			writeError(w, http.StatusBadRequest, "SMB port must be 445 or 139")
			return
		}
	} else {
		srcType = "local"
		if strings.TrimSpace(req.LocalPath) == "" {
			writeError(w, http.StatusBadRequest, "local or mounted path is required")
			return
		}
	}

	pwEnc, err := auth.EncryptSecretWithPurpose(s.encryptionKey(), "nas", req.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to encrypt NAS credentials")
		return
	}

	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}

	created, err := s.db.CreateMusicSource(&db.MusicSource{
		Name:        req.Name,
		Type:        srcType,
		SyncMode:    req.SyncMode,
		LocalPath:   req.LocalPath,
		Host:        req.Host,
		Port:        req.Port,
		Share:       req.Share,
		Subpath:     req.Subpath,
		Username:    req.Username,
		PasswordEnc: pwEnc,
		Domain:      req.Domain,
		Enabled:     enabled,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save music source")
		return
	}

	scanNow := true
	if req.ScanNow != nil {
		scanNow = *req.ScanNow
	}
	if scanNow && enabled {
		s.scanner.TriggerSourceAsync(context.Background(), created.ID, false)
	}

	writeJSON(w, http.StatusCreated, map[string]any{"source": created})
}

func (s *Server) handleUpdateSource(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req sourcePayload
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	pwEnc := ""
	if req.Password != "" {
		var err error
		pwEnc, err = auth.EncryptSecretWithPurpose(s.encryptionKey(), "nas", req.Password)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to encrypt password")
			return
		}
	}
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}

	updated, err := s.db.UpdateMusicSource(&db.MusicSource{
		ID:          id,
		Name:        req.Name,
		Type:        req.Type,
		SyncMode:    req.SyncMode,
		LocalPath:   req.LocalPath,
		Host:        req.Host,
		Port:        req.Port,
		Share:       req.Share,
		Subpath:     req.Subpath,
		Username:    req.Username,
		PasswordEnc: pwEnc,
		Domain:      req.Domain,
		Enabled:     enabled,
	})
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "music source not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update music source")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"source": updated})
}

func (s *Server) handleScanSource(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, err := s.db.GetMusicSource(id); err != nil {
		writeError(w, http.StatusNotFound, "music source not found")
		return
	}
	full := r.URL.Query().Get("full") == "true" || r.URL.Query().Get("full") == "1"
	started := s.scanner.TriggerSourceAsync(context.Background(), id, full)
	writeJSON(w, http.StatusAccepted, map[string]any{
		"started": started,
		"status":  s.scanner.Status(),
	})
}

func (s *Server) handleDeleteSource(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.db.DeleteMusicSource(id); err != nil {
		if err == sql.ErrNoRows {
			writeError(w, http.StatusNotFound, "music source not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to delete music source")
		return
	}
	// Clean up mirrored files if this source used mirror mode
	_ = os.RemoveAll(filepath.Join(s.cfg.NASMirrorDir(), id))
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// streamSMBTrack serves a track directly from a configured SMB2/3 NAS share
// (HTTP Range direct streaming or cached FFmpeg transcoding).
func (s *Server) streamSMBTrack(
	w http.ResponseWriter,
	r *http.Request,
	track *db.Track,
	wantOriginal bool,
	targetFmt string,
	bitrate int,
	offsetSec float64,
) {
	prefix := "smb://" + track.SourceID + "/"
	relPath := strings.TrimPrefix(track.FilePath, prefix)

	src, err := s.db.GetMusicSource(track.SourceID)
	if err != nil {
		writeError(w, http.StatusNotFound, "NAS music source no longer configured")
		return
	}
	password, err := auth.DecryptSecretWithFallback(s.encryptionKey(), s.cfg.JWTSecret, "nas", src.PasswordEnc)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to decrypt NAS credentials")
		return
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
		writeError(w, http.StatusBadGateway, "unable to reach NAS share: "+err.Error())
		return
	}
	defer sess.Close()

	// Direct play over SMB2/3 with full HTTP byte-range seeking (zero local disk copy!)
	if wantOriginal && offsetSec <= 0 && media.CanDirectPlay(track.Format, track.Codec) {
		smbFile, info, err := sess.OpenReadSeeker(relPath)
		if err != nil {
			writeError(w, http.StatusNotFound, "track not found on NAS share")
			return
		}
		defer smbFile.Close()
		s.transcoder.ServeDirectReader(w, r, info.Name(), info.ModTime(), track.Format, smbFile)
		return
	}

	// For transcoded / seeked streams, stage the active track into a bounded LRU cache
	cacheDir := s.cfg.NASCacheDir()
	_ = os.MkdirAll(cacheDir, 0o755)
	cachedPath := filepath.Join(cacheDir, track.ID+"."+track.Format)
	if _, err := os.Stat(cachedPath); os.IsNotExist(err) {
		tmpPath := cachedPath + ".part"
		f, err := os.Create(tmpPath)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to stage NAS track")
			return
		}
		copyErr := sess.CopyToWriter(relPath, f)
		_ = f.Close()
		if copyErr != nil {
			_ = os.Remove(tmpPath)
			writeError(w, http.StatusBadGateway, "failed to read track from NAS")
			return
		}
		_ = os.Rename(tmpPath, cachedPath)
		go pruneDirToBytes(cacheDir, 1024*1024*1024) // keep NAS playback cache under 1 GB
	}

	if err := s.transcoder.StreamTranscode(r.Context(), w, cachedPath, targetFmt, bitrate, offsetSec); err != nil && r.Context().Err() == nil {
		writeError(w, http.StatusInternalServerError, "transcoding failed")
	}
}

func pruneDirToBytes(dir string, maxBytes int64) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	type item struct {
		path  string
		size  int64
		mtime int64
	}
	var items []item
	var total int64
	for _, e := range entries {
		if e.IsDir() || strings.HasSuffix(e.Name(), ".part") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		total += info.Size()
		items = append(items, item{
			path:  filepath.Join(dir, e.Name()),
			size:  info.Size(),
			mtime: info.ModTime().Unix(),
		})
	}
	if total <= maxBytes {
		return
	}
	sort.Slice(items, func(i, j int) bool { return items[i].mtime < items[j].mtime })
	for _, it := range items {
		if total <= maxBytes {
			break
		}
		if os.Remove(it.path) == nil {
			total -= it.size
		}
	}
}
