package api

import (
	"context"
	"encoding/json"
	"io/fs"
	"net/http"
	"path"
	"strings"

	"github.com/sonora-music/sonora/internal/auth"
	"github.com/sonora-music/sonora/internal/config"
	"github.com/sonora-music/sonora/internal/db"
	"github.com/sonora-music/sonora/internal/media"
	"github.com/sonora-music/sonora/internal/metadata"
	"github.com/sonora-music/sonora/internal/scanner"
)

type ctxKey string

const (
	claimsCtxKey ctxKey = "sonora_claims"
	userCtxKey   ctxKey = "sonora_user"
)

type Server struct {
	cfg        *config.Config
	db         *db.DB
	art        *metadata.ArtworkStore
	enricher   *metadata.Enricher
	scanner    *scanner.Scanner
	transcoder *media.Transcoder
	webFS      fs.FS
}

func NewServer(
	cfg *config.Config,
	database *db.DB,
	art *metadata.ArtworkStore,
	enricher *metadata.Enricher,
	sc *scanner.Scanner,
	tc *media.Transcoder,
	webFS fs.FS,
) *Server {
	return &Server{
		cfg:        cfg,
		db:         database,
		art:        art,
		enricher:   enricher,
		scanner:    sc,
		transcoder: tc,
		webFS:      webFS,
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	// Public endpoints
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/auth/status", s.handleAuthStatus)
	mux.HandleFunc("POST /api/auth/setup", s.handleSetup)
	mux.HandleFunc("POST /api/auth/login", s.handleLogin)
	mux.HandleFunc("POST /api/auth/login/2fa", s.handleLogin2FA)
	mux.HandleFunc("GET /api/art/{id}", s.handleArtwork)

	// Authenticated account & security endpoints
	mux.Handle("GET /api/auth/me", s.requireAuth(http.HandlerFunc(s.handleMe)))
	mux.Handle("POST /api/auth/password", s.requireAuth(http.HandlerFunc(s.handleChangePassword)))
	mux.Handle("POST /api/auth/2fa/setup", s.requireAuth(http.HandlerFunc(s.handle2FASetup)))
	mux.Handle("POST /api/auth/2fa/verify", s.requireAuth(http.HandlerFunc(s.handle2FAVerify)))
	mux.Handle("POST /api/auth/2fa/disable", s.requireAuth(http.HandlerFunc(s.handle2FADisable)))

	// Authenticated library & playback endpoints
	mux.Handle("GET /api/home", s.requireAuth(http.HandlerFunc(s.handleHome)))
	mux.Handle("GET /api/search", s.requireAuth(http.HandlerFunc(s.handleSearch)))
	mux.Handle("GET /api/tracks", s.requireAuth(http.HandlerFunc(s.handleListTracks)))
	mux.Handle("GET /api/tracks/{id}", s.requireAuth(http.HandlerFunc(s.handleGetTrack)))
	mux.Handle("POST /api/tracks/{id}/play", s.requireAuth(http.HandlerFunc(s.handleRecordPlay)))
	mux.Handle("POST /api/tracks/{id}/like", s.requireAuth(http.HandlerFunc(s.handleToggleLike)))
	mux.Handle("GET /api/likes", s.requireAuth(http.HandlerFunc(s.handleListLikes)))
	mux.Handle("GET /api/albums", s.requireAuth(http.HandlerFunc(s.handleListAlbums)))
	mux.Handle("GET /api/albums/{id}", s.requireAuth(http.HandlerFunc(s.handleGetAlbum)))
	mux.Handle("GET /api/artists", s.requireAuth(http.HandlerFunc(s.handleListArtists)))
	mux.Handle("GET /api/artists/{id}", s.requireAuth(http.HandlerFunc(s.handleGetArtist)))
	mux.Handle("GET /api/genres", s.requireAuth(http.HandlerFunc(s.handleListGenres)))
	mux.Handle("GET /api/stream/{id}", s.requireAuth(http.HandlerFunc(s.handleStream)))

	// Playlists
	mux.Handle("GET /api/playlists", s.requireAuth(http.HandlerFunc(s.handleListPlaylists)))
	mux.Handle("POST /api/playlists", s.requireAuth(http.HandlerFunc(s.handleCreatePlaylist)))
	mux.Handle("GET /api/playlists/{id}", s.requireAuth(http.HandlerFunc(s.handleGetPlaylist)))
	mux.Handle("PUT /api/playlists/{id}", s.requireAuth(http.HandlerFunc(s.handleUpdatePlaylist)))
	mux.Handle("DELETE /api/playlists/{id}", s.requireAuth(http.HandlerFunc(s.handleDeletePlaylist)))
	mux.Handle("POST /api/playlists/{id}/tracks", s.requireAuth(http.HandlerFunc(s.handleAddPlaylistTrack)))
	mux.Handle("DELETE /api/playlists/{id}/tracks/{trackId}", s.requireAuth(http.HandlerFunc(s.handleRemovePlaylistTrack)))

	// Library stats & scan read (any authenticated user can view stats in settings)
	mux.Handle("GET /api/admin/scan", s.requireAuth(http.HandlerFunc(s.handleScanStatus)))
	mux.Handle("GET /api/admin/stats", s.requireAuth(http.HandlerFunc(s.handleStats)))

	// Admin-only library controls & user access management
	mux.Handle("POST /api/admin/scan", s.requireAdmin(http.HandlerFunc(s.handleTriggerScan)))
	mux.Handle("POST /api/admin/enrich", s.requireAdmin(http.HandlerFunc(s.handleTriggerEnrich)))
	mux.Handle("GET /api/admin/users", s.requireAdmin(http.HandlerFunc(s.handleListUsers)))
	mux.Handle("POST /api/admin/users", s.requireAdmin(http.HandlerFunc(s.handleCreateUser)))
	mux.Handle("PUT /api/admin/users/{id}", s.requireAdmin(http.HandlerFunc(s.handleUpdateUser)))
	mux.Handle("DELETE /api/admin/users/{id}", s.requireAdmin(http.HandlerFunc(s.handleDeleteUser)))
	mux.Handle("POST /api/admin/users/{id}/reset-2fa", s.requireAdmin(http.HandlerFunc(s.handleResetUser2FA)))
	mux.Handle("POST /api/admin/users/{id}/revoke-sessions", s.requireAdmin(http.HandlerFunc(s.handleRevokeUserSessions)))

	// Admin Music Sources (SMB/CIFS NAS shares & additional local/NFS folders)
	mux.Handle("GET /api/admin/sources", s.requireAdmin(http.HandlerFunc(s.handleListSources)))
	mux.Handle("POST /api/admin/sources/test", s.requireAdmin(http.HandlerFunc(s.handleTestSource)))
	mux.Handle("POST /api/admin/sources", s.requireAdmin(http.HandlerFunc(s.handleCreateSource)))
	mux.Handle("PUT /api/admin/sources/{id}", s.requireAdmin(http.HandlerFunc(s.handleUpdateSource)))
	mux.Handle("POST /api/admin/sources/{id}/scan", s.requireAdmin(http.HandlerFunc(s.handleScanSource)))
	mux.Handle("DELETE /api/admin/sources/{id}", s.requireAdmin(http.HandlerFunc(s.handleDeleteSource)))

	// Embedded React SPA
	mux.Handle("/", s.spaHandler())

	return corsMiddleware(mux)
}

func (s *Server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := extractToken(r)
		if token == "" {
			writeError(w, http.StatusUnauthorized, "authentication required")
			return
		}
		claims, err := auth.ParseToken(s.cfg.JWTSecret, token)
		if err != nil || claims.Purpose != auth.PurposeAccess {
			writeError(w, http.StatusUnauthorized, "invalid or expired token")
			return
		}
		user, err := s.db.GetUserByID(claims.UserID)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "account not found")
			return
		}
		if !user.IsActive {
			writeError(w, http.StatusUnauthorized, "account is suspended")
			return
		}
		if claims.TokenVersion > 0 && claims.TokenVersion != user.TokenVersion {
			writeError(w, http.StatusUnauthorized, "session revoked, please sign in again")
			return
		}
		ctx := context.WithValue(r.Context(), claimsCtxKey, claims)
		ctx = context.WithValue(ctx, userCtxKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (s *Server) requireAdmin(next http.Handler) http.Handler {
	return s.requireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u := userFrom(r)
		if u == nil || !u.IsAdmin {
			writeError(w, http.StatusForbidden, "admin access required")
			return
		}
		next.ServeHTTP(w, r)
	}))
}

func claimsFrom(r *http.Request) *auth.Claims {
	c, _ := r.Context().Value(claimsCtxKey).(*auth.Claims)
	return c
}

func userFrom(r *http.Request) *db.User {
	u, _ := r.Context().Value(userCtxKey).(*db.User)
	return u
}

func extractToken(r *http.Request) string {
	h := r.Header.Get("Authorization")
	if strings.HasPrefix(h, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(h, "Bearer "))
	}
	if q := strings.TrimSpace(r.URL.Query().Get("token")); q != "" {
		return q
	}
	return ""
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Range")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Expose-Headers", "Content-Length, Content-Range, X-Sonora-Transcoded")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) spaHandler() http.Handler {
	if s.webFS == nil {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, http.StatusOK, map[string]string{
				"app":     "Sonora Music Server",
				"message": "Web UI assets not bundled in this build",
			})
		})
	}
	fileServer := http.FileServer(http.FS(s.webFS))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		clean := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if clean == "" || clean == "." {
			clean = "index.html"
		}
		if f, err := s.webFS.Open(clean); err == nil {
			_ = f.Close()
			if strings.HasPrefix(clean, "assets/") {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			}
			fileServer.ServeHTTP(w, r)
			return
		}
		r2 := r.Clone(r.Context())
		r2.URL.Path = "/"
		fileServer.ServeHTTP(w, r2)
	})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func decodeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	return json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20)).Decode(dst)
}
