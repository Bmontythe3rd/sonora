package db

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"strings"
)

func NewID() string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func StableID(prefix, key string) string {
	sum := sha256.Sum256([]byte(prefix + ":" + strings.ToLower(strings.TrimSpace(key))))
	return hex.EncodeToString(sum[:12])
}

func SortKey(s string) string {
	l := strings.ToLower(strings.TrimSpace(s))
	for _, p := range []string{"the ", "a ", "an "} {
		if strings.HasPrefix(l, p) {
			return strings.TrimSpace(l[len(p):])
		}
	}
	return l
}

// --- Users ---

func (d *DB) UserCount() (int, error) {
	var n int
	err := d.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n)
	return n, err
}

func (d *DB) CreateUser(username, displayName, passwordHash string, isAdmin bool) (*User, error) {
	u := &User{
		ID:           NewID(),
		Username:     strings.TrimSpace(username),
		DisplayName:  strings.TrimSpace(displayName),
		PasswordHash: passwordHash,
		IsAdmin:      isAdmin,
		CreatedAt:    NowUnix(),
	}
	if u.DisplayName == "" {
		u.DisplayName = u.Username
	}
	adm := 0
	if isAdmin {
		adm = 1
	}
	_, err := d.Exec(
		`INSERT INTO users (id, username, display_name, password_hash, is_admin, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		u.ID, u.Username, u.DisplayName, u.PasswordHash, adm, u.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (d *DB) GetUserByUsername(username string) (*User, error) {
	var u User
	var adm int
	err := d.QueryRow(
		`SELECT id, username, display_name, password_hash, is_admin, created_at FROM users WHERE username = ? COLLATE NOCASE`,
		strings.TrimSpace(username),
	).Scan(&u.ID, &u.Username, &u.DisplayName, &u.PasswordHash, &adm, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	u.IsAdmin = adm != 0
	return &u, nil
}

func (d *DB) GetUserByID(id string) (*User, error) {
	var u User
	var adm int
	err := d.QueryRow(
		`SELECT id, username, display_name, password_hash, is_admin, created_at FROM users WHERE id = ?`,
		id,
	).Scan(&u.ID, &u.Username, &u.DisplayName, &u.PasswordHash, &adm, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	u.IsAdmin = adm != 0
	return &u, nil
}

// --- Scanner upserts ---

func (d *DB) UpsertArtist(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "Unknown Artist"
	}
	var existingID string
	err := d.QueryRow(`SELECT id FROM artists WHERE name = ? COLLATE NOCASE`, name).Scan(&existingID)
	if err == nil {
		return existingID, nil
	}
	if err != sql.ErrNoRows {
		return "", err
	}
	id := StableID("artist", name)
	now := NowUnix()
	_, err = d.Exec(
		`INSERT INTO artists (id, name, sort_name, created_at, updated_at) VALUES (?, ?, ?, ?, ?)
		 ON CONFLICT(id) DO UPDATE SET updated_at = excluded.updated_at`,
		id, name, SortKey(name), now, now,
	)
	return id, err
}

func (d *DB) UpsertAlbum(artistID, title string, year int, genre, artworkID, dominantColor string) (string, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		title = "Unknown Album"
	}
	var existingID, existingArt, existingColor, existingGenre string
	var existingYear int
	err := d.QueryRow(
		`SELECT id, artwork_id, dominant_color, year, genre FROM albums WHERE artist_id = ? AND title = ? COLLATE NOCASE`,
		artistID, title,
	).Scan(&existingID, &existingArt, &existingColor, &existingYear, &existingGenre)
	if err == nil {
		newArt := existingArt
		if newArt == "" && artworkID != "" {
			newArt = artworkID
		}
		newColor := existingColor
		if (newColor == "" || newColor == "#1DB954") && dominantColor != "" {
			newColor = dominantColor
		}
		newYear := existingYear
		if newYear == 0 && year > 0 {
			newYear = year
		}
		newGenre := existingGenre
		if newGenre == "" && genre != "" {
			newGenre = genre
		}
		if newArt != existingArt || newColor != existingColor || newYear != existingYear || newGenre != existingGenre {
			_, _ = d.Exec(
				`UPDATE albums SET artwork_id = ?, dominant_color = ?, year = ?, genre = ?, updated_at = ? WHERE id = ?`,
				newArt, newColor, newYear, newGenre, NowUnix(), existingID,
			)
		}
		return existingID, nil
	}
	if err != sql.ErrNoRows {
		return "", err
	}
	if dominantColor == "" {
		dominantColor = "#1DB954"
	}
	id := StableID("album", artistID+":"+title)
	now := NowUnix()
	_, err = d.Exec(
		`INSERT INTO albums (id, artist_id, title, sort_title, year, genre, artwork_id, dominant_color, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(id) DO UPDATE SET
			year = CASE WHEN albums.year = 0 THEN excluded.year ELSE albums.year END,
			genre = CASE WHEN albums.genre = '' THEN excluded.genre ELSE albums.genre END,
			artwork_id = CASE WHEN albums.artwork_id = '' THEN excluded.artwork_id ELSE albums.artwork_id END,
			dominant_color = CASE WHEN albums.dominant_color = '#1DB954' AND excluded.dominant_color != '' THEN excluded.dominant_color ELSE albums.dominant_color END,
			updated_at = excluded.updated_at`,
		id, artistID, title, SortKey(title), year, genre, artworkID, dominantColor, now, now,
	)
	return id, err
}

func (d *DB) UpsertTrack(t *Track) error {
	now := NowUnix()
	if t.ID == "" {
		t.ID = StableID("track", t.FilePath)
	}
	_, err := d.Exec(
		`INSERT INTO tracks (
			id, album_id, artist_id, album_artist, title, track_number, disc_number,
			duration_sec, year, genre, file_path, file_size, file_mtime,
			format, codec, bitrate, sample_rate, bit_depth, channels,
			artwork_id, lyrics, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(file_path) DO UPDATE SET
			album_id = excluded.album_id,
			artist_id = excluded.artist_id,
			album_artist = excluded.album_artist,
			title = excluded.title,
			track_number = excluded.track_number,
			disc_number = excluded.disc_number,
			duration_sec = excluded.duration_sec,
			year = excluded.year,
			genre = excluded.genre,
			file_size = excluded.file_size,
			file_mtime = excluded.file_mtime,
			format = excluded.format,
			codec = excluded.codec,
			bitrate = excluded.bitrate,
			sample_rate = excluded.sample_rate,
			bit_depth = excluded.bit_depth,
			channels = excluded.channels,
			artwork_id = CASE WHEN excluded.artwork_id != '' THEN excluded.artwork_id ELSE tracks.artwork_id END,
			lyrics = CASE WHEN excluded.lyrics != '' THEN excluded.lyrics ELSE tracks.lyrics END,
			updated_at = excluded.updated_at`,
		t.ID, t.AlbumID, t.ArtistID, t.AlbumArtist, t.Title, t.TrackNumber, t.DiscNumber,
		t.DurationSec, t.Year, t.Genre, t.FilePath, t.FileSize, t.FileMtime,
		t.Format, t.Codec, t.Bitrate, t.SampleRate, t.BitDepth, t.Channels,
		t.ArtworkID, t.Lyrics, now, now,
	)
	return err
}

func (d *DB) GetIndexedFiles() (map[string]int64, error) {
	rows, err := d.Query(`SELECT file_path, file_mtime FROM tracks`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]int64)
	for rows.Next() {
		var p string
		var mt int64
		if err := rows.Scan(&p, &mt); err != nil {
			return nil, err
		}
		out[p] = mt
	}
	return out, rows.Err()
}

func (d *DB) DeleteTracksByPaths(paths []string) error {
	if len(paths) == 0 {
		return nil
	}
	tx, err := d.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmt, err := tx.Prepare(`DELETE FROM tracks WHERE file_path = ?`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, p := range paths {
		if _, err := stmt.Exec(p); err != nil {
			return err
		}
	}
	// Clean up empty albums and artists
	if _, err := tx.Exec(`DELETE FROM albums WHERE id NOT IN (SELECT DISTINCT album_id FROM tracks)`); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM artists WHERE id NOT IN (SELECT DISTINCT artist_id FROM tracks UNION SELECT DISTINCT artist_id FROM albums)`); err != nil {
		return err
	}
	return tx.Commit()
}

func (d *DB) CleanupOrphans() error {
	if _, err := d.Exec(`DELETE FROM albums WHERE id NOT IN (SELECT DISTINCT album_id FROM tracks)`); err != nil {
		return err
	}
	_, err := d.Exec(`DELETE FROM artists WHERE id NOT IN (SELECT DISTINCT artist_id FROM tracks UNION SELECT DISTINCT artist_id FROM albums)`)
	return err
}

// --- Enrichment queries ---

func (d *DB) GetAlbumsNeedingEnrichment(limit int) ([]Album, error) {
	rows, err := d.Query(`
		SELECT al.id, al.artist_id, ar.name, al.title, al.year, al.genre, al.mbid, al.artwork_id
		FROM albums al
		JOIN artists ar ON ar.id = al.artist_id
		WHERE al.enriched_at = 0 AND (al.artwork_id = '' OR al.year = 0 OR al.mbid = '')
		ORDER BY al.created_at DESC
		LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Album
	for rows.Next() {
		var a Album
		if err := rows.Scan(&a.ID, &a.ArtistID, &a.ArtistName, &a.Title, &a.Year, &a.Genre, &a.MBID, &a.ArtworkID); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, rows.Err()
}

func (d *DB) UpdateAlbumEnrichment(albumID, mbid, artworkID, dominantColor, genre string, year int) error {
	now := NowUnix()
	_, err := d.Exec(`
		UPDATE albums SET
			mbid = CASE WHEN ? != '' THEN ? ELSE mbid END,
			artwork_id = CASE WHEN artwork_id = '' AND ? != '' THEN ? ELSE artwork_id END,
			dominant_color = CASE WHEN (dominant_color = '' OR dominant_color = '#1DB954') AND ? != '' THEN ? ELSE dominant_color END,
			genre = CASE WHEN genre = '' AND ? != '' THEN ? ELSE genre END,
			year = CASE WHEN year = 0 AND ? > 0 THEN ? ELSE year END,
			enriched_at = ?,
			updated_at = ?
		WHERE id = ?`,
		mbid, mbid,
		artworkID, artworkID,
		dominantColor, dominantColor,
		genre, genre,
		year, year,
		now, now, albumID,
	)
	if err != nil {
		return err
	}
	if artworkID != "" {
		_, _ = d.Exec(`UPDATE tracks SET artwork_id = ? WHERE album_id = ? AND artwork_id = ''`, artworkID, albumID)
	}
	if year > 0 {
		_, _ = d.Exec(`UPDATE tracks SET year = ? WHERE album_id = ? AND year = 0`, year, albumID)
	}
	return nil
}

func (d *DB) GetArtistsNeedingEnrichment(limit int) ([]Artist, error) {
	rows, err := d.Query(`
		SELECT id, name, mbid, artwork_id
		FROM artists
		WHERE enriched_at = 0 AND (artwork_id = '' OR mbid = '')
		ORDER BY created_at DESC
		LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Artist
	for rows.Next() {
		var a Artist
		if err := rows.Scan(&a.ID, &a.Name, &a.MBID, &a.ArtworkID); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, rows.Err()
}

func (d *DB) UpdateArtistEnrichment(artistID, mbid, artworkID, bio string) error {
	now := NowUnix()
	_, err := d.Exec(`
		UPDATE artists SET
			mbid = CASE WHEN ? != '' THEN ? ELSE mbid END,
			artwork_id = CASE WHEN artwork_id = '' AND ? != '' THEN ? ELSE artwork_id END,
			bio = CASE WHEN bio = '' AND ? != '' THEN ? ELSE bio END,
			enriched_at = ?,
			updated_at = ?
		WHERE id = ?`,
		mbid, mbid, artworkID, artworkID, bio, bio, now, now, artistID,
	)
	return err
}

func (d *DB) ResetEnrichmentFlags() error {
	if _, err := d.Exec(`UPDATE albums SET enriched_at = 0 WHERE artwork_id = '' OR year = 0`); err != nil {
		return err
	}
	_, err := d.Exec(`UPDATE artists SET enriched_at = 0 WHERE artwork_id = ''`)
	return err
}

// --- Library Reads ---

const trackSelectCols = `
	t.id, t.album_id, al.title, t.artist_id, ar.name, t.album_artist,
	t.title, t.track_number, t.disc_number, t.duration_sec, t.year, t.genre,
	t.file_path, t.file_size, t.file_mtime, t.format, t.codec,
	t.bitrate, t.sample_rate, t.bit_depth, t.channels,
	CASE WHEN t.artwork_id != '' THEN t.artwork_id ELSE al.artwork_id END,
	al.dominant_color, t.lyrics, t.play_count, t.last_played_at,
	CASE WHEN l.track_id IS NOT NULL THEN 1 ELSE 0 END,
	t.created_at, t.updated_at
`

func scanTrack(scanner interface{ Scan(dest ...any) error }) (Track, error) {
	var t Track
	var liked int
	err := scanner.Scan(
		&t.ID, &t.AlbumID, &t.AlbumTitle, &t.ArtistID, &t.ArtistName, &t.AlbumArtist,
		&t.Title, &t.TrackNumber, &t.DiscNumber, &t.DurationSec, &t.Year, &t.Genre,
		&t.FilePath, &t.FileSize, &t.FileMtime, &t.Format, &t.Codec,
		&t.Bitrate, &t.SampleRate, &t.BitDepth, &t.Channels,
		&t.ArtworkID, &t.DominantColor, &t.Lyrics, &t.PlayCount, &t.LastPlayedAt,
		&liked, &t.CreatedAt, &t.UpdatedAt,
	)
	t.Liked = liked != 0
	return t, err
}

func (d *DB) GetTrackByID(userID, id string) (*Track, error) {
	row := d.QueryRow(`
		SELECT `+trackSelectCols+`
		FROM tracks t
		JOIN albums al ON al.id = t.album_id
		JOIN artists ar ON ar.id = t.artist_id
		LEFT JOIN likes l ON l.track_id = t.id AND l.user_id = ?
		WHERE t.id = ?`, userID, id)
	t, err := scanTrack(row)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (d *DB) ListTracks(userID string, limit, offset int, sort string) ([]Track, error) {
	orderBy := "t.created_at DESC"
	switch sort {
	case "title":
		orderBy = "t.title COLLATE NOCASE ASC"
	case "artist":
		orderBy = "ar.sort_name ASC, al.sort_title ASC, t.disc_number ASC, t.track_number ASC"
	case "popular":
		orderBy = "t.play_count DESC, t.created_at DESC"
	case "random":
		orderBy = "RANDOM()"
	}
	rows, err := d.Query(`
		SELECT `+trackSelectCols+`
		FROM tracks t
		JOIN albums al ON al.id = t.album_id
		JOIN artists ar ON ar.id = t.artist_id
		LEFT JOIN likes l ON l.track_id = t.id AND l.user_id = ?
		ORDER BY `+orderBy+`
		LIMIT ? OFFSET ?`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tracks := make([]Track, 0)
	for rows.Next() {
		t, err := scanTrack(rows)
		if err != nil {
			return nil, err
		}
		tracks = append(tracks, t)
	}
	return tracks, rows.Err()
}

func (d *DB) ListAlbums(limit, offset int, sort, genre string) ([]Album, error) {
	orderBy := "al.created_at DESC"
	switch sort {
	case "title":
		orderBy = "al.sort_title ASC"
	case "artist":
		orderBy = "ar.sort_name ASC, al.year DESC, al.sort_title ASC"
	case "year":
		orderBy = "al.year DESC, al.sort_title ASC"
	case "random":
		orderBy = "RANDOM()"
	}
	where := ""
	args := []any{}
	if genre != "" {
		where = "WHERE al.genre = ? COLLATE NOCASE"
		args = append(args, genre)
	}
	args = append(args, limit, offset)
	rows, err := d.Query(`
		SELECT al.id, al.artist_id, ar.name, al.title, al.sort_title, al.year, al.genre,
		       al.mbid, al.artwork_id, al.dominant_color,
		       COUNT(t.id), COALESCE(SUM(t.duration_sec), 0), al.created_at, al.updated_at
		FROM albums al
		JOIN artists ar ON ar.id = al.artist_id
		LEFT JOIN tracks t ON t.album_id = al.id
		`+where+`
		GROUP BY al.id
		ORDER BY `+orderBy+`
		LIMIT ? OFFSET ?`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	albums := make([]Album, 0)
	for rows.Next() {
		var a Album
		if err := rows.Scan(
			&a.ID, &a.ArtistID, &a.ArtistName, &a.Title, &a.SortTitle, &a.Year, &a.Genre,
			&a.MBID, &a.ArtworkID, &a.DominantColor,
			&a.TrackCount, &a.TotalDuration, &a.CreatedAt, &a.UpdatedAt,
		); err != nil {
			return nil, err
		}
		albums = append(albums, a)
	}
	return albums, rows.Err()
}

func (d *DB) GetAlbumWithTracks(userID, albumID string) (*Album, []Track, error) {
	var a Album
	err := d.QueryRow(`
		SELECT al.id, al.artist_id, ar.name, al.title, al.sort_title, al.year, al.genre,
		       al.mbid, al.artwork_id, al.dominant_color,
		       COUNT(t.id), COALESCE(SUM(t.duration_sec), 0), al.created_at, al.updated_at
		FROM albums al
		JOIN artists ar ON ar.id = al.artist_id
		LEFT JOIN tracks t ON t.album_id = al.id
		WHERE al.id = ?
		GROUP BY al.id`, albumID).Scan(
		&a.ID, &a.ArtistID, &a.ArtistName, &a.Title, &a.SortTitle, &a.Year, &a.Genre,
		&a.MBID, &a.ArtworkID, &a.DominantColor,
		&a.TrackCount, &a.TotalDuration, &a.CreatedAt, &a.UpdatedAt,
	)
	if err != nil {
		return nil, nil, err
	}
	rows, err := d.Query(`
		SELECT `+trackSelectCols+`
		FROM tracks t
		JOIN albums al ON al.id = t.album_id
		JOIN artists ar ON ar.id = t.artist_id
		LEFT JOIN likes l ON l.track_id = t.id AND l.user_id = ?
		WHERE t.album_id = ?
		ORDER BY t.disc_number ASC, t.track_number ASC, t.title COLLATE NOCASE ASC`, userID, albumID)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	tracks := make([]Track, 0)
	for rows.Next() {
		t, err := scanTrack(rows)
		if err != nil {
			return nil, nil, err
		}
		tracks = append(tracks, t)
	}
	return &a, tracks, rows.Err()
}

func (d *DB) ListArtists(limit, offset int, sort string) ([]Artist, error) {
	orderBy := "ar.sort_name ASC"
	switch sort {
	case "recent":
		orderBy = "ar.created_at DESC"
	case "random":
		orderBy = "RANDOM()"
	}
	rows, err := d.Query(`
		SELECT ar.id, ar.name, ar.sort_name, ar.mbid, ar.bio,
		       CASE WHEN ar.artwork_id != '' THEN ar.artwork_id
		            ELSE COALESCE((SELECT al.artwork_id FROM albums al WHERE al.artist_id = ar.id AND al.artwork_id != '' LIMIT 1), '')
		       END,
		       (SELECT COUNT(*) FROM albums al WHERE al.artist_id = ar.id),
		       (SELECT COUNT(*) FROM tracks t WHERE t.artist_id = ar.id),
		       ar.created_at, ar.updated_at
		FROM artists ar
		ORDER BY `+orderBy+`
		LIMIT ? OFFSET ?`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	artists := make([]Artist, 0)
	for rows.Next() {
		var a Artist
		if err := rows.Scan(
			&a.ID, &a.Name, &a.SortName, &a.MBID, &a.Bio, &a.ArtworkID,
			&a.AlbumCount, &a.TrackCount, &a.CreatedAt, &a.UpdatedAt,
		); err != nil {
			return nil, err
		}
		artists = append(artists, a)
	}
	return artists, rows.Err()
}

func (d *DB) GetArtistDetail(userID, artistID string) (*Artist, []Album, []Track, error) {
	var a Artist
	err := d.QueryRow(`
		SELECT ar.id, ar.name, ar.sort_name, ar.mbid, ar.bio,
		       CASE WHEN ar.artwork_id != '' THEN ar.artwork_id
		            ELSE COALESCE((SELECT al.artwork_id FROM albums al WHERE al.artist_id = ar.id AND al.artwork_id != '' LIMIT 1), '')
		       END,
		       (SELECT COUNT(*) FROM albums al WHERE al.artist_id = ar.id),
		       (SELECT COUNT(*) FROM tracks t WHERE t.artist_id = ar.id),
		       ar.created_at, ar.updated_at
		FROM artists ar WHERE ar.id = ?`, artistID).Scan(
		&a.ID, &a.Name, &a.SortName, &a.MBID, &a.Bio, &a.ArtworkID,
		&a.AlbumCount, &a.TrackCount, &a.CreatedAt, &a.UpdatedAt,
	)
	if err != nil {
		return nil, nil, nil, err
	}

	albumRows, err := d.Query(`
		SELECT al.id, al.artist_id, ar.name, al.title, al.sort_title, al.year, al.genre,
		       al.mbid, al.artwork_id, al.dominant_color,
		       COUNT(t.id), COALESCE(SUM(t.duration_sec), 0), al.created_at, al.updated_at
		FROM albums al
		JOIN artists ar ON ar.id = al.artist_id
		LEFT JOIN tracks t ON t.album_id = al.id
		WHERE al.artist_id = ?
		GROUP BY al.id
		ORDER BY al.year DESC, al.sort_title ASC`, artistID)
	if err != nil {
		return nil, nil, nil, err
	}
	defer albumRows.Close()
	albums := make([]Album, 0)
	for albumRows.Next() {
		var al Album
		if err := albumRows.Scan(
			&al.ID, &al.ArtistID, &al.ArtistName, &al.Title, &al.SortTitle, &al.Year, &al.Genre,
			&al.MBID, &al.ArtworkID, &al.DominantColor,
			&al.TrackCount, &al.TotalDuration, &al.CreatedAt, &al.UpdatedAt,
		); err != nil {
			return nil, nil, nil, err
		}
		albums = append(albums, al)
	}

	trackRows, err := d.Query(`
		SELECT `+trackSelectCols+`
		FROM tracks t
		JOIN albums al ON al.id = t.album_id
		JOIN artists ar ON ar.id = t.artist_id
		LEFT JOIN likes l ON l.track_id = t.id AND l.user_id = ?
		WHERE t.artist_id = ?
		ORDER BY t.play_count DESC, al.year DESC, t.disc_number ASC, t.track_number ASC
		LIMIT 25`, userID, artistID)
	if err != nil {
		return nil, nil, nil, err
	}
	defer trackRows.Close()
	tracks := make([]Track, 0)
	for trackRows.Next() {
		t, err := scanTrack(trackRows)
		if err != nil {
			return nil, nil, nil, err
		}
		tracks = append(tracks, t)
	}
	return &a, albums, tracks, nil
}

func (d *DB) ListGenres() ([]GenreSummary, error) {
	rows, err := d.Query(`
		SELECT t.genre, COUNT(t.id), COUNT(DISTINCT t.album_id),
		       COALESCE((SELECT al.artwork_id FROM albums al WHERE al.genre = t.genre AND al.artwork_id != '' LIMIT 1), '')
		FROM tracks t
		WHERE t.genre != ''
		GROUP BY t.genre COLLATE NOCASE
		ORDER BY COUNT(t.id) DESC
		LIMIT 40`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]GenreSummary, 0)
	for rows.Next() {
		var g GenreSummary
		if err := rows.Scan(&g.Name, &g.TrackCount, &g.AlbumCount, &g.ArtworkID); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

func (d *DB) Search(userID, query string) (*SearchResults, error) {
	like := "%" + strings.TrimSpace(query) + "%"
	res := &SearchResults{
		Tracks:    make([]Track, 0),
		Albums:    make([]Album, 0),
		Artists:   make([]Artist, 0),
		Playlists: make([]Playlist, 0),
	}

	// Tracks
	tRows, err := d.Query(`
		SELECT `+trackSelectCols+`
		FROM tracks t
		JOIN albums al ON al.id = t.album_id
		JOIN artists ar ON ar.id = t.artist_id
		LEFT JOIN likes l ON l.track_id = t.id AND l.user_id = ?
		WHERE t.title LIKE ? OR ar.name LIKE ? OR al.title LIKE ? OR t.genre LIKE ?
		ORDER BY CASE WHEN t.title LIKE ? THEN 0 ELSE 1 END, t.play_count DESC, t.title COLLATE NOCASE ASC
		LIMIT 30`, userID, like, like, like, like, strings.TrimSpace(query)+"%")
	if err == nil {
		defer tRows.Close()
		for tRows.Next() {
			if t, err := scanTrack(tRows); err == nil {
				res.Tracks = append(res.Tracks, t)
			}
		}
	}

	// Albums
	aRows, err := d.Query(`
		SELECT al.id, al.artist_id, ar.name, al.title, al.sort_title, al.year, al.genre,
		       al.mbid, al.artwork_id, al.dominant_color,
		       COUNT(t.id), COALESCE(SUM(t.duration_sec), 0), al.created_at, al.updated_at
		FROM albums al
		JOIN artists ar ON ar.id = al.artist_id
		LEFT JOIN tracks t ON t.album_id = al.id
		WHERE al.title LIKE ? OR ar.name LIKE ? OR al.genre LIKE ?
		GROUP BY al.id
		ORDER BY al.sort_title ASC
		LIMIT 20`, like, like, like)
	if err == nil {
		defer aRows.Close()
		for aRows.Next() {
			var a Album
			if err := aRows.Scan(
				&a.ID, &a.ArtistID, &a.ArtistName, &a.Title, &a.SortTitle, &a.Year, &a.Genre,
				&a.MBID, &a.ArtworkID, &a.DominantColor,
				&a.TrackCount, &a.TotalDuration, &a.CreatedAt, &a.UpdatedAt,
			); err == nil {
				res.Albums = append(res.Albums, a)
			}
		}
	}

	// Artists
	arRows, err := d.Query(`
		SELECT ar.id, ar.name, ar.sort_name, ar.mbid, ar.bio,
		       CASE WHEN ar.artwork_id != '' THEN ar.artwork_id
		            ELSE COALESCE((SELECT al.artwork_id FROM albums al WHERE al.artist_id = ar.id AND al.artwork_id != '' LIMIT 1), '')
		       END,
		       (SELECT COUNT(*) FROM albums al WHERE al.artist_id = ar.id),
		       (SELECT COUNT(*) FROM tracks t WHERE t.artist_id = ar.id),
		       ar.created_at, ar.updated_at
		FROM artists ar
		WHERE ar.name LIKE ?
		ORDER BY ar.sort_name ASC
		LIMIT 20`, like)
	if err == nil {
		defer arRows.Close()
		for arRows.Next() {
			var ar Artist
			if err := arRows.Scan(
				&ar.ID, &ar.Name, &ar.SortName, &ar.MBID, &ar.Bio, &ar.ArtworkID,
				&ar.AlbumCount, &ar.TrackCount, &ar.CreatedAt, &ar.UpdatedAt,
			); err == nil {
				res.Artists = append(res.Artists, ar)
			}
		}
	}

	// Playlists
	pRows, err := d.Query(`
		SELECT p.id, p.user_id, p.name, p.description, p.artwork_id,
		       COUNT(pt.track_id), COALESCE(SUM(t.duration_sec), 0), p.created_at, p.updated_at
		FROM playlists p
		LEFT JOIN playlist_tracks pt ON pt.playlist_id = p.id
		LEFT JOIN tracks t ON t.id = pt.track_id
		WHERE p.user_id = ? AND (p.name LIKE ? OR p.description LIKE ?)
		GROUP BY p.id
		ORDER BY p.updated_at DESC
		LIMIT 10`, userID, like, like)
	if err == nil {
		defer pRows.Close()
		for pRows.Next() {
			var p Playlist
			if err := pRows.Scan(
				&p.ID, &p.UserID, &p.Name, &p.Description, &p.ArtworkID,
				&p.TrackCount, &p.TotalDuration, &p.CreatedAt, &p.UpdatedAt,
			); err == nil {
				p.CoverArtIDs = d.getPlaylistCoverArts(p.ID)
				res.Playlists = append(res.Playlists, p)
			}
		}
	}

	return res, nil
}

// --- Likes & History ---

func (d *DB) ToggleLike(userID, trackID string) (bool, error) {
	var exists int
	err := d.QueryRow(`SELECT COUNT(*) FROM likes WHERE user_id = ? AND track_id = ?`, userID, trackID).Scan(&exists)
	if err != nil {
		return false, err
	}
	if exists > 0 {
		_, err = d.Exec(`DELETE FROM likes WHERE user_id = ? AND track_id = ?`, userID, trackID)
		return false, err
	}
	_, err = d.Exec(`INSERT INTO likes (user_id, track_id, created_at) VALUES (?, ?, ?)`, userID, trackID, NowUnix())
	return true, err
}

func (d *DB) ListLikedTracks(userID string) ([]Track, error) {
	rows, err := d.Query(`
		SELECT `+trackSelectCols+`
		FROM likes l
		JOIN tracks t ON t.id = l.track_id
		JOIN albums al ON al.id = t.album_id
		JOIN artists ar ON ar.id = t.artist_id
		WHERE l.user_id = ?
		ORDER BY l.created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tracks := make([]Track, 0)
	for rows.Next() {
		t, err := scanTrack(rows)
		if err != nil {
			return nil, err
		}
		tracks = append(tracks, t)
	}
	return tracks, rows.Err()
}

func (d *DB) RecordPlay(userID, trackID string) error {
	now := NowUnix()
	_, err := d.Exec(`UPDATE tracks SET play_count = play_count + 1, last_played_at = ? WHERE id = ?`, now, trackID)
	if err != nil {
		return err
	}
	_, err = d.Exec(`INSERT INTO play_history (user_id, track_id, played_at) VALUES (?, ?, ?)`, userID, trackID, now)
	return err
}

func (d *DB) RecentlyPlayedTracks(userID string, limit int) ([]Track, error) {
	rows, err := d.Query(`
		SELECT `+trackSelectCols+`
		FROM (
			SELECT track_id, MAX(played_at) AS last_played
			FROM play_history
			WHERE user_id = ?
			GROUP BY track_id
			ORDER BY last_played DESC
			LIMIT ?
		) recent
		JOIN tracks t ON t.id = recent.track_id
		JOIN albums al ON al.id = t.album_id
		JOIN artists ar ON ar.id = t.artist_id
		LEFT JOIN likes l ON l.track_id = t.id AND l.user_id = ?
		ORDER BY recent.last_played DESC`, userID, limit, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tracks := make([]Track, 0)
	for rows.Next() {
		t, err := scanTrack(rows)
		if err != nil {
			return nil, err
		}
		tracks = append(tracks, t)
	}
	return tracks, rows.Err()
}

// --- Playlists ---

func (d *DB) getPlaylistCoverArts(playlistID string) []string {
	rows, err := d.Query(`
		SELECT DISTINCT CASE WHEN t.artwork_id != '' THEN t.artwork_id ELSE al.artwork_id END AS art
		FROM playlist_tracks pt
		JOIN tracks t ON t.id = pt.track_id
		JOIN albums al ON al.id = t.album_id
		WHERE pt.playlist_id = ? AND art != ''
		ORDER BY pt.position ASC
		LIMIT 4`, playlistID)
	if err != nil {
		return []string{}
	}
	defer rows.Close()
	arts := make([]string, 0, 4)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err == nil && id != "" {
			arts = append(arts, id)
		}
	}
	return arts
}

func (d *DB) CreatePlaylist(userID, name, description string) (*Playlist, error) {
	now := NowUnix()
	p := &Playlist{
		ID:          NewID(),
		UserID:      userID,
		Name:        strings.TrimSpace(name),
		Description: strings.TrimSpace(description),
		CoverArtIDs: []string{},
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if p.Name == "" {
		p.Name = "My Playlist"
	}
	_, err := d.Exec(
		`INSERT INTO playlists (id, user_id, name, description, artwork_id, created_at, updated_at) VALUES (?, ?, ?, ?, '', ?, ?)`,
		p.ID, p.UserID, p.Name, p.Description, p.CreatedAt, p.UpdatedAt,
	)
	return p, err
}

func (d *DB) ListPlaylists(userID string) ([]Playlist, error) {
	rows, err := d.Query(`
		SELECT p.id, p.user_id, p.name, p.description, p.artwork_id,
		       COUNT(pt.track_id), COALESCE(SUM(t.duration_sec), 0), p.created_at, p.updated_at
		FROM playlists p
		LEFT JOIN playlist_tracks pt ON pt.playlist_id = p.id
		LEFT JOIN tracks t ON t.id = pt.track_id
		WHERE p.user_id = ?
		GROUP BY p.id
		ORDER BY p.updated_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Playlist, 0)
	for rows.Next() {
		var p Playlist
		if err := rows.Scan(
			&p.ID, &p.UserID, &p.Name, &p.Description, &p.ArtworkID,
			&p.TrackCount, &p.TotalDuration, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, err
		}
		p.CoverArtIDs = d.getPlaylistCoverArts(p.ID)
		out = append(out, p)
	}
	return out, rows.Err()
}

func (d *DB) GetPlaylistWithTracks(userID, playlistID string) (*Playlist, []Track, error) {
	var p Playlist
	err := d.QueryRow(`
		SELECT p.id, p.user_id, p.name, p.description, p.artwork_id,
		       COUNT(pt.track_id), COALESCE(SUM(t.duration_sec), 0), p.created_at, p.updated_at
		FROM playlists p
		LEFT JOIN playlist_tracks pt ON pt.playlist_id = p.id
		LEFT JOIN tracks t ON t.id = pt.track_id
		WHERE p.id = ? AND p.user_id = ?
		GROUP BY p.id`, playlistID, userID).Scan(
		&p.ID, &p.UserID, &p.Name, &p.Description, &p.ArtworkID,
		&p.TrackCount, &p.TotalDuration, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, nil, err
	}
	p.CoverArtIDs = d.getPlaylistCoverArts(p.ID)

	rows, err := d.Query(`
		SELECT `+trackSelectCols+`
		FROM playlist_tracks pt
		JOIN tracks t ON t.id = pt.track_id
		JOIN albums al ON al.id = t.album_id
		JOIN artists ar ON ar.id = t.artist_id
		LEFT JOIN likes l ON l.track_id = t.id AND l.user_id = ?
		WHERE pt.playlist_id = ?
		ORDER BY pt.position ASC`, userID, playlistID)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	tracks := make([]Track, 0)
	for rows.Next() {
		t, err := scanTrack(rows)
		if err != nil {
			return nil, nil, err
		}
		tracks = append(tracks, t)
	}
	return &p, tracks, rows.Err()
}

func (d *DB) UpdatePlaylist(userID, playlistID, name, description string) error {
	res, err := d.Exec(
		`UPDATE playlists SET name = ?, description = ?, updated_at = ? WHERE id = ? AND user_id = ?`,
		strings.TrimSpace(name), strings.TrimSpace(description), NowUnix(), playlistID, userID,
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (d *DB) DeletePlaylist(userID, playlistID string) error {
	_, err := d.Exec(`DELETE FROM playlists WHERE id = ? AND user_id = ?`, playlistID, userID)
	return err
}

func (d *DB) AddTrackToPlaylist(userID, playlistID, trackID string) error {
	var owner string
	if err := d.QueryRow(`SELECT user_id FROM playlists WHERE id = ?`, playlistID).Scan(&owner); err != nil {
		return err
	}
	if owner != userID {
		return fmt.Errorf("forbidden")
	}
	var maxPos int
	_ = d.QueryRow(`SELECT COALESCE(MAX(position), -1) FROM playlist_tracks WHERE playlist_id = ?`, playlistID).Scan(&maxPos)
	now := NowUnix()
	_, err := d.Exec(
		`INSERT INTO playlist_tracks (playlist_id, track_id, position, added_at) VALUES (?, ?, ?, ?)`,
		playlistID, trackID, maxPos+1, now,
	)
	if err == nil {
		_, _ = d.Exec(`UPDATE playlists SET updated_at = ? WHERE id = ?`, now, playlistID)
	}
	return err
}

func (d *DB) RemoveTrackFromPlaylist(userID, playlistID, trackID string) error {
	var owner string
	if err := d.QueryRow(`SELECT user_id FROM playlists WHERE id = ?`, playlistID).Scan(&owner); err != nil {
		return err
	}
	if owner != userID {
		return fmt.Errorf("forbidden")
	}
	_, err := d.Exec(`DELETE FROM playlist_tracks WHERE playlist_id = ? AND track_id = ?`, playlistID, trackID)
	if err == nil {
		_, _ = d.Exec(`UPDATE playlists SET updated_at = ? WHERE id = ?`, NowUnix(), playlistID)
	}
	return err
}

// --- Stats ---

func (d *DB) GetStats(userID string) (*LibraryStats, error) {
	s := &LibraryStats{}
	_ = d.QueryRow(`SELECT COUNT(*), COALESCE(SUM(duration_sec), 0), COALESCE(SUM(file_size), 0) FROM tracks`).
		Scan(&s.Tracks, &s.TotalDuration, &s.TotalBytes)
	_ = d.QueryRow(`SELECT COUNT(*) FROM albums`).Scan(&s.Albums)
	_ = d.QueryRow(`SELECT COUNT(*) FROM artists`).Scan(&s.Artists)
	_ = d.QueryRow(`SELECT COUNT(*) FROM playlists WHERE user_id = ?`, userID).Scan(&s.Playlists)
	_ = d.QueryRow(`SELECT COUNT(DISTINCT LOWER(genre)) FROM tracks WHERE genre != ''`).Scan(&s.Genres)
	return s, nil
}
