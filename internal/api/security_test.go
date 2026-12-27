package api_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/sonora-music/sonora/internal/api"
	"github.com/sonora-music/sonora/internal/auth"
	"github.com/sonora-music/sonora/internal/config"
	"github.com/sonora-music/sonora/internal/db"
	"github.com/sonora-music/sonora/internal/media"
	"github.com/sonora-music/sonora/internal/metadata"
	"github.com/sonora-music/sonora/internal/scanner"
)

func TestUserManagementRBACAndTOTP2FA(t *testing.T) {
	tmp := t.TempDir()
	cfg := &config.Config{
		Port:             0,
		Host:             "127.0.0.1",
		MusicDir:         filepath.Join(tmp, "music"),
		DataDir:          filepath.Join(tmp, "data"),
		FFmpegPath:       "ffmpeg",
		FFprobePath:      "ffprobe",
		JWTSecret:        "test-security-secret-0123456789abcdef",
		EncryptionKey:    "test-encryption-key-fedcba9876543210",
		EnableEnrichment: false,
		MaxTranscodeJobs: 2,
	}

	database, err := db.Open(cfg.DBPath())
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	artStore := metadata.NewArtworkStore(cfg.ArtworkDir())
	enricher := metadata.NewEnricher(database, artStore, false)
	sc := scanner.New(cfg, database, artStore, enricher)
	tc := media.NewTranscoder("ffmpeg", 2)
	srv := api.NewServer(cfg, database, artStore, enricher, sc, tc, nil)
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	doJSON := func(method, path, token string, body any) *http.Response {
		var rdr *bytes.Reader
		if body != nil {
			b, _ := json.Marshal(body)
			rdr = bytes.NewReader(b)
		} else {
			rdr = bytes.NewReader(nil)
		}
		req, _ := http.NewRequest(method, ts.URL+path, rdr)
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("%s %s: %v", method, path, err)
		}
		return resp
	}

	// 1. Verify security headers & password policy (< 8 chars rejected)
	shortResp := doJSON("POST", "/api/auth/setup", "", map[string]any{
		"username": "admin", "password": "short",
	})
	if shortResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for short password, got %d", shortResp.StatusCode)
	}
	if shortResp.Header.Get("X-Frame-Options") != "DENY" || shortResp.Header.Get("Content-Security-Policy") == "" {
		t.Fatal("missing required HTTP security headers")
	}
	if shortResp.Header.Get("Access-Control-Allow-Origin") == "*" {
		t.Fatal("wildcard CORS header must not be emitted by default")
	}
	shortResp.Body.Close()

	// Setup initial admin
	resp := doJSON("POST", "/api/auth/setup", "", map[string]any{
		"username":    "admin",
		"displayName": "Bryan",
		"password":    "adminpass123",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("setup status = %d", resp.StatusCode)
	}
	var adminAuth struct {
		Token string  `json:"token"`
		User  db.User `json:"user"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&adminAuth)
	resp.Body.Close()
	if !adminAuth.User.IsAdmin || adminAuth.User.Role != "admin" {
		t.Fatalf("expected admin user, got role=%s isAdmin=%v", adminAuth.User.Role, adminAuth.User.IsAdmin)
	}

	// 2. Admin creates a restricted listener user (canStream=true, canManagePlaylists=false)
	resp = doJSON("POST", "/api/admin/users", adminAuth.Token, map[string]any{
		"username":           "alice",
		"displayName":        "Alice",
		"password":           "alicepass123",
		"role":               "listener",
		"isActive":           true,
		"canStream":          true,
		"canManagePlaylists": false,
		"canDownload":        false,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create user status = %d", resp.StatusCode)
	}
	var created struct {
		User db.User `json:"user"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&created)
	resp.Body.Close()

	// 3. Alice logs in
	resp = doJSON("POST", "/api/auth/login", "", map[string]any{
		"username": "alice",
		"password": "alicepass123",
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("alice login status = %d", resp.StatusCode)
	}
	var aliceAuth struct {
		Token string `json:"token"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&aliceAuth)
	resp.Body.Close()

	// 4. Verify RBAC: Alice cannot access /api/admin/users (403) and cannot create playlists (403)
	resp = doJSON("GET", "/api/admin/users", aliceAuth.Token, nil)
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for non-admin user list, got %d", resp.StatusCode)
	}
	resp = doJSON("POST", "/api/playlists", aliceAuth.Token, map[string]any{"name": "Forbidden"})
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for canManagePlaylists=false, got %d", resp.StatusCode)
	}

	// 5. Alice enrolls in TOTP 2FA
	resp = doJSON("POST", "/api/auth/2fa/setup", aliceAuth.Token, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("2fa setup status = %d", resp.StatusCode)
	}
	var totpSetup struct {
		Secret     string `json:"secret"`
		OTPAuthURL string `json:"otpauthUrl"`
		QRDataURL  string `json:"qrDataUrl"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&totpSetup)
	resp.Body.Close()
	if totpSetup.Secret == "" || totpSetup.QRDataURL == "" {
		t.Fatal("expected secret and QR data URL")
	}

	// Compute live RFC 6238 code and verify enrollment
	code, err := auth.GenerateTOTPCode(totpSetup.Secret, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	resp = doJSON("POST", "/api/auth/2fa/verify", aliceAuth.Token, map[string]any{"code": code})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("2fa verify status = %d", resp.StatusCode)
	}
	var verifyResp struct {
		Enabled       bool     `json:"enabled"`
		RecoveryCodes []string `json:"recoveryCodes"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&verifyResp)
	resp.Body.Close()
	if !verifyResp.Enabled || len(verifyResp.RecoveryCodes) != 8 {
		t.Fatalf("expected enabled=true and 8 recovery codes, got %v / %d", verifyResp.Enabled, len(verifyResp.RecoveryCodes))
	}

	// Verify TOTP secret is encrypted at rest (v1:...) and NOT stored as plaintext Base32
	dbAlice, err := database.GetUserByID(created.User.ID)
	if err != nil {
		t.Fatal(err)
	}
	if dbAlice.TOTPSecret == totpSetup.Secret || len(dbAlice.TOTPSecret) < 10 {
		t.Fatalf("TOTP secret must be encrypted at rest in SQLite")
	}

	// Verify stream-only token cannot access normal API routes
	stResp := doJSON("POST", "/api/auth/stream-token", aliceAuth.Token, nil)
	var stObj struct {
		StreamToken string `json:"streamToken"`
	}
	_ = json.NewDecoder(stResp.Body).Decode(&stObj)
	stResp.Body.Close()
	if stObj.StreamToken == "" {
		t.Fatal("expected streamToken")
	}
	meWithStream := doJSON("GET", "/api/auth/me", stObj.StreamToken, nil)
	meWithStream.Body.Close()
	if meWithStream.StatusCode != http.StatusUnauthorized {
		t.Fatalf("stream token must be rejected on /api/auth/me, got %d", meWithStream.StatusCode)
	}

	// Verify non-admin does NOT see musicDir in /api/admin/stats
	statsResp := doJSON("GET", "/api/admin/stats", aliceAuth.Token, nil)
	var statsObj struct {
		MusicDir string `json:"musicDir"`
	}
	_ = json.NewDecoder(statsResp.Body).Decode(&statsObj)
	statsResp.Body.Close()
	if statsObj.MusicDir != "" {
		t.Fatalf("non-admin must not receive internal musicDir, got %q", statsObj.MusicDir)
	}

	// 6. Alice logs in again -> must receive requires2FA challenge instead of access token
	resp = doJSON("POST", "/api/auth/login", "", map[string]any{
		"username": "alice",
		"password": "alicepass123",
	})
	var challengeResp struct {
		Requires2FA    bool   `json:"requires2FA"`
		ChallengeToken string `json:"challengeToken"`
		Token          string `json:"token"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&challengeResp)
	resp.Body.Close()
	if !challengeResp.Requires2FA || challengeResp.ChallengeToken == "" || challengeResp.Token != "" {
		t.Fatalf("expected 2FA challenge without access token, got %+v", challengeResp)
	}

	// Verify TOTP replay protection: reusing the exact same code used during enrollment in the same 30s window must fail!
	replayResp := doJSON("POST", "/api/auth/login/2fa", "", map[string]any{
		"challengeToken": challengeResp.ChallengeToken,
		"code":           code,
	})
	replayResp.Body.Close()
	if replayResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("replayed TOTP code in same 30s step should fail with 401, got %d", replayResp.StatusCode)
	}

	// Challenge token must NOT work on regular endpoints
	resp = doJSON("GET", "/api/auth/me", challengeResp.ChallengeToken, nil)
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("challenge token must be rejected on /api/auth/me, got %d", resp.StatusCode)
	}

	// Complete 2FA login using a single-use recovery code!
	resp = doJSON("POST", "/api/auth/login/2fa", "", map[string]any{
		"challengeToken": challengeResp.ChallengeToken,
		"code":           verifyResp.RecoveryCodes[0],
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("2fa recovery code login failed: %d", resp.StatusCode)
	}
	var alice2FAAuth struct {
		Token string `json:"token"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&alice2FAAuth)
	resp.Body.Close()
	if alice2FAAuth.Token == "" {
		t.Fatal("expected access token after 2fa login")
	}

	// Reusing the burned challenge token must be rejected (429)
	resp = doJSON("POST", "/api/auth/login/2fa", "", map[string]any{
		"challengeToken": challengeResp.ChallengeToken,
		"code":           verifyResp.RecoveryCodes[1],
	})
	resp.Body.Close()
	if resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("burned 2FA challenge should be rejected with 429, got %d", resp.StatusCode)
	}

	// Verify 2FA brute-force lockout: 5 bad attempts burn a fresh challenge
	resp = doJSON("POST", "/api/auth/login", "", map[string]any{
		"username": "alice", "password": "alicepass123",
	})
	var bfChallenge struct {
		ChallengeToken string `json:"challengeToken"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&bfChallenge)
	resp.Body.Close()
	for i := 0; i < 5; i++ {
		r := doJSON("POST", "/api/auth/login/2fa", "", map[string]any{
			"challengeToken": bfChallenge.ChallengeToken, "code": "000000",
		})
		r.Body.Close()
	}
	locked := doJSON("POST", "/api/auth/login/2fa", "", map[string]any{
		"challengeToken": bfChallenge.ChallengeToken, "code": verifyResp.RecoveryCodes[1],
	})
	locked.Body.Close()
	if locked.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("expected 429 after 5 failed 2FA attempts, got %d", locked.StatusCode)
	}

	// 7. Admin suspends Alice -> existing JWT must be rejected immediately (401)
	resp = doJSON("PUT", "/api/admin/users/"+created.User.ID, adminAuth.Token, map[string]any{
		"displayName":        "Alice",
		"role":               "listener",
		"isActive":           false,
		"canStream":          true,
		"canManagePlaylists": false,
		"canDownload":        false,
	})
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("suspend user status = %d", resp.StatusCode)
	}
	resp = doJSON("GET", "/api/auth/me", alice2FAAuth.Token, nil)
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("suspended user token should be immediately rejected with 401, got %d", resp.StatusCode)
	}

	// 8. Admin cannot demote/delete the last active admin
	resp = doJSON("DELETE", "/api/admin/users/"+adminAuth.User.ID, adminAuth.Token, nil)
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 when attempting self-delete, got %d", resp.StatusCode)
	}
}
