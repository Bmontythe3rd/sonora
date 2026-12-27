package api_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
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

func TestEncryptDecryptNASPassword(t *testing.T) {
	secret := "master-secret-key-1234567890"
	enc, err := auth.EncryptSecret(secret, "SuperSecretNASPass!")
	if err != nil {
		t.Fatal(err)
	}
	if enc == "SuperSecretNASPass!" || enc == "" {
		t.Fatalf("expected encrypted payload, got %q", enc)
	}
	dec, err := auth.DecryptSecret(secret, enc)
	if err != nil {
		t.Fatal(err)
	}
	if dec != "SuperSecretNASPass!" {
		t.Fatalf("decrypted mismatch: %q", dec)
	}
}

func TestMusicSourcesCRUDAndScan(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}

	tmp := t.TempDir()
	extraMount := filepath.Join(tmp, "nfs-nas-mount", "NAS Artist", "NAS Album")
	if err := os.MkdirAll(extraMount, 0o755); err != nil {
		t.Fatal(err)
	}
	trackPath := filepath.Join(extraMount, "01 - Remote Signal.flac")
	if out, err := exec.Command("ffmpeg", "-y", "-f", "lavfi", "-i", "sine=frequency=440:duration=2",
		"-metadata", "title=Remote Signal",
		"-metadata", "artist=NAS Artist",
		"-metadata", "album=NAS Album",
		trackPath).CombinedOutput(); err != nil {
		t.Fatalf("ffmpeg failed: %v\n%s", err, string(out))
	}

	cfg := &config.Config{
		Host:             "127.0.0.1",
		MusicDir:         filepath.Join(tmp, "empty-default-music"),
		DataDir:          filepath.Join(tmp, "data"),
		FFmpegPath:       "ffmpeg",
		FFprobePath:      "ffprobe",
		JWTSecret:        "test-nas-secret-0123456789abcdef",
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
			t.Fatal(err)
		}
		return resp
	}

	// Setup admin
	resp := doJSON("POST", "/api/auth/setup", "", map[string]any{
		"username": "admin", "password": "adminpassword",
	})
	var authResp struct{ Token string }
	_ = json.NewDecoder(resp.Body).Decode(&authResp)
	resp.Body.Close()

	// Test mounted NFS/local directory endpoint
	resp = doJSON("POST", "/api/admin/sources/test", authResp.Token, map[string]any{
		"type":      "local",
		"localPath": filepath.Join(tmp, "nfs-nas-mount"),
	})
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("test local source failed: %d", resp.StatusCode)
	}

	// Create source & scan automatically
	resp = doJSON("POST", "/api/admin/sources", authResp.Token, map[string]any{
		"name":      "Mounted NAS NFS Share",
		"type":      "local",
		"localPath": filepath.Join(tmp, "nfs-nas-mount"),
		"scanNow":   true,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create source status = %d", resp.StatusCode)
	}
	var created struct {
		Source db.MusicSource `json:"source"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&created)
	resp.Body.Close()

	// Wait for scan
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		if !sc.Status().Scanning && sc.Status().LastScanAt > 0 {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}

	// Verify track was indexed from the NAS mount
	resp = doJSON("GET", "/api/tracks", authResp.Token, nil)
	var trackResp struct{ Tracks []db.Track }
	_ = json.NewDecoder(resp.Body).Decode(&trackResp)
	resp.Body.Close()
	if len(trackResp.Tracks) != 1 || trackResp.Tracks[0].SourceID != created.Source.ID {
		t.Fatalf("expected 1 track from source %s, got %+v", created.Source.ID, trackResp.Tracks)
	}

	// Also test saving an SMB NAS source with encrypted password (scanNow=false since no live SMB server in unit test)
	resp = doJSON("POST", "/api/admin/sources", authResp.Token, map[string]any{
		"name":     "Synology Music NAS",
		"type":     "smb",
		"syncMode": "stream",
		"host":     "192.168.1.50",
		"port":     445,
		"share":    "music",
		"subpath":  "FLAC",
		"username": "media",
		"password": "nas-secret-password",
		"scanNow":  false,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create smb source status = %d", resp.StatusCode)
	}
	var smbCreated struct {
		Source db.MusicSource `json:"source"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&smbCreated)
	resp.Body.Close()
	if !smbCreated.Source.HasPassword {
		t.Fatal("expected hasPassword=true on SMB source")
	}

	// Delete the mounted source -> its tracks must be cleaned up automatically
	resp = doJSON("DELETE", "/api/admin/sources/"+created.Source.ID, authResp.Token, nil)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("delete source failed: %d", resp.StatusCode)
	}
	resp = doJSON("GET", "/api/tracks", authResp.Token, nil)
	trackResp.Tracks = nil
	_ = json.NewDecoder(resp.Body).Decode(&trackResp)
	resp.Body.Close()
	if len(trackResp.Tracks) != 0 {
		t.Fatalf("expected 0 tracks after source deletion, got %d", len(trackResp.Tracks))
	}
}
