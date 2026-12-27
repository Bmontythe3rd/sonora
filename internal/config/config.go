package config

import (
	"crypto/rand"
	"encoding/hex"
	"flag"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Config holds all runtime settings for the Sonora server.
type Config struct {
	Port             int
	Host             string
	MusicDir         string
	DataDir          string
	FFmpegPath       string
	FFprobePath      string
	JWTSecret        string
	EncryptionKey    string
	CORSOrigins      string
	TrustProxy       bool
	EnableEnrichment bool
	ScanIntervalMin  int
	WatchMusicDir    bool
	MaxTranscodeJobs int
	PublicURL        string
}

// Load reads configuration from environment variables and CLI flags.
func Load() (*Config, error) {
	cfg := &Config{
		Port:             envInt("SONORA_PORT", 4533),
		Host:             envStr("SONORA_HOST", "0.0.0.0"),
		MusicDir:         envStr("SONORA_MUSIC_DIR", "./music"),
		DataDir:          envStr("SONORA_DATA_DIR", "./data"),
		FFmpegPath:       envStr("SONORA_FFMPEG_PATH", "ffmpeg"),
		FFprobePath:      envStr("SONORA_FFPROBE_PATH", "ffprobe"),
		JWTSecret:        envStr("SONORA_JWT_SECRET", ""),
		EncryptionKey:    envStr("SONORA_ENCRYPTION_KEY", ""),
		CORSOrigins:      envStr("SONORA_CORS_ORIGINS", ""),
		TrustProxy:       envBool("SONORA_TRUST_PROXY", false),
		EnableEnrichment: envBool("SONORA_ENABLE_ENRICHMENT", true),
		ScanIntervalMin:  envInt("SONORA_SCAN_INTERVAL_MIN", 30),
		WatchMusicDir:    envBool("SONORA_WATCH_MUSIC_DIR", true),
		MaxTranscodeJobs: envInt("SONORA_MAX_TRANSCODE_JOBS", 4),
		PublicURL:        strings.TrimRight(envStr("SONORA_PUBLIC_URL", ""), "/"),
	}

	flag.IntVar(&cfg.Port, "port", cfg.Port, "HTTP listen port")
	flag.StringVar(&cfg.Host, "host", cfg.Host, "HTTP listen host")
	flag.StringVar(&cfg.MusicDir, "music-dir", cfg.MusicDir, "Path to music library directory")
	flag.StringVar(&cfg.DataDir, "data-dir", cfg.DataDir, "Path to persistent data directory")
	flag.StringVar(&cfg.FFmpegPath, "ffmpeg", cfg.FFmpegPath, "Path to ffmpeg binary")
	flag.StringVar(&cfg.FFprobePath, "ffprobe", cfg.FFprobePath, "Path to ffprobe binary")
	flag.BoolVar(&cfg.EnableEnrichment, "enrich", cfg.EnableEnrichment, "Enable online album art and metadata auto-discovery")
	flag.IntVar(&cfg.ScanIntervalMin, "scan-interval", cfg.ScanIntervalMin, "Periodic library scan interval in minutes (0 to disable)")
	flag.BoolVar(&cfg.WatchMusicDir, "watch", cfg.WatchMusicDir, "Watch music directory for live changes")
	flag.Parse()

	var err error
	cfg.MusicDir, err = filepath.Abs(cfg.MusicDir)
	if err != nil {
		return nil, err
	}
	cfg.DataDir, err = filepath.Abs(cfg.DataDir)
	if err != nil {
		return nil, err
	}

	// Ensure data subdirectories exist
	for _, sub := range []string{
		cfg.DataDir,
		filepath.Join(cfg.DataDir, "artwork"),
		filepath.Join(cfg.DataDir, "transcode-cache"),
	} {
		if err := os.MkdirAll(sub, 0o755); err != nil {
			return nil, err
		}
	}

	// Persist a stable random JWT secret if none was provided
	if cfg.JWTSecret == "" {
		secretPath := filepath.Join(cfg.DataDir, ".jwt_secret")
		if b, err := os.ReadFile(secretPath); err == nil && len(strings.TrimSpace(string(b))) >= 32 {
			cfg.JWTSecret = strings.TrimSpace(string(b))
		} else {
			buf := make([]byte, 32)
			if _, err := rand.Read(buf); err != nil {
				return nil, err
			}
			cfg.JWTSecret = hex.EncodeToString(buf)
			_ = os.WriteFile(secretPath, []byte(cfg.JWTSecret+"\n"), 0o600)
		}
	}

	// Persist a separate random AES-256 encryption master key for TOTP secrets & NAS passwords
	if cfg.EncryptionKey == "" {
		encPath := filepath.Join(cfg.DataDir, ".enc_key")
		if b, err := os.ReadFile(encPath); err == nil && len(strings.TrimSpace(string(b))) >= 32 {
			cfg.EncryptionKey = strings.TrimSpace(string(b))
		} else {
			buf := make([]byte, 32)
			if _, err := rand.Read(buf); err != nil {
				return nil, err
			}
			cfg.EncryptionKey = hex.EncodeToString(buf)
			_ = os.WriteFile(encPath, []byte(cfg.EncryptionKey+"\n"), 0o600)
		}
	}

	return cfg, nil
}

func (c *Config) ArtworkDir() string {
	return filepath.Join(c.DataDir, "artwork")
}

func (c *Config) NASMirrorDir() string {
	return filepath.Join(c.DataDir, "nas-mirrors")
}

func (c *Config) NASCacheDir() string {
	return filepath.Join(c.DataDir, "nas-cache")
}

func (c *Config) DBPath() string {
	return filepath.Join(c.DataDir, "sonora.db")
}

func envStr(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func envBool(key string, def bool) bool {
	if v := strings.TrimSpace(strings.ToLower(os.Getenv(key))); v != "" {
		switch v {
		case "1", "true", "yes", "on":
			return true
		case "0", "false", "no", "off":
			return false
		}
	}
	return def
}
