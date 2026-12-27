package db

import (
	"database/sql"
	"strings"
)

const sourceSelectCols = `
	s.id, s.name, s.type, s.sync_mode, s.local_path, s.host, s.port, s.share, s.subpath,
	s.username, s.password_enc, s.domain, s.enabled, s.last_sync_at, s.last_error,
	(SELECT COUNT(*) FROM tracks t WHERE t.source_id = s.id),
	s.created_at
`

func scanSource(scanner interface{ Scan(dest ...any) error }) (*MusicSource, error) {
	var s MusicSource
	var enabled int
	err := scanner.Scan(
		&s.ID, &s.Name, &s.Type, &s.SyncMode, &s.LocalPath, &s.Host, &s.Port, &s.Share, &s.Subpath,
		&s.Username, &s.PasswordEnc, &s.Domain, &enabled, &s.LastSyncAt, &s.LastError,
		&s.TrackCount, &s.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	s.Enabled = enabled != 0
	s.HasPassword = s.PasswordEnc != ""
	if s.Port <= 0 {
		s.Port = 445
	}
	if s.SyncMode == "" {
		s.SyncMode = "stream"
	}
	return &s, nil
}

func (d *DB) ListMusicSources() ([]MusicSource, error) {
	rows, err := d.Query(`SELECT ` + sourceSelectCols + ` FROM music_sources s ORDER BY s.created_at ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]MusicSource, 0)
	for rows.Next() {
		s, err := scanSource(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *s)
	}
	return out, rows.Err()
}

func (d *DB) GetMusicSource(id string) (*MusicSource, error) {
	row := d.QueryRow(`SELECT `+sourceSelectCols+` FROM music_sources s WHERE s.id = ?`, id)
	return scanSource(row)
}

func (d *DB) CreateMusicSource(s *MusicSource) (*MusicSource, error) {
	if s.ID == "" {
		s.ID = NewID()
	}
	if s.Port <= 0 {
		s.Port = 445
	}
	if s.SyncMode != "mirror" {
		s.SyncMode = "stream"
	}
	s.Type = strings.ToLower(strings.TrimSpace(s.Type))
	if s.Type != "smb" {
		s.Type = "local"
	}
	s.CreatedAt = NowUnix()
	_, err := d.Exec(`
		INSERT INTO music_sources (
			id, name, type, sync_mode, local_path, host, port, share, subpath,
			username, password_enc, domain, enabled, last_sync_at, last_error, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0, '', ?)`,
		s.ID, strings.TrimSpace(s.Name), s.Type, s.SyncMode,
		strings.TrimSpace(s.LocalPath), strings.TrimSpace(s.Host), s.Port,
		strings.Trim(strings.TrimSpace(s.Share), `/\`), strings.Trim(strings.TrimSpace(s.Subpath), `/\`),
		strings.TrimSpace(s.Username), s.PasswordEnc, strings.TrimSpace(s.Domain),
		boolInt(s.Enabled), s.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return d.GetMusicSource(s.ID)
}

func (d *DB) UpdateMusicSource(s *MusicSource) (*MusicSource, error) {
	existing, err := d.GetMusicSource(s.ID)
	if err != nil {
		return nil, err
	}
	pwEnc := existing.PasswordEnc
	if s.PasswordEnc != "" {
		pwEnc = s.PasswordEnc
	}
	if s.Port <= 0 {
		s.Port = 445
	}
	if s.SyncMode != "mirror" {
		s.SyncMode = "stream"
	}
	_, err = d.Exec(`
		UPDATE music_sources SET
			name = ?, sync_mode = ?, local_path = ?, host = ?, port = ?,
			share = ?, subpath = ?, username = ?, password_enc = ?, domain = ?, enabled = ?
		WHERE id = ?`,
		strings.TrimSpace(s.Name), s.SyncMode, strings.TrimSpace(s.LocalPath),
		strings.TrimSpace(s.Host), s.Port, strings.Trim(strings.TrimSpace(s.Share), `/\`),
		strings.Trim(strings.TrimSpace(s.Subpath), `/\`), strings.TrimSpace(s.Username),
		pwEnc, strings.TrimSpace(s.Domain), boolInt(s.Enabled), s.ID,
	)
	if err != nil {
		return nil, err
	}
	return d.GetMusicSource(s.ID)
}

func (d *DB) UpdateMusicSourceSyncStatus(id, lastError string) {
	_, _ = d.Exec(
		`UPDATE music_sources SET last_sync_at = ?, last_error = ? WHERE id = ?`,
		NowUnix(), lastError, id,
	)
}

func (d *DB) DeleteMusicSource(id string) error {
	tx, err := d.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`DELETE FROM tracks WHERE source_id = ?`, id); err != nil {
		return err
	}
	res, err := tx.Exec(`DELETE FROM music_sources WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	if _, err := tx.Exec(`DELETE FROM albums WHERE id NOT IN (SELECT DISTINCT album_id FROM tracks)`); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM artists WHERE id NOT IN (SELECT DISTINCT artist_id FROM tracks UNION SELECT DISTINCT artist_id FROM albums)`); err != nil {
		return err
	}
	return tx.Commit()
}

func (d *DB) GetIndexedFilesBySource(sourceID string) (map[string]int64, error) {
	rows, err := d.Query(`SELECT file_path, file_mtime FROM tracks WHERE source_id = ?`, sourceID)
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
