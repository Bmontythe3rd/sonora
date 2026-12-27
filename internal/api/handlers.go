package api

import (
	"context"
	"database/sql"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/sonora-music/sonora/internal/auth"
	"github.com/sonora-music/sonora/internal/db"
	"github.com/sonora-music/sonora/internal/media"
)

const tokenTTL = 30 * 24 * time.Hour

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "ok",
		"service": "sonora",
		"version": "1.0.0",
	})
}

// --- Auth ---

func (s *Server) handleAuthStatus(w http.ResponseWriter, r *http.Request) {
	count, err := s.db.UserCount()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"needsSetup": count == 0,
		"appName":    "Sonora",
		"version":    "1.0.0",
	})
}

func (s *Server) handleSetup(w http.ResponseWriter, r *http.Request) {
	ip := clientIP(r, s.cfg.TrustProxy)
	if !s.limiter.Allow("setup:"+ip, 10, 10*time.Minute) {
		writeError(w, http.StatusTooManyRequests, "too many setup attempts, please wait")
		return
	}
	count, err := s.db.UserCount()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	if count > 0 {
		writeError(w, http.StatusConflict, "server is already set up")
		return
	}

	var req struct {
		Username    string `json:"username"`
		DisplayName string `json:"displayName"`
		Password    string `json:"password"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	if len(req.Username) < 2 {
		writeError(w, http.StatusBadRequest, "username must be at least 2 characters")
		return
	}
	if err := auth.ValidatePasswordPolicy(req.Password); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to hash password")
		return
	}
	user, err := s.db.CreateUser(req.Username, req.DisplayName, hash, true)
	if err != nil {
		writeError(w, http.StatusConflict, "failed to create user")
		return
	}
	s.db.RecordLogin(user.ID)

	token, err := auth.SignToken(s.cfg.JWTSecret, user.ID, user.Username, user.Role, user.IsAdmin, user.TokenVersion, tokenTTL)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to sign token")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"token": token,
		"user":  user,
	})
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	ip := clientIP(r, s.cfg.TrustProxy)
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	normUser := strings.ToLower(strings.TrimSpace(req.Username))
	if !s.limiter.Allow("login_ip:"+ip, maxLoginAttemptsPerWindow*2, loginRateWindow) ||
		!s.limiter.Allow("login_user:"+ip+":"+normUser, maxLoginAttemptsPerWindow, loginRateWindow) {
		writeError(w, http.StatusTooManyRequests, "too many login attempts, please try again later")
		return
	}
	user, err := s.db.GetUserByUsername(req.Username)
	if err != nil || !auth.CheckPassword(user.PasswordHash, req.Password) {
		writeError(w, http.StatusUnauthorized, "invalid username or password")
		return
	}
	if !user.IsActive {
		writeError(w, http.StatusForbidden, "this account has been suspended by an administrator")
		return
	}
	if user.TOTPEnabled {
		challenge, err := auth.Sign2FAChallenge(s.cfg.JWTSecret, user.ID, user.Username, user.Role, user.IsAdmin, user.TokenVersion)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to create 2fa challenge")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"requires2FA":    true,
			"challengeToken": challenge,
			"username":       user.Username,
		})
		return
	}
	s.db.RecordLogin(user.ID)
	token, err := auth.SignToken(s.cfg.JWTSecret, user.ID, user.Username, user.Role, user.IsAdmin, user.TokenVersion, tokenTTL)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to sign token")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"token": token,
		"user":  user,
	})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r)
	user, err := s.db.GetUserByID(c.UserID)
	if err != nil {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	writeJSON(w, http.StatusOK, user)
}

// --- Artwork ---

func (s *Server) handleArtwork(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	p, ok := s.art.ResolvePath(id)
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	http.ServeFile(w, r, p)
}

// --- Library ---

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	uid := claimsFrom(r).UserID
	recentTracks, _ := s.db.RecentlyPlayedTracks(uid, 12)
	recentAlbums, _ := s.db.ListAlbums(16, 0, "recent", "")
	topTracks, _ := s.db.ListTracks(uid, 12, 0, "popular")
	artists, _ := s.db.ListArtists(12, 0, "random")
	playlists, _ := s.db.ListPlaylists(uid)
	stats, _ := s.db.GetStats(uid)

	if recentTracks == nil {
		recentTracks = []db.Track{}
	}
	if recentAlbums == nil {
		recentAlbums = []db.Album{}
	}
	if topTracks == nil {
		topTracks = []db.Track{}
	}
	if artists == nil {
		artists = []db.Artist{}
	}
	if playlists == nil {
		playlists = []db.Playlist{}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"recentlyPlayed": recentTracks,
		"recentAlbums":   recentAlbums,
		"topTracks":      topTracks,
		"artists":        artists,
		"playlists":      playlists,
		"stats":          stats,
		"scanStatus":     s.scanner.Status(),
	})
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		writeJSON(w, http.StatusOK, db.SearchResults{
			Tracks:    []db.Track{},
			Albums:    []db.Album{},
			Artists:   []db.Artist{},
			Playlists: []db.Playlist{},
		})
		return
	}
	res, err := s.db.Search(claimsFrom(r).UserID, q)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "search failed")
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleListTracks(w http.ResponseWriter, r *http.Request) {
	limit := queryInt(r, "limit", 100, 1, 500)
	offset := queryInt(r, "offset", 0, 0, 1000000)
	sort := r.URL.Query().Get("sort")
	tracks, err := s.db.ListTracks(claimsFrom(r).UserID, limit, offset, sort)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list tracks")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tracks": tracks})
}

func (s *Server) handleGetTrack(w http.ResponseWriter, r *http.Request) {
	t, err := s.db.GetTrackByID(claimsFrom(r).UserID, r.PathValue("id"))
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "track not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load track")
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (s *Server) handleListAlbums(w http.ResponseWriter, r *http.Request) {
	limit := queryInt(r, "limit", 100, 1, 500)
	offset := queryInt(r, "offset", 0, 0, 1000000)
	sort := r.URL.Query().Get("sort")
	genre := r.URL.Query().Get("genre")
	albums, err := s.db.ListAlbums(limit, offset, sort, genre)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list albums")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"albums": albums})
}

func (s *Server) handleGetAlbum(w http.ResponseWriter, r *http.Request) {
	album, tracks, err := s.db.GetAlbumWithTracks(claimsFrom(r).UserID, r.PathValue("id"))
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "album not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load album")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"album":  album,
		"tracks": tracks,
	})
}

func (s *Server) handleListArtists(w http.ResponseWriter, r *http.Request) {
	limit := queryInt(r, "limit", 100, 1, 500)
	offset := queryInt(r, "offset", 0, 0, 1000000)
	sort := r.URL.Query().Get("sort")
	artists, err := s.db.ListArtists(limit, offset, sort)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list artists")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"artists": artists})
}

func (s *Server) handleGetArtist(w http.ResponseWriter, r *http.Request) {
	artist, albums, tracks, err := s.db.GetArtistDetail(claimsFrom(r).UserID, r.PathValue("id"))
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "artist not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load artist")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"artist": artist,
		"albums": albums,
		"tracks": tracks,
	})
}

func (s *Server) handleListGenres(w http.ResponseWriter, r *http.Request) {
	genres, err := s.db.ListGenres()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list genres")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"genres": genres})
}

// --- Streaming & Transcoding ---

func (s *Server) handleStream(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	if u != nil && !u.CanStream {
		writeError(w, http.StatusForbidden, "streaming access is disabled for your account")
		return
	}
	track, err := s.db.GetTrackByID(claimsFrom(r).UserID, r.PathValue("id"))
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "track not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load track")
		return
	}

	quality := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("quality")))
	targetFmt := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("format")))
	offsetSec, _ := strconv.ParseFloat(r.URL.Query().Get("offset"), 64)

	// Enforce lossless/original access control: cap non-download users to 192k transcode
	if u != nil && !u.CanDownload {
		if quality == "" || quality == "original" || quality == "raw" || quality == "320" || quality == "256" {
			quality = "192"
		}
	}

	wantOriginal := quality == "" || quality == "original" || quality == "raw"
	bitrate := 256
	if !wantOriginal {
		if b, err := strconv.Atoi(strings.TrimSuffix(quality, "k")); err == nil && b > 0 {
			bitrate = b
		}
	} else if track.Bitrate > 0 && track.Bitrate <= 320 {
		bitrate = track.Bitrate
	} else {
		bitrate = 320
	}

	if targetFmt == "" {
		targetFmt = "mp3"
	}

	// Direct SMB2/3 NAS track streaming & transcoding
	if strings.HasPrefix(track.FilePath, "smb://") {
		s.streamSMBTrack(w, r, track, wantOriginal, targetFmt, bitrate, offsetSec)
		return
	}

	if wantOriginal && offsetSec <= 0 && media.CanDirectPlay(track.Format, track.Codec) {
		if err := s.transcoder.ServeDirect(w, r, track.FilePath, track.Format); err != nil {
			writeError(w, http.StatusNotFound, "audio file missing on disk")
		}
		return
	}

	if err := s.transcoder.StreamTranscode(r.Context(), w, track.FilePath, targetFmt, bitrate, offsetSec); err != nil && r.Context().Err() == nil {
		writeError(w, http.StatusInternalServerError, "transcoding failed")
	}
}

// --- Likes & Plays ---

func (s *Server) handleRecordPlay(w http.ResponseWriter, r *http.Request) {
	if err := s.db.RecordPlay(claimsFrom(r).UserID, r.PathValue("id")); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to record play")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleToggleLike(w http.ResponseWriter, r *http.Request) {
	liked, err := s.db.ToggleLike(claimsFrom(r).UserID, r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to toggle like")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"liked": liked})
}

func (s *Server) handleListLikes(w http.ResponseWriter, r *http.Request) {
	tracks, err := s.db.ListLikedTracks(claimsFrom(r).UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list likes")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tracks": tracks})
}

// --- Playlists ---

func (s *Server) handleListPlaylists(w http.ResponseWriter, r *http.Request) {
	playlists, err := s.db.ListPlaylists(claimsFrom(r).UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list playlists")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"playlists": playlists})
}

func (s *Server) handleCreatePlaylist(w http.ResponseWriter, r *http.Request) {
	if u := userFrom(r); u != nil && !u.CanManagePlaylists {
		writeError(w, http.StatusForbidden, "playlist editing is disabled for your account")
		return
	}
	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	p, err := s.db.CreatePlaylist(claimsFrom(r).UserID, req.Name, req.Description)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create playlist")
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

func (s *Server) handleGetPlaylist(w http.ResponseWriter, r *http.Request) {
	p, tracks, err := s.db.GetPlaylistWithTracks(claimsFrom(r).UserID, r.PathValue("id"))
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "playlist not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load playlist")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"playlist": p,
		"tracks":   tracks,
	})
}

func (s *Server) handleUpdatePlaylist(w http.ResponseWriter, r *http.Request) {
	if u := userFrom(r); u != nil && !u.CanManagePlaylists {
		writeError(w, http.StatusForbidden, "playlist editing is disabled for your account")
		return
	}
	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := s.db.UpdatePlaylist(claimsFrom(r).UserID, r.PathValue("id"), req.Name, req.Description); err != nil {
		writeError(w, http.StatusNotFound, "playlist not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleDeletePlaylist(w http.ResponseWriter, r *http.Request) {
	if u := userFrom(r); u != nil && !u.CanManagePlaylists {
		writeError(w, http.StatusForbidden, "playlist editing is disabled for your account")
		return
	}
	if err := s.db.DeletePlaylist(claimsFrom(r).UserID, r.PathValue("id")); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete playlist")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleAddPlaylistTrack(w http.ResponseWriter, r *http.Request) {
	if u := userFrom(r); u != nil && !u.CanManagePlaylists {
		writeError(w, http.StatusForbidden, "playlist editing is disabled for your account")
		return
	}
	var req struct {
		TrackID string `json:"trackId"`
	}
	if err := decodeJSON(r, &req); err != nil || req.TrackID == "" {
		writeError(w, http.StatusBadRequest, "trackId required")
		return
	}
	if err := s.db.AddTrackToPlaylist(claimsFrom(r).UserID, r.PathValue("id"), req.TrackID); err != nil {
		writeError(w, http.StatusBadRequest, "failed to add track")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleRemovePlaylistTrack(w http.ResponseWriter, r *http.Request) {
	if u := userFrom(r); u != nil && !u.CanManagePlaylists {
		writeError(w, http.StatusForbidden, "playlist editing is disabled for your account")
		return
	}
	if err := s.db.RemoveTrackFromPlaylist(claimsFrom(r).UserID, r.PathValue("id"), r.PathValue("trackId")); err != nil {
		writeError(w, http.StatusBadRequest, "failed to remove track")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// --- Admin ---

func (s *Server) handleScanStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.scanner.Status())
}

func (s *Server) handleTriggerScan(w http.ResponseWriter, r *http.Request) {
	full := r.URL.Query().Get("full") == "true" || r.URL.Query().Get("full") == "1"
	started := s.scanner.TriggerAsync(context.Background(), full)
	writeJSON(w, http.StatusAccepted, map[string]any{
		"started": started,
		"status":  s.scanner.Status(),
	})
}

func (s *Server) handleTriggerEnrich(w http.ResponseWriter, r *http.Request) {
	_ = s.db.ResetEnrichmentFlags()
	go s.enricher.RunBatch(context.Background())
	writeJSON(w, http.StatusAccepted, map[string]bool{"started": true})
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	stats, err := s.db.GetStats(claimsFrom(r).UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get stats")
		return
	}
	musicDir := ""
	if u := userFrom(r); u != nil && u.IsAdmin {
		musicDir = s.cfg.MusicDir
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"stats":            stats,
		"scanStatus":       s.scanner.Status(),
		"musicDir":         musicDir,
		"enableEnrichment": s.enricher.IsEnabled(),
	})
}

func queryInt(r *http.Request, key string, def, minVal, maxVal int) int {
	v := strings.TrimSpace(r.URL.Query().Get(key))
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	if n < minVal {
		return minVal
	}
	if n > maxVal {
		return maxVal
	}
	return n
}
