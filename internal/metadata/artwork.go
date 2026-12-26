package metadata

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
)

var coverFileNames = []string{
	"cover.jpg", "cover.jpeg", "cover.png", "cover.webp",
	"folder.jpg", "folder.jpeg", "folder.png", "folder.webp",
	"front.jpg", "front.jpeg", "front.png", "front.webp",
	"album.jpg", "album.jpeg", "album.png",
	"artwork.jpg", "artwork.jpeg", "artwork.png",
	"albumart.jpg", "albumartsmall.jpg", "thumb.jpg",
}

// ArtworkStore persists content-addressed cover images and computes Spotify-like dominant colors.
type ArtworkStore struct {
	dir string
}

func NewArtworkStore(dir string) *ArtworkStore {
	_ = os.MkdirAll(dir, 0o755)
	return &ArtworkStore{dir: dir}
}

// Save stores raw image bytes (validating/converting if needed) and returns (artworkID, dominantHexColor).
func (s *ArtworkStore) Save(data []byte) (string, string, error) {
	if len(data) < 128 {
		return "", "", fmt.Errorf("image data too small")
	}

	// Decode to verify validity and extract dominant color
	img, format, err := image.Decode(bytes.NewReader(data))
	ext := ".jpg"
	dominant := "#1DB954"
	if err == nil {
		dominant = ExtractDominantColor(img)
		if format == "png" {
			ext = ".png"
		} else if format != "jpeg" {
			// Normalize gif or other decoded formats to jpeg
			var buf bytes.Buffer
			if encErr := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 88}); encErr == nil {
				data = buf.Bytes()
				ext = ".jpg"
			}
		}
	} else {
		// Allow raw WebP bytes even without stdlib webp decoder
		if len(data) >= 12 && string(data[0:4]) == "RIFF" && string(data[8:12]) == "WEBP" {
			ext = ".webp"
		} else {
			return "", "", fmt.Errorf("invalid image: %w", err)
		}
	}

	sum := sha256.Sum256(data)
	id := hex.EncodeToString(sum[:16]) + ext
	dest := filepath.Join(s.dir, id)
	if _, statErr := os.Stat(dest); os.IsNotExist(statErr) {
		if err := os.WriteFile(dest, data, 0o644); err != nil {
			return "", "", err
		}
	}
	return id, dominant, nil
}

// ResolvePath returns the safe filesystem path for a stored artwork ID.
func (s *ArtworkStore) ResolvePath(id string) (string, bool) {
	if id == "" || strings.Contains(id, "/") || strings.Contains(id, "\\") || strings.Contains(id, "..") {
		return "", false
	}
	p := filepath.Join(s.dir, id)
	if _, err := os.Stat(p); err != nil {
		return "", false
	}
	return p, true
}

// FindFolderArtwork looks for cover.jpg / folder.png / etc. in the track's directory.
func (s *ArtworkStore) FindFolderArtwork(dir string) (string, string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", ""
	}
	lowerMap := make(map[string]string, len(entries))
	var anyImage string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		ln := strings.ToLower(e.Name())
		lowerMap[ln] = filepath.Join(dir, e.Name())
		if anyImage == "" && (strings.HasSuffix(ln, ".jpg") || strings.HasSuffix(ln, ".jpeg") || strings.HasSuffix(ln, ".png")) {
			anyImage = filepath.Join(dir, e.Name())
		}
	}

	var chosen string
	for _, candidate := range coverFileNames {
		if p, ok := lowerMap[candidate]; ok {
			chosen = p
			break
		}
	}
	if chosen == "" {
		chosen = anyImage
	}
	if chosen == "" {
		return "", ""
	}
	b, err := os.ReadFile(chosen)
	if err != nil || len(b) > 15*1024*1024 {
		return "", ""
	}
	id, color, err := s.Save(b)
	if err != nil {
		return "", ""
	}
	return id, color
}

// ExtractDominantColor picks a rich, Spotify-style vibrant backdrop color from an album cover.
func ExtractDominantColor(img image.Image) string {
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	if w == 0 || h == 0 {
		return "#1DB954"
	}

	stepX := maxInt(1, w/28)
	stepY := maxInt(1, h/28)

	var bestR, bestG, bestB float64
	bestScore := -1.0

	// Coarse color quantization buckets (4x4x4 RGB)
	type bucket struct {
		r, g, b float64
		count   float64
	}
	buckets := make(map[int]*bucket)

	for y := bounds.Min.Y; y < bounds.Max.Y; y += stepY {
		for x := bounds.Min.X; x < bounds.Max.X; x += stepX {
			r16, g16, b16, a16 := img.At(x, y).RGBA()
			if a16 < 0x8000 {
				continue
			}
			r := float64(r16>>8) / 255.0
			g := float64(g16>>8) / 255.0
			b := float64(b16>>8) / 255.0
			key := (int(r*5) << 8) | (int(g*5) << 4) | int(b*5)
			bk, ok := buckets[key]
			if !ok {
				bk = &bucket{}
				buckets[key] = bk
			}
			bk.r += r
			bk.g += g
			bk.b += b
			bk.count++
		}
	}

	for _, bk := range buckets {
		r := bk.r / bk.count
		g := bk.g / bk.count
		b := bk.b / bk.count
		mx := math.Max(r, math.Max(g, b))
		mn := math.Min(r, math.Min(g, b))
		lum := 0.299*r + 0.587*g + 0.114*b
		sat := 0.0
		if mx > 0 {
			sat = (mx - mn) / mx
		}
		// Prefer mid-luminance, saturated colors so white text remains crisp on top
		if lum < 0.12 || lum > 0.88 {
			continue
		}
		score := bk.count * (0.4 + sat*2.2) * (1.0 - math.Abs(lum-0.45))
		if score > bestScore {
			bestScore = score
			bestR, bestG, bestB = r, g, b
		}
	}

	if bestScore < 0 {
		return "#284B63"
	}

	// Slightly dampen overly bright colors so white header typography always pops
	lum := 0.299*bestR + 0.587*bestG + 0.114*bestB
	if lum > 0.62 {
		scale := 0.62 / lum
		bestR *= scale
		bestG *= scale
		bestB *= scale
	}

	return fmt.Sprintf("#%02X%02X%02X",
		clampByte(bestR*255),
		clampByte(bestG*255),
		clampByte(bestB*255),
	)
}

func clampByte(v float64) int {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return int(v)
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
