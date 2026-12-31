package db

import (
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const VariousArtistsName = "Various Artists"

var discDirRe = regexp.MustCompile(`^(?i)(?:cd|disc|disk)[\s._-]*\d+$`)

type trackAlbumRow struct {
	TrackID        string
	AlbumID        string
	AlbumTitle     string
	AlbumArtistID  string
	AlbumArtist    string
	AlbumYear      int
	AlbumGenre     string
	AlbumArtworkID string
	AlbumColor     string
	TrackArtistID  string
	TrackArtist    string
	FilePath       string
	SourceID       string
	DiscNumber     int
	TrackNumber    int
	TrackArtworkID string
}

type albumSummary struct {
	ID            string
	Title         string
	ArtistID      string
	ArtistName    string
	Year          int
	Genre         string
	ArtworkID     string
	DominantColor string
	Tracks        []trackAlbumRow
	Dirs          map[string]bool
	ArtworkIDs    map[string]bool
	TrackSlots    map[[2]int]bool
	HasNumbered   bool
}

// ConsolidateSplitAlbums detects and merges albums that were split across multiple
// album rows (such as movie soundtracks and compilations where AlbumArtist was omitted
// and each track had a different performing artist). Individual track artists, likes,
// playlists, and play history are preserved.
func (d *DB) ConsolidateSplitAlbums() (int, error) {
	rows, err := d.Query(`
		SELECT t.id, t.album_id, al.title, al.artist_id, al_ar.name,
		       al.year, al.genre, al.artwork_id, al.dominant_color,
		       t.artist_id, t_ar.name, t.file_path, t.source_id,
		       t.disc_number, t.track_number, t.artwork_id
		FROM tracks t
		JOIN albums al ON al.id = t.album_id
		JOIN artists al_ar ON al_ar.id = al.artist_id
		JOIN artists t_ar ON t_ar.id = t.artist_id
	`)
	if err != nil {
		return 0, fmt.Errorf("query tracks for album consolidation: %w", err)
	}

	byTitle := make(map[string]map[string]*albumSummary)
	for rows.Next() {
		var r trackAlbumRow
		if err := rows.Scan(
			&r.TrackID, &r.AlbumID, &r.AlbumTitle, &r.AlbumArtistID, &r.AlbumArtist,
			&r.AlbumYear, &r.AlbumGenre, &r.AlbumArtworkID, &r.AlbumColor,
			&r.TrackArtistID, &r.TrackArtist, &r.FilePath, &r.SourceID,
			&r.DiscNumber, &r.TrackNumber, &r.TrackArtworkID,
		); err != nil {
			_ = rows.Close()
			return 0, err
		}

		normTitle := strings.ToLower(strings.TrimSpace(r.AlbumTitle))
		if normTitle == "" || normTitle == "unknown album" {
			continue
		}
		albumsForTitle, ok := byTitle[normTitle]
		if !ok {
			albumsForTitle = make(map[string]*albumSummary)
			byTitle[normTitle] = albumsForTitle
		}
		al, ok := albumsForTitle[r.AlbumID]
		if !ok {
			al = &albumSummary{
				ID:            r.AlbumID,
				Title:         r.AlbumTitle,
				ArtistID:      r.AlbumArtistID,
				ArtistName:    r.AlbumArtist,
				Year:          r.AlbumYear,
				Genre:         r.AlbumGenre,
				ArtworkID:     r.AlbumArtworkID,
				DominantColor: r.AlbumColor,
				Dirs:          make(map[string]bool),
				ArtworkIDs:    make(map[string]bool),
				TrackSlots:    make(map[[2]int]bool),
			}
			if r.AlbumArtworkID != "" {
				al.ArtworkIDs[r.AlbumArtworkID] = true
			}
			albumsForTitle[r.AlbumID] = al
		}
		al.Tracks = append(al.Tracks, r)
		if dir := albumDirKey(r.SourceID, r.FilePath); dir != "" {
			al.Dirs[dir] = true
		}
		if r.TrackArtworkID != "" {
			al.ArtworkIDs[r.TrackArtworkID] = true
		}
		if r.TrackNumber > 0 {
			al.HasNumbered = true
			disc := r.DiscNumber
			if disc <= 0 {
				disc = 1
			}
			al.TrackSlots[[2]int{disc, r.TrackNumber}] = true
		}
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return 0, err
	}
	_ = rows.Close()

	mergedAlbums := 0
	for normTitle, albumsMap := range byTitle {
		if len(albumsMap) < 2 {
			continue
		}

		// Deterministic ordering for reproducible merges
		list := make([]*albumSummary, 0, len(albumsMap))
		for _, a := range albumsMap {
			list = append(list, a)
		}
		sort.Slice(list, func(i, j int) bool {
			return list[i].ID < list[j].ID
		})

		parent := make([]int, len(list))
		for i := range parent {
			parent[i] = i
		}
		var find func(int) int
		find = func(x int) int {
			for parent[x] != x {
				parent[x] = parent[parent[x]]
				x = parent[x]
			}
			return x
		}
		union := func(a, b int) {
			ra, rb := find(a), find(b)
			if ra != rb {
				parent[rb] = ra
			}
		}

		soundtrackTitle := isSoundtrackOrCompilationTitle(normTitle)
		for i := 0; i < len(list); i++ {
			for j := i + 1; j < len(list); j++ {
				if shouldMergeAlbums(list[i], list[j], soundtrackTitle) {
					union(i, j)
				}
			}
		}

		clusters := make(map[int][]*albumSummary)
		for i, al := range list {
			root := find(i)
			clusters[root] = append(clusters[root], al)
		}

		for _, cluster := range clusters {
			if len(cluster) < 2 {
				continue
			}
			n, err := d.mergeAlbumCluster(cluster)
			if err != nil {
				return mergedAlbums, err
			}
			mergedAlbums += n
		}
	}

	if mergedAlbums > 0 {
		_ = d.CleanupOrphans()
	}
	return mergedAlbums, nil
}

func shouldMergeAlbums(a, b *albumSummary, soundtrackTitle bool) bool {
	sameArt := hasOverlap(a.ArtworkIDs, b.ArtworkIDs)
	sameDir := hasOverlap(a.Dirs, b.Dirs)
	disjointTracks := !hasSlotOverlap(a.TrackSlots, b.TrackSlots)
	compatibleYear := a.Year == 0 || b.Year == 0 || a.Year == b.Year

	// Rule 1: Identical cover artwork hash (SHA-256) with the same album title.
	// Handles soundtracks even when files are split across per-artist folders.
	if sameArt {
		return true
	}

	// Rule 2: Tracks share the same album directory (ignoring CD1/Disc 2 subfolders)
	// with compatible release years (handles 2-CD soundtracks missing disc_number tags).
	if sameDir && compatibleYear {
		return true
	}

	// Rule 3: Multi-artist fragments with the same title, compatible year,
	// positive disjoint track numbers (e.g., track 1 by Artist A, track 9 by Artist B).
	if a.HasNumbered && b.HasNumbered && disjointTracks {
		sameYear := a.Year > 0 && b.Year > 0 && a.Year == b.Year
		smallFragment := len(a.Tracks) <= 3 || len(b.Tracks) <= 3
		if (sameYear && smallFragment) || (soundtrackTitle && compatibleYear) {
			return true
		}
	}

	return false
}

func (d *DB) mergeAlbumCluster(cluster []*albumSummary) (int, error) {
	canonicalTitle := cluster[0].Title
	bestYear := 0
	bestGenre := ""
	bestArt := ""
	bestColor := ""

	artistCounts := make(map[string]int)
	artistDisplay := make(map[string]string)
	totalTracks := 0
	hasVarious := false

	for _, al := range cluster {
		if strings.EqualFold(strings.TrimSpace(al.ArtistName), VariousArtistsName) {
			hasVarious = true
		}
		if bestYear == 0 && al.Year > 0 {
			bestYear = al.Year
		}
		if bestGenre == "" && al.Genre != "" {
			bestGenre = al.Genre
		}
		if bestArt == "" && al.ArtworkID != "" {
			bestArt = al.ArtworkID
		}
		if (bestColor == "" || bestColor == "#1DB954") && al.DominantColor != "" && al.DominantColor != "#1DB954" {
			bestColor = al.DominantColor
		}
		for _, tr := range al.Tracks {
			totalTracks++
			normArtist := strings.ToLower(strings.TrimSpace(tr.TrackArtist))
			artistCounts[normArtist]++
			if _, ok := artistDisplay[normArtist]; !ok {
				artistDisplay[normArtist] = tr.TrackArtist
			}
			if bestArt == "" && tr.TrackArtworkID != "" {
				bestArt = tr.TrackArtworkID
			}
		}
	}

	targetArtistName := VariousArtistsName
	if !hasVarious {
		// If a single artist owns strictly more than half the tracks of a 3+ track album
		// (e.g., an artist album or single-composer score with a couple of guest tracks),
		// keep that primary artist as the album artist.
		var topKey string
		topCount := 0
		for k, cnt := range artistCounts {
			if cnt > topCount {
				topCount = cnt
				topKey = k
			}
		}
		if totalTracks >= 3 && topCount*2 > totalTracks && topKey != "" {
			targetArtistName = artistDisplay[topKey]
		}
	}

	// Upsert artist & target album BEFORE starting the transaction (single-connection SQLite).
	targetArtistID, err := d.UpsertArtist(targetArtistName)
	if err != nil {
		return 0, err
	}
	targetAlbumID, err := d.UpsertAlbum(targetArtistID, canonicalTitle, bestYear, bestGenre, bestArt, bestColor)
	if err != nil {
		return 0, err
	}

	oldAlbumIDs := make([]string, 0, len(cluster))
	for _, al := range cluster {
		if al.ID != targetAlbumID {
			oldAlbumIDs = append(oldAlbumIDs, al.ID)
		}
	}
	if len(oldAlbumIDs) == 0 {
		return 0, nil
	}

	tx, err := d.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	now := NowUnix()
	for _, oldID := range oldAlbumIDs {
		if _, err := tx.Exec(
			`UPDATE tracks SET album_id = ?, album_artist = ?, updated_at = ? WHERE album_id = ?`,
			targetAlbumID, targetArtistName, now, oldID,
		); err != nil {
			return 0, err
		}
		if _, err := tx.Exec(`DELETE FROM albums WHERE id = ?`, oldID); err != nil {
			return 0, err
		}
	}
	// Ensure tracks already on targetAlbumID also reflect the consolidated album_artist
	if _, err := tx.Exec(
		`UPDATE tracks SET album_artist = ?, updated_at = ? WHERE album_id = ? AND album_artist != ?`,
		targetArtistName, now, targetAlbumID, targetArtistName,
	); err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return len(oldAlbumIDs), nil
}

func albumDirKey(sourceID, filePath string) string {
	var dir string
	if strings.HasPrefix(filePath, "smb://") {
		rest := strings.TrimPrefix(filePath, "smb://")
		slash := strings.IndexByte(rest, '/')
		if slash == -1 {
			return ""
		}
		rel := rest[slash+1:]
		dir = path.Dir(rel)
		if dir == "." || dir == "/" || dir == "" {
			return ""
		}
		dir = stripDiscDir(dir)
		if dir == "." || dir == "/" || dir == "" {
			return ""
		}
		return sourceID + ":" + strings.ToLower(dir)
	}

	clean := filepath.ToSlash(filepath.Clean(filePath))
	dir = path.Dir(clean)
	if dir == "." || dir == "/" || dir == "" {
		return ""
	}
	dir = stripDiscDir(dir)
	if dir == "." || dir == "/" || dir == "" {
		return ""
	}
	return sourceID + ":" + strings.ToLower(dir)
}

func stripDiscDir(slashDir string) string {
	base := strings.TrimSpace(path.Base(slashDir))
	if discDirRe.MatchString(base) {
		parent := path.Dir(slashDir)
		if parent != "." && parent != "/" && parent != "" {
			return parent
		}
	}
	return slashDir
}

func isSoundtrackOrCompilationTitle(lowerTitle string) bool {
	keywords := []string{
		"soundtrack",
		"motion picture",
		"original score",
		"(ost)",
		"[ost]",
		" ost",
		"compilation",
	}
	for _, kw := range keywords {
		if strings.Contains(lowerTitle, kw) {
			return true
		}
	}
	return false
}

func hasOverlap(a, b map[string]bool) bool {
	if len(a) == 0 || len(b) == 0 {
		return false
	}
	for k := range a {
		if b[k] {
			return true
		}
	}
	return false
}

func hasSlotOverlap(a, b map[[2]int]bool) bool {
	if len(a) == 0 || len(b) == 0 {
		return false
	}
	for k := range a {
		if b[k] {
			return true
		}
	}
	return false
}
