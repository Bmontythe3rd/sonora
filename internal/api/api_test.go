package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/sonora-music/sonora/internal/api"
	"github.com/sonora-music/sonora/internal/config"
	"github.com/sonora-music/sonora/internal/db"
	"github.com/sonora-music/sonora/internal/media"
	"github.com/sonora-music/sonora/internal/metadata"
	"github.com/sonora-music/sonora/internal/scanner"
)

func TestEndToEndSetupScanStreamTranscode(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}

	tmp := t.TempDir()
	musicDir := filepath.Join(tmp, "music", "Test Artist", "Test Album (2024)")
	dataDir := filepath.Join(tmp, "data")
	if err := os.MkdirAll(musicDir, 0o755); err != nil {
		t.Fatal(err)
	}

	// Generate a 2-second FLAC file with tags via ffmpeg
	flacPath := filepath.Join(musicDir, "01 - Neon Horizon.flac")
	cmd := exec.Command("ffmpeg", "-y", "-f", "lavfi", "-i", "sine=frequency=440:duration=2",
		"-metadata", "title=Neon Horizon",
		"-metadata", "artist=Test Artist",
		"-metadata", "album=Test Album",
		"-metadata", "date=2024",
		"-metadata", "genre=Synthwave",
		"-metadata", "track=1",
		flacPath)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generate flac failed: %v\n%s", err, string(out))
	}

	// Generate a 2-second WMA-like / AIFF file (non-native browser format to test auto-transcoding)
	aiffPath := filepath.Join(musicDir, "02 - Analog Dawn.aiff")
	cmd2 := exec.Command("ffmpeg", "-y", "-f", "lavfi", "-i", "sine=frequency=523:duration=2",
		"-metadata", "title=Analog Dawn",
		"-metadata", "artist=Test Artist",
		"-metadata", "album=Test Album",
		aiffPath)
	if out, err := cmd2.CombinedOutput(); err != nil {
		t.Fatalf("generate aiff failed: %v\n%s", err, string(out))
	}

	cfg := &config.Config{
		Port:             0,
		Host:             "127.0.0.1",
		MusicDir:         filepath.Join(tmp, "music"),
		DataDir:          dataDir,
		FFmpegPath:       "ffmpeg",
		FFprobePath:      "ffprobe",
		JWTSecret:        "test-secret-key-0123456789abcdef",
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

	// 1. Check auth status -> needsSetup = true
	resp, err := http.Get(ts.URL + "/api/auth/status")
	if err != nil {
		t.Fatal(err)
	}
	var st struct {
		NeedsSetup bool `json:"needsSetup"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&st)
	resp.Body.Close()
	if !st.NeedsSetup {
		t.Fatalf("expected needsSetup=true")
	}

	// 2. Setup admin account
	setupBody := bytes.NewBufferString(`{"username":"admin","displayName":"Admin","password":"secretpassword"}`)
	resp, err = http.Post(ts.URL+"/api/auth/setup", "application/json", setupBody)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("setup status = %d", resp.StatusCode)
	}
	var authResp struct {
		Token string `json:"token"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&authResp)
	resp.Body.Close()
	if authResp.Token == "" {
		t.Fatal("empty token")
	}

	// 3. Scan library and wait for completion
	sc.TriggerAsync(context.Background(), true)
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if !sc.Status().Scanning && sc.Status().LastScanAt > 0 {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}

	// 4. Query tracks
	req, _ := http.NewRequest("GET", ts.URL+"/api/tracks", nil)
	req.Header.Set("Authorization", "Bearer "+authResp.Token)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	var trackList struct {
		Tracks []db.Track `json:"tracks"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&trackList)
	resp.Body.Close()
	if len(trackList.Tracks) != 2 {
		t.Fatalf("expected 2 tracks, got %d", len(trackList.Tracks))
	}

	// 5. Direct stream FLAC + transcoded stream (192k mp3)
	var flacID, aiffID string
	for _, tr := range trackList.Tracks {
		if tr.Format == "flac" {
			flacID = tr.ID
		} else if tr.Format == "aiff" {
			aiffID = tr.ID
		}
	}

	// Issue short-lived stream-only token
	stReq, _ := http.NewRequest("POST", ts.URL+"/api/auth/stream-token", nil)
	stReq.Header.Set("Authorization", "Bearer "+authResp.Token)
	stResp, err := http.DefaultClient.Do(stReq)
	if err != nil {
		t.Fatal(err)
	}
	var stBody struct {
		StreamToken string `json:"streamToken"`
	}
	_ = json.NewDecoder(stResp.Body).Decode(&stBody)
	stResp.Body.Close()
	if stBody.StreamToken == "" {
		t.Fatal("empty streamToken")
	}

	// Verify full access JWT in query string is rejected (no full-privilege token in URLs)
	badResp, err := http.Get(ts.URL + "/api/stream/" + flacID + "?st=" + authResp.Token)
	if err != nil {
		t.Fatal(err)
	}
	badResp.Body.Close()
	if badResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for full JWT in stream query param, got %d", badResp.StatusCode)
	}

	// Direct play FLAC using short-lived stream token
	streamResp, err := http.Get(ts.URL + "/api/stream/" + flacID + "?st=" + stBody.StreamToken)
	if err != nil {
		t.Fatal(err)
	}
	if streamResp.StatusCode != http.StatusOK || streamResp.Header.Get("X-Sonora-Transcoded") != "false" {
		t.Fatalf("expected direct flac stream, got status=%d transcoded=%s", streamResp.StatusCode, streamResp.Header.Get("X-Sonora-Transcoded"))
	}
	streamResp.Body.Close()

	// Auto-transcode AIFF -> MP3 using Bearer header (as Android ExoPlayer does)
	trReq, _ := http.NewRequest("GET", ts.URL+"/api/stream/"+aiffID+"?quality=192", nil)
	trReq.Header.Set("Authorization", "Bearer "+authResp.Token)
	trResp, err := http.DefaultClient.Do(trReq)
	if err != nil {
		t.Fatal(err)
	}
	if trResp.StatusCode != http.StatusOK || trResp.Header.Get("X-Sonora-Transcoded") != "true" {
		t.Fatalf("expected transcoded stream, got status=%d transcoded=%s", trResp.StatusCode, trResp.Header.Get("X-Sonora-Transcoded"))
	}
	buf := new(bytes.Buffer)
	_, _ = buf.ReadFrom(trResp.Body)
	trResp.Body.Close()
	if buf.Len() < 1000 {
		t.Fatalf("transcoded mp3 too small: %d bytes", buf.Len())
	}
}
