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
	limiter    *rateLimiter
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
		limiter:    newRateLimiter(),
	}
}

func (s *Server) encryptionKey() string {
	if s.cfg.EncryptionKey != "" {
		return s.cfg.EncryptionKey
	}
	return s.cfg.JWTSecret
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

	// Authenticated account & security endpoints (Bearer header only)
	mux.Handle("GET /api/auth/me", s.requireAuth(http.HandlerFunc(s.handleMe)))
	mux.Handle("POST /api/auth/stream-token", s.requireAuth(http.HandlerFunc(s.handleIssueStreamToken)))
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

	// Audio stream endpoint accepts Authorization: Bearer OR short-lived stream-only ?st= token
	mux.Handle("GET /api/stream/{id}", s.requireStreamAuth(http.HandlerFunc(s.handleStream)))

	// Playlists
	mux.Handle("GET /api/playlists", s.requireAuth(http.HandlerFunc(s.handleListPlaylists)))
	mux.Handle("POST /api/playlists", s.requireAuth(http.HandlerFunc(s.handleCreatePlaylist)))
	mux.Handle("GET /api/playlists/{id}", s.requireAuth(http.HandlerFunc(s.handleGetPlaylist)))
	mux.Handle("PUT /api/playlists/{id}", s.requireAuth(http.HandlerFunc(s.handleUpdatePlaylist)))
	mux.Handle("DELETE /api/playlists/{id}", s.requireAuth(http.HandlerFunc(s.handleDeletePlaylist)))
	mux.Handle("POST /api/playlists/{id}/tracks", s.requireAuth(http.HandlerFunc(s.handleAddPlaylistTrack)))
	mux.Handle("DELETE /api/playlists/{id}/tracks/{trackId}", s.requireAuth(http.HandlerFunc(s.handleRemovePlaylistTrack)))

	// Library stats & scan read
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

	return s.securityHeadersMiddleware(s.corsMiddleware(mux))
}

// requireAuth strictly accepts Authorization: Bearer access tokens (never URL query strings).
func (s *Server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := extractBearerToken(r)
		if token == "" {
			writeError(w, http.StatusUnauthorized, "authentication required")
			return
		}
		claims, err := auth.ParseToken(s.cfg.JWTSecret, token)
		if err != nil || claims.Purpose != auth.PurposeAccess {
			writeError(w, http.StatusUnauthorized, "invalid or expired token")
			return
		}
		s.attachActiveUser(w, r, claims, next)
	})
}

// requireStreamAuth authenticates GET /api/stream/{id} via Authorization: Bearer access token
// OR a short-lived stream-scoped ?st= token (rejecting full access tokens in URL query strings).
func (s *Server) requireStreamAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if bearer := extractBearerToken(r); bearer != "" {
			claims, err := auth.ParseToken(s.cfg.JWTSecret, bearer)
			if err != nil || (claims.Purpose != auth.PurposeAccess && claims.Purpose != auth.PurposeStream) {
				writeError(w, http.StatusUnauthorized, "invalid or expired token")
				return
			}
			s.attachActiveUser(w, r, claims, next)
			return
		}
		if st := strings.TrimSpace(r.URL.Query().Get("st")); st != "" {
			claims, err := auth.ParseToken(s.cfg.JWTSecret, st)
			if err != nil || claims.Purpose != auth.PurposeStream {
				writeError(w, http.StatusUnauthorized, "invalid or expired stream token")
				return
			}
			s.attachActiveUser(w, r, claims, next)
			return
		}
		writeError(w, http.StatusUnauthorized, "authentication required")
	})
}

func (s *Server) attachActiveUser(w http.ResponseWriter, r *http.Request, claims *auth.Claims, next http.Handler) {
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

func extractBearerToken(r *http.Request) string {
	h := r.Header.Get("Authorization")
	if strings.HasPrefix(h, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(h, "Bearer "))
	}
	return ""
}

func (s *Server) securityHeadersMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		w.Header().Set("Content-Security-Policy",
			"default-src 'self'; img-src 'self' data: blob:; media-src 'self' blob:; style-src 'self' 'unsafe-inline'; script-src 'self'; font-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'")
		if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) corsMiddleware(next http.Handler) http.Handler {
	allowed := map[string]bool{}
	for _, o := range strings.Split(s.cfg.CORSOrigins, ",") {
		trimmed := strings.TrimSpace(o)
		if trimmed != "" {
			allowed[trimmed] = true
		}
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && (allowed[origin] || allowed["*"]) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Range")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Expose-Headers", "Content-Length, Content-Range, X-Sonora-Transcoded")
		}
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
