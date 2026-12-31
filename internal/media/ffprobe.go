package media

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// ProbedTrack contains extracted tags and technical stream info for any audio file.
type ProbedTrack struct {
	Title       string
	Artist      string
	AlbumArtist string
	Album       string
	Genre       string
	Year        int
	TrackNumber int
	DiscNumber  int
	DurationSec float64
	Format      string
	Codec       string
	Bitrate     int // kbps
	SampleRate  int
	BitDepth      int
	Channels      int
	HasEmbedded   bool
	IsCompilation bool
	Lyrics        string
}

type ffprobeOutput struct {
	Streams []struct {
		CodecType       string            `json:"codec_type"`
		CodecName       string            `json:"codec_name"`
		SampleRate      string            `json:"sample_rate"`
		Channels        int               `json:"channels"`
		BitsPerSample   int               `json:"bits_per_sample"`
		BitsPerRaw      string            `json:"bits_per_raw_sample"`
		BitRate         string            `json:"bit_rate"`
		Duration        string            `json:"duration"`
		Disposition     map[string]int    `json:"disposition"`
		Tags            map[string]string `json:"tags"`
	} `json:"streams"`
	Format struct {
		FormatName string            `json:"format_name"`
		Duration   string            `json:"duration"`
		BitRate    string            `json:"bit_rate"`
		Tags       map[string]string `json:"tags"`
	} `json:"format"`
}

var (
	yearRe      = regexp.MustCompile(`\b(19\d{2}|20\d{2})\b`)
	trackFileRe = regexp.MustCompile(`^(?:(\d{1,2})\s*[-._]\s*)?(.+)$`)
	albumYearRe = regexp.MustCompile(`^(.+?)\s*[\(\[]\s*(19\d{2}|20\d{2})\s*[\)\]]$`)
)

// ProbeFile extracts metadata and stream details from any FFmpeg-supported audio file.
func ProbeFile(ctx context.Context, ffprobePath, filePath, musicRoot string) (*ProbedTrack, error) {
	return ProbeFileWithVirtualPath(ctx, ffprobePath, filePath, filePath, musicRoot)
}

// ProbeFileWithVirtualPath probes diskPath while applying folder/filename heuristics using virtualPath.
func ProbeFileWithVirtualPath(ctx context.Context, ffprobePath, diskPath, virtualPath, musicRoot string) (*ProbedTrack, error) {
	pctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	cmd := exec.CommandContext(pctx, ffprobePath,
		"-v", "quiet",
		"-print_format", "json",
		"-show_format",
		"-show_streams",
		diskPath,
	)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("ffprobe %s: %w", virtualPath, err)
	}

	var parsed ffprobeOutput
	if err := json.Unmarshal(out.Bytes(), &parsed); err != nil {
		return nil, fmt.Errorf("parse ffprobe json: %w", err)
	}

	// Merge tags case-insensitively (format tags + audio stream tags, Vorbis/Opus often store tags on the stream)
	tags := make(map[string]string)
	for k, v := range parsed.Format.Tags {
		tags[strings.ToLower(strings.TrimSpace(k))] = strings.TrimSpace(v)
	}

	pt := &ProbedTrack{
		Format:     FormatFromPath(virtualPath),
		DiscNumber: 1,
		Channels:   2,
	}

	if d, err := strconv.ParseFloat(parsed.Format.Duration, 64); err == nil {
		pt.DurationSec = d
	}
	if br, err := strconv.Atoi(parsed.Format.BitRate); err == nil && br > 0 {
		pt.Bitrate = br / 1000
	}

	foundAudio := false
	for _, s := range parsed.Streams {
		if s.CodecType == "video" {
			if s.Disposition["attached_pic"] == 1 || s.CodecName == "mjpeg" || s.CodecName == "png" || s.CodecName == "webp" {
				pt.HasEmbedded = true
			}
		}
		if s.CodecType == "audio" && !foundAudio {
			foundAudio = true
			pt.Codec = s.CodecName
			if sr, err := strconv.Atoi(s.SampleRate); err == nil {
				pt.SampleRate = sr
			}
			if s.Channels > 0 {
				pt.Channels = s.Channels
			}
			if s.BitsPerSample > 0 {
				pt.BitDepth = s.BitsPerSample
			} else if brs, err := strconv.Atoi(s.BitsPerRaw); err == nil && brs > 0 {
				pt.BitDepth = brs
			}
			if pt.Bitrate == 0 {
				if br, err := strconv.Atoi(s.BitRate); err == nil && br > 0 {
					pt.Bitrate = br / 1000
				}
			}
			if pt.DurationSec == 0 {
				if d, err := strconv.ParseFloat(s.Duration, 64); err == nil {
					pt.DurationSec = d
				}
			}
			for k, v := range s.Tags {
				lk := strings.ToLower(strings.TrimSpace(k))
				if _, exists := tags[lk]; !exists {
					tags[lk] = strings.TrimSpace(v)
				}
			}
		}
	}

	if !foundAudio {
		return nil, fmt.Errorf("no audio stream in %s", virtualPath)
	}

	pt.Title = firstTag(tags, "title")
	pt.Artist = firstTag(tags, "artist", "performer", "tpe1")
	pt.AlbumArtist = normalizeAlbumArtist(firstTag(tags, "album_artist", "albumartist", "album artist", "aart", "band", "tpe2", "ensemble"))
	pt.Album = firstTag(tags, "album", "talb")
	pt.Genre = normalizeGenre(firstTag(tags, "genre", "tcon"))
	pt.Year = parseYear(firstTag(tags, "date", "year", "tyer", "tdrc", "originaldate"))
	pt.TrackNumber = parseSlashInt(firstTag(tags, "track", "tracknumber", "trck"), 0)
	pt.DiscNumber = parseSlashInt(firstTag(tags, "disc", "discnumber", "tpos"), 1)
	pt.IsCompilation = parseBoolTag(firstTag(tags, "compilation", "tcmp", "cpil", "itunescompilation"))
	pt.Lyrics = firstTag(tags, "lyrics", "unsyncedlyrics", "lyrics-eng", "uslt")

	// Fallback: check for sidecar .lrc lyrics file on disk
	if pt.Lyrics == "" && diskPath == virtualPath {
		lrcPath := strings.TrimSuffix(diskPath, filepath.Ext(diskPath)) + ".lrc"
		if b, err := os.ReadFile(lrcPath); err == nil && len(b) > 0 && len(b) < 256*1024 {
			pt.Lyrics = strings.TrimSpace(string(b))
		}
	}

	// Smart folder & filename fallback when files are untagged or partially tagged
	applyPathHeuristics(pt, virtualPath, musicRoot)

	if pt.AlbumArtist == "" && pt.IsCompilation {
		pt.AlbumArtist = "Various Artists"
	}
	if pt.AlbumArtist == "" {
		pt.AlbumArtist = pt.Artist
	}
	if pt.Artist == "" {
		pt.Artist = pt.AlbumArtist
	}
	if pt.Artist == "" {
		pt.Artist = "Unknown Artist"
		pt.AlbumArtist = "Unknown Artist"
	}
	if pt.Album == "" {
		pt.Album = "Unknown Album"
	}

	return pt, nil
}

// ExtractEmbeddedArt uses ffmpeg to dump the embedded album cover image as JPEG bytes.
func ExtractEmbeddedArt(ctx context.Context, ffmpegPath, filePath string) ([]byte, error) {
	ectx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ectx, ffmpegPath,
		"-v", "error",
		"-i", filePath,
		"-an",
		"-vframes", "1",
		"-vf", "scale='min(1000,iw)':'min(1000,ih)':force_original_aspect_ratio=decrease",
		"-f", "image2pipe",
		"-vcodec", "mjpeg",
		"-q:v", "3",
		"pipe:1",
	)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return nil, err
	}
	if out.Len() < 128 {
		return nil, fmt.Errorf("empty embedded artwork")
	}
	return out.Bytes(), nil
}

func applyPathHeuristics(pt *ProbedTrack, filePath, musicRoot string) {
	base := strings.TrimSuffix(filepath.Base(filePath), filepath.Ext(filePath))
	base = strings.ReplaceAll(base, "_", " ")
	base = strings.TrimSpace(base)

	if pt.Title == "" {
		if m := trackFileRe.FindStringSubmatch(base); len(m) == 3 {
			if pt.TrackNumber == 0 && m[1] != "" {
				if n, err := strconv.Atoi(m[1]); err == nil {
					pt.TrackNumber = n
				}
			}
			rest := strings.TrimSpace(m[2])
			// Check for "Artist - Title" in flat folders
			if pt.Artist == "" && strings.Contains(rest, " - ") {
				parts := strings.SplitN(rest, " - ", 2)
				pt.Artist = strings.TrimSpace(parts[0])
				pt.Title = strings.TrimSpace(parts[1])
			} else {
				pt.Title = rest
			}
		} else {
			pt.Title = base
		}
	}

	// Infer Artist / Album from relative path segments: Artist/Album/Track.flac
	rel, err := filepath.Rel(musicRoot, filePath)
	if err != nil {
		return
	}
	dir := filepath.Dir(rel)
	if dir == "." || dir == "" {
		return
	}
	parts := strings.Split(filepath.ToSlash(dir), "/")
	// Strip disc folders like "CD1", "Disc 2"
	if len(parts) >= 2 && isDiscFolder(parts[len(parts)-1]) {
		parts = parts[:len(parts)-1]
	}

	if len(parts) >= 2 {
		folderArtist := strings.TrimSpace(parts[len(parts)-2])
		folderAlbum := strings.TrimSpace(parts[len(parts)-1])
		if m := albumYearRe.FindStringSubmatch(folderAlbum); len(m) == 3 {
			folderAlbum = strings.TrimSpace(m[1])
			if pt.Year == 0 {
				if y, err := strconv.Atoi(m[2]); err == nil {
					pt.Year = y
				}
			}
		}
		if pt.AlbumArtist == "" && isVariousArtistsContainer(folderArtist) {
			pt.AlbumArtist = "Various Artists"
		}
		if pt.Artist == "" && folderArtist != "" {
			pt.Artist = folderArtist
		}
		if pt.Album == "" && folderAlbum != "" {
			pt.Album = folderAlbum
		}
	} else if len(parts) == 1 {
		folder := strings.TrimSpace(parts[0])
		if strings.Contains(folder, " - ") {
			sp := strings.SplitN(folder, " - ", 2)
			if pt.Artist == "" {
				pt.Artist = strings.TrimSpace(sp[0])
			}
			if pt.Album == "" {
				pt.Album = strings.TrimSpace(sp[1])
			}
		} else if pt.Album == "" {
			pt.Album = folder
		}
	}
}

func isDiscFolder(name string) bool {
	l := strings.ToLower(strings.TrimSpace(name))
	return strings.HasPrefix(l, "cd") || strings.HasPrefix(l, "disc") || strings.HasPrefix(l, "disk")
}

func isVariousArtistsContainer(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "various artists", "various", "va", "v.a.", "v/a", "compilations", "compilation":
		return true
	default:
		return false
	}
}

func normalizeAlbumArtist(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	switch strings.ToLower(s) {
	case "various artists", "various", "va", "v.a.", "v/a":
		return "Various Artists"
	default:
		return s
	}
}

func parseBoolTag(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "1", "true", "yes":
		return true
	default:
		return false
	}
}

func firstTag(tags map[string]string, keys ...string) string {
	for _, k := range keys {
		if v := strings.TrimSpace(tags[k]); v != "" {
			return v
		}
	}
	return ""
}

func parseYear(s string) int {
	if m := yearRe.FindStringSubmatch(s); len(m) > 1 {
		y, _ := strconv.Atoi(m[1])
		return y
	}
	return 0
}

func parseSlashInt(s string, def int) int {
	if s == "" {
		return def
	}
	if idx := strings.IndexByte(s, '/'); idx != -1 {
		s = s[:idx]
	}
	if n, err := strconv.Atoi(strings.TrimSpace(s)); err == nil && n > 0 {
		return n
	}
	return def
}

func normalizeGenre(g string) string {
	g = strings.TrimSpace(g)
	if idx := strings.IndexAny(g, ";/,"); idx > 0 {
		g = strings.TrimSpace(g[:idx])
	}
	return g
}
