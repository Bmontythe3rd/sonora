package metadata

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/sonora-music/sonora/internal/db"
)

// Enricher performs keyless online discovery of album covers, artist portraits,
// release years, genres, and MusicBrainz IDs via MusicBrainz, Cover Art Archive,
// iTunes Search API, and Deezer Public API.
type Enricher struct {
	db      *db.DB
	art     *ArtworkStore
	client  *http.Client
	enabled bool

	mu      sync.Mutex
	running bool
}

func NewEnricher(database *db.DB, art *ArtworkStore, enabled bool) *Enricher {
	return &Enricher{
		db:      database,
		art:     art,
		enabled: enabled,
		client: &http.Client{
			Timeout: 12 * time.Second,
		},
	}
}

func (e *Enricher) SetEnabled(v bool) {
	e.mu.Lock()
	e.enabled = v
	e.mu.Unlock()
}

func (e *Enricher) IsEnabled() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.enabled
}

// RunBatch enriches albums and artists missing artwork or metadata in the background.
func (e *Enricher) RunBatch(ctx context.Context) {
	if !e.IsEnabled() {
		return
	}
	e.mu.Lock()
	if e.running {
		e.mu.Unlock()
		return
	}
	e.running = true
	e.mu.Unlock()

	defer func() {
		e.mu.Lock()
		e.running = false
		e.mu.Unlock()
	}()

	// Enrich albums
	albums, err := e.db.GetAlbumsNeedingEnrichment(60)
	if err == nil {
		for _, al := range albums {
			if ctx.Err() != nil {
				return
			}
			if al.Title == "Unknown Album" || al.ArtistName == "Unknown Artist" {
				_ = e.db.UpdateAlbumEnrichment(al.ID, "", "", "", "", 0)
				continue
			}
			e.enrichAlbum(ctx, al)
			select {
			case <-ctx.Done():
				return
			case <-time.After(1100 * time.Millisecond): // polite MusicBrainz rate limit
			}
		}
	}

	// Enrich artists (portraits + MBIDs)
	artists, err := e.db.GetArtistsNeedingEnrichment(60)
	if err == nil {
		for _, ar := range artists {
			if ctx.Err() != nil {
				return
			}
			if ar.Name == "Unknown Artist" || strings.EqualFold(ar.Name, "Various Artists") {
				_ = e.db.UpdateArtistEnrichment(ar.ID, "", "", "")
				continue
			}
			e.enrichArtist(ctx, ar)
			select {
			case <-ctx.Done():
				return
			case <-time.After(700 * time.Millisecond):
			}
		}
	}
}

func (e *Enricher) enrichAlbum(ctx context.Context, al db.Album) {
	var mbid, artID, color, genre string
	year := 0

	// 1. Try MusicBrainz + Cover Art Archive
	if rgID, mbYear, err := e.lookupMusicBrainzReleaseGroup(ctx, al.ArtistName, al.Title); err == nil && rgID != "" {
		mbid = rgID
		if mbYear > 0 {
			year = mbYear
		}
		if al.ArtworkID == "" {
			if imgData, err := e.fetchBytes(ctx, fmt.Sprintf("https://coverartarchive.org/release-group/%s/front-500", rgID)); err == nil {
				if id, col, saveErr := e.art.Save(imgData); saveErr == nil {
					artID, color = id, col
				}
			}
		}
	}

	// 2. Fallback to iTunes Search API (high-res 1000x1000 artwork, year, genre — no key needed)
	if artID == "" && al.ArtworkID == "" || year == 0 || al.Genre == "" {
		if itArt, itYear, itGenre, err := e.lookupITunesAlbum(ctx, al.ArtistName, al.Title); err == nil {
			if year == 0 && itYear > 0 {
				year = itYear
			}
			if genre == "" && itGenre != "" {
				genre = itGenre
			}
			if artID == "" && al.ArtworkID == "" && itArt != "" {
				if imgData, err := e.fetchBytes(ctx, itArt); err == nil {
					if id, col, saveErr := e.art.Save(imgData); saveErr == nil {
						artID, color = id, col
					}
				}
			}
		}
	}

	// 3. Fallback to Deezer Public API
	if artID == "" && al.ArtworkID == "" {
		if dzArt, err := e.lookupDeezerAlbum(ctx, al.ArtistName, al.Title); err == nil && dzArt != "" {
			if imgData, err := e.fetchBytes(ctx, dzArt); err == nil {
				if id, col, saveErr := e.art.Save(imgData); saveErr == nil {
					artID, color = id, col
				}
			}
		}
	}

	if err := e.db.UpdateAlbumEnrichment(al.ID, mbid, artID, color, genre, year); err != nil {
		log.Printf("[enrich] update album %q: %v", al.Title, err)
	}
}

func (e *Enricher) enrichArtist(ctx context.Context, ar db.Artist) {
	var mbid, artID string

	// Deezer public API gives crisp artist portrait photos with zero API key
	if ar.ArtworkID == "" {
		if imgURL, err := e.lookupDeezerArtist(ctx, ar.Name); err == nil && imgURL != "" {
			if imgData, err := e.fetchBytes(ctx, imgURL); err == nil {
				if id, _, saveErr := e.art.Save(imgData); saveErr == nil {
					artID = id
				}
			}
		}
	}

	// Optional MusicBrainz artist ID lookup
	if ar.MBID == "" {
		if id, err := e.lookupMusicBrainzArtist(ctx, ar.Name); err == nil {
			mbid = id
		}
	}

	if err := e.db.UpdateArtistEnrichment(ar.ID, mbid, artID, ""); err != nil {
		log.Printf("[enrich] update artist %q: %v", ar.Name, err)
	}
}

func (e *Enricher) lookupMusicBrainzReleaseGroup(ctx context.Context, artist, album string) (string, int, error) {
	q := fmt.Sprintf(`releasegroup:"%s" AND artist:"%s"`, cleanQuery(album), cleanQuery(artist))
	u := "https://musicbrainz.org/ws/2/release-group/?fmt=json&limit=1&query=" + url.QueryEscape(q)
	body, err := e.fetchBytes(ctx, u)
	if err != nil {
		return "", 0, err
	}
	var resp struct {
		ReleaseGroups []struct {
			ID               string `json:"id"`
			FirstReleaseDate string `json:"first-release-date"`
		} `json:"release-groups"`
	}
	if err := json.Unmarshal(body, &resp); err != nil || len(resp.ReleaseGroups) == 0 {
		return "", 0, fmt.Errorf("not found")
	}
	year := 0
	if len(resp.ReleaseGroups[0].FirstReleaseDate) >= 4 {
		year, _ = strconv.Atoi(resp.ReleaseGroups[0].FirstReleaseDate[:4])
	}
	return resp.ReleaseGroups[0].ID, year, nil
}

func (e *Enricher) lookupMusicBrainzArtist(ctx context.Context, artist string) (string, error) {
	q := fmt.Sprintf(`artist:"%s"`, cleanQuery(artist))
	u := "https://musicbrainz.org/ws/2/artist/?fmt=json&limit=1&query=" + url.QueryEscape(q)
	body, err := e.fetchBytes(ctx, u)
	if err != nil {
		return "", err
	}
	var resp struct {
		Artists []struct {
			ID string `json:"id"`
		} `json:"artists"`
	}
	if err := json.Unmarshal(body, &resp); err != nil || len(resp.Artists) == 0 {
		return "", fmt.Errorf("not found")
	}
	return resp.Artists[0].ID, nil
}

func (e *Enricher) lookupITunesAlbum(ctx context.Context, artist, album string) (string, int, string, error) {
	term := strings.TrimSpace(artist + " " + album)
	u := "https://itunes.apple.com/search?media=music&entity=album&limit=3&term=" + url.QueryEscape(term)
	body, err := e.fetchBytes(ctx, u)
	if err != nil {
		return "", 0, "", err
	}
	var resp struct {
		Results []struct {
			ArtistName       string `json:"artistName"`
			CollectionName   string `json:"collectionName"`
			ArtworkUrl100    string `json:"artworkUrl100"`
			ReleaseDate      string `json:"releaseDate"`
			PrimaryGenreName string `json:"primaryGenreName"`
		} `json:"results"`
	}
	if err := json.Unmarshal(body, &resp); err != nil || len(resp.Results) == 0 {
		return "", 0, "", fmt.Errorf("not found")
	}
	r := resp.Results[0]
	art := strings.Replace(r.ArtworkUrl100, "100x100bb", "1000x1000bb", 1)
	year := 0
	if len(r.ReleaseDate) >= 4 {
		year, _ = strconv.Atoi(r.ReleaseDate[:4])
	}
	return art, year, r.PrimaryGenreName, nil
}

func (e *Enricher) lookupDeezerAlbum(ctx context.Context, artist, album string) (string, error) {
	q := fmt.Sprintf(`artist:"%s" album:"%s"`, cleanQuery(artist), cleanQuery(album))
	u := "https://api.deezer.com/search/album?limit=1&q=" + url.QueryEscape(q)
	body, err := e.fetchBytes(ctx, u)
	if err != nil {
		return "", err
	}
	var resp struct {
		Data []struct {
			CoverXL  string `json:"cover_xl"`
			CoverBig string `json:"cover_big"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &resp); err != nil || len(resp.Data) == 0 {
		return "", fmt.Errorf("not found")
	}
	if resp.Data[0].CoverXL != "" {
		return resp.Data[0].CoverXL, nil
	}
	return resp.Data[0].CoverBig, nil
}

func (e *Enricher) lookupDeezerArtist(ctx context.Context, artist string) (string, error) {
	u := "https://api.deezer.com/search/artist?limit=1&q=" + url.QueryEscape(cleanQuery(artist))
	body, err := e.fetchBytes(ctx, u)
	if err != nil {
		return "", err
	}
	var resp struct {
		Data []struct {
			PictureXL  string `json:"picture_xl"`
			PictureBig string `json:"picture_big"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &resp); err != nil || len(resp.Data) == 0 {
		return "", fmt.Errorf("not found")
	}
	if resp.Data[0].PictureXL != "" {
		return resp.Data[0].PictureXL, nil
	}
	return resp.Data[0].PictureBig, nil
}

func (e *Enricher) fetchBytes(ctx context.Context, targetURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "SonoraMusicServer/1.0 (+https://github.com/sonora-music/sonora)")
	resp, err := e.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("http %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 10*1024*1024))
}

func cleanQuery(s string) string {
	s = strings.ReplaceAll(s, `"`, "")
	return strings.TrimSpace(s)
}
