package media

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Transcoder handles direct byte-range streaming and on-the-fly FFmpeg transcoding.
type Transcoder struct {
	ffmpegPath string
	sem        chan struct{}
}

func NewTranscoder(ffmpegPath string, maxConcurrent int) *Transcoder {
	if maxConcurrent < 1 {
		maxConcurrent = 4
	}
	return &Transcoder{
		ffmpegPath: ffmpegPath,
		sem:        make(chan struct{}, maxConcurrent),
	}
}

// ServeDirect streams the original audio file with full HTTP Range seeking support.
func (t *Transcoder) ServeDirect(w http.ResponseWriter, r *http.Request, filePath, format string) error {
	f, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", MimeForFormat(format))
	w.Header().Set("Accept-Ranges", "bytes")
	w.Header().Set("X-Sonora-Transcoded", "false")
	w.Header().Set("Cache-Control", "private, max-age=3600")
	http.ServeContent(w, r, filepath.Base(filePath), info.ModTime(), f)
	return nil
}

// ServeDirectReader streams any seekable audio reader (such as a live SMB2 NAS file) with HTTP Range support.
func (t *Transcoder) ServeDirectReader(w http.ResponseWriter, r *http.Request, name string, modTime time.Time, format string, rs io.ReadSeeker) {
	w.Header().Set("Content-Type", MimeForFormat(format))
	w.Header().Set("Accept-Ranges", "bytes")
	w.Header().Set("X-Sonora-Transcoded", "false")
	w.Header().Set("Cache-Control", "private, max-age=3600")
	http.ServeContent(w, r, name, modTime, rs)
}

// StreamTranscode converts any FFmpeg-readable audio file on the fly to MP3, Opus, or AAC.
func (t *Transcoder) StreamTranscode(
	ctx context.Context,
	w http.ResponseWriter,
	filePath string,
	targetFormat string,
	bitrateKbps int,
	offsetSec float64,
) error {
	select {
	case t.sem <- struct{}{}:
		defer func() { <-t.sem }()
	case <-ctx.Done():
		return ctx.Err()
	}

	if bitrateKbps <= 0 {
		bitrateKbps = 192
	}
	if bitrateKbps < 64 {
		bitrateKbps = 64
	}
	if bitrateKbps > 320 {
		bitrateKbps = 320
	}

	args := []string{"-v", "error", "-nostdin"}
	if offsetSec > 0.1 {
		args = append(args, "-ss", fmt.Sprintf("%.2f", offsetSec))
	}
	args = append(args, "-i", filePath, "-vn", "-map", "0:a:0")

	var contentType string
	switch strings.ToLower(targetFormat) {
	case "opus":
		contentType = "audio/ogg"
		args = append(args,
			"-c:a", "libopus",
			"-b:a", strconv.Itoa(bitrateKbps)+"k",
			"-vbr", "on",
			"-f", "ogg",
		)
	case "aac":
		contentType = "audio/aac"
		args = append(args,
			"-c:a", "aac",
			"-b:a", strconv.Itoa(bitrateKbps)+"k",
			"-f", "adts",
		)
	case "flac":
		contentType = "audio/flac"
		args = append(args,
			"-c:a", "flac",
			"-f", "flac",
		)
	default: // mp3
		contentType = "audio/mpeg"
		args = append(args,
			"-c:a", "libmp3lame",
			"-b:a", strconv.Itoa(bitrateKbps)+"k",
			"-id3v2_version", "3",
			"-f", "mp3",
		)
	}

	args = append(args, "pipe:1")

	cmd := exec.CommandContext(ctx, t.ffmpegPath, args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	var stderrBuf strings.Builder
	cmd.Stderr = &stderrBuf

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start ffmpeg: %w", err)
	}

	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Sonora-Transcoded", "true")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)

	flusher, _ := w.(http.Flusher)
	buf := make([]byte, 32*1024)
	for {
		n, readErr := stdout.Read(buf)
		if n > 0 {
			if _, writeErr := w.Write(buf[:n]); writeErr != nil {
				// Client closed connection / seeked away
				_ = cmd.Process.Kill()
				_ = cmd.Wait()
				return nil
			}
			if flusher != nil {
				flusher.Flush()
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			break
		}
	}

	if err := cmd.Wait(); err != nil && ctx.Err() == nil {
		if msg := strings.TrimSpace(stderrBuf.String()); msg != "" {
			log.Printf("[transcode] ffmpeg error for %s: %s", filepath.Base(filePath), msg)
		}
	}
	return nil
}
