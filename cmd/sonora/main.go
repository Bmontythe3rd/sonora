package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"

	"github.com/sonora-music/sonora/internal/api"
	"github.com/sonora-music/sonora/internal/config"
	"github.com/sonora-music/sonora/internal/db"
	"github.com/sonora-music/sonora/internal/media"
	"github.com/sonora-music/sonora/internal/metadata"
	"github.com/sonora-music/sonora/internal/scanner"
	"github.com/sonora-music/sonora/web"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lmsgprefix)
	log.SetPrefix("[sonora] ")

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	// Verify ffmpeg/ffprobe availability
	if _, err := exec.LookPath(cfg.FFprobePath); err != nil {
		log.Printf("WARNING: ffprobe not found (%s). Install ffmpeg for full audio format support.", cfg.FFprobePath)
	}
	if _, err := exec.LookPath(cfg.FFmpegPath); err != nil {
		log.Printf("WARNING: ffmpeg not found (%s). Transcoding and embedded art extraction will be unavailable.", cfg.FFmpegPath)
	}

	database, err := db.Open(cfg.DBPath())
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer database.Close()

	if merged, err := database.ConsolidateSplitAlbums(); err != nil {
		log.Printf("WARNING: consolidate split albums on startup: %v", err)
	} else if merged > 0 {
		log.Printf("Consolidated %d split soundtrack/compilation album entries", merged)
	}

	artStore := metadata.NewArtworkStore(cfg.ArtworkDir())
	enricher := metadata.NewEnricher(database, artStore, cfg.EnableEnrichment)
	sc := scanner.New(cfg, database, artStore, enricher)
	tc := media.NewTranscoder(cfg.FFmpegPath, cfg.MaxTranscodeJobs)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sc.StartBackground(ctx)

	srv := api.NewServer(cfg, database, artStore, enricher, sc, tc, web.Assets())
	addr := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
	httpServer := &http.Server{
		Addr:              addr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	go func() {
		log.Printf("Sonora music server listening on http://%s", addr)
		log.Printf("Music library: %s | Data dir: %s | Online art enrichment: %v",
			cfg.MusicDir, cfg.DataDir, cfg.EnableEnrichment)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http server error: %v", err)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	log.Println("Shutting down gracefully...")
	cancel()
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	_ = httpServer.Shutdown(shutdownCtx)
}
