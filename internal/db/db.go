package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

// DB wraps the SQLite database connection.
type DB struct {
	*sql.DB
}

// Open initializes the SQLite database with WAL mode and runs schema migrations.
func Open(path string) (*DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("create db dir: %w", err)
	}
	dsn := fmt.Sprintf("file:%s?_pragma=journal_mode(WAL)&_pragma=foreign_keys(ON)&_pragma=busy_timeout(10000)&_pragma=synchronous(NORMAL)", path)
	sqldb, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	sqldb.SetMaxOpenConns(1) // SQLite works best with serialized writers
	sqldb.SetMaxIdleConns(1)
	sqldb.SetConnMaxLifetime(0)

	if err := sqldb.Ping(); err != nil {
		_ = sqldb.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}

	d := &DB{DB: sqldb}
	if err := d.migrate(); err != nil {
		_ = sqldb.Close()
		return nil, fmt.Errorf("migrate sqlite: %w", err)
	}
	return d, nil
}

func (d *DB) migrate() error {
	schema := `
CREATE TABLE IF NOT EXISTS users (
	id TEXT PRIMARY KEY,
	username TEXT NOT NULL UNIQUE COLLATE NOCASE,
	display_name TEXT NOT NULL,
	password_hash TEXT NOT NULL,
	is_admin INTEGER NOT NULL DEFAULT 0,
	role TEXT NOT NULL DEFAULT 'listener',
	is_active INTEGER NOT NULL DEFAULT 1,
	can_stream INTEGER NOT NULL DEFAULT 1,
	can_manage_playlists INTEGER NOT NULL DEFAULT 1,
	can_download INTEGER NOT NULL DEFAULT 1,
	totp_enabled INTEGER NOT NULL DEFAULT 0,
	totp_secret TEXT NOT NULL DEFAULT '',
	totp_pending_secret TEXT NOT NULL DEFAULT '',
	totp_recovery_hashes TEXT NOT NULL DEFAULT '',
	totp_last_step INTEGER NOT NULL DEFAULT 0,
	token_version INTEGER NOT NULL DEFAULT 1,
	last_login_at INTEGER NOT NULL DEFAULT 0,
	created_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS artists (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL UNIQUE COLLATE NOCASE,
	sort_name TEXT NOT NULL,
	mbid TEXT NOT NULL DEFAULT '',
	bio TEXT NOT NULL DEFAULT '',
	artwork_id TEXT NOT NULL DEFAULT '',
	enriched_at INTEGER NOT NULL DEFAULT 0,
	created_at INTEGER NOT NULL,
	updated_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS albums (
	id TEXT PRIMARY KEY,
	artist_id TEXT NOT NULL REFERENCES artists(id) ON DELETE CASCADE,
	title TEXT NOT NULL,
	sort_title TEXT NOT NULL,
	year INTEGER NOT NULL DEFAULT 0,
	genre TEXT NOT NULL DEFAULT '',
	mbid TEXT NOT NULL DEFAULT '',
	artwork_id TEXT NOT NULL DEFAULT '',
	dominant_color TEXT NOT NULL DEFAULT '#1DB954',
	enriched_at INTEGER NOT NULL DEFAULT 0,
	created_at INTEGER NOT NULL,
	updated_at INTEGER NOT NULL,
	UNIQUE(artist_id, title COLLATE NOCASE)
);

CREATE TABLE IF NOT EXISTS tracks (
	id TEXT PRIMARY KEY,
	album_id TEXT NOT NULL REFERENCES albums(id) ON DELETE CASCADE,
	artist_id TEXT NOT NULL REFERENCES artists(id) ON DELETE CASCADE,
	album_artist TEXT NOT NULL DEFAULT '',
	title TEXT NOT NULL,
	track_number INTEGER NOT NULL DEFAULT 0,
	disc_number INTEGER NOT NULL DEFAULT 1,
	duration_sec REAL NOT NULL DEFAULT 0,
	year INTEGER NOT NULL DEFAULT 0,
	genre TEXT NOT NULL DEFAULT '',
	file_path TEXT NOT NULL UNIQUE,
	file_size INTEGER NOT NULL DEFAULT 0,
	file_mtime INTEGER NOT NULL DEFAULT 0,
	format TEXT NOT NULL DEFAULT '',
	codec TEXT NOT NULL DEFAULT '',
	bitrate INTEGER NOT NULL DEFAULT 0,
	sample_rate INTEGER NOT NULL DEFAULT 0,
	bit_depth INTEGER NOT NULL DEFAULT 0,
	channels INTEGER NOT NULL DEFAULT 2,
	artwork_id TEXT NOT NULL DEFAULT '',
	lyrics TEXT NOT NULL DEFAULT '',
	play_count INTEGER NOT NULL DEFAULT 0,
	last_played_at INTEGER NOT NULL DEFAULT 0,
	created_at INTEGER NOT NULL,
	updated_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS playlists (
	id TEXT PRIMARY KEY,
	user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	name TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	artwork_id TEXT NOT NULL DEFAULT '',
	created_at INTEGER NOT NULL,
	updated_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS playlist_tracks (
	playlist_id TEXT NOT NULL REFERENCES playlists(id) ON DELETE CASCADE,
	track_id TEXT NOT NULL REFERENCES tracks(id) ON DELETE CASCADE,
	position INTEGER NOT NULL,
	added_at INTEGER NOT NULL,
	PRIMARY KEY (playlist_id, track_id, position)
);

CREATE TABLE IF NOT EXISTS likes (
	user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	track_id TEXT NOT NULL REFERENCES tracks(id) ON DELETE CASCADE,
	created_at INTEGER NOT NULL,
	PRIMARY KEY (user_id, track_id)
);

CREATE TABLE IF NOT EXISTS play_history (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	track_id TEXT NOT NULL REFERENCES tracks(id) ON DELETE CASCADE,
	played_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS settings (
	key TEXT PRIMARY KEY,
	value TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS music_sources (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	type TEXT NOT NULL,
	sync_mode TEXT NOT NULL DEFAULT 'stream',
	local_path TEXT NOT NULL DEFAULT '',
	host TEXT NOT NULL DEFAULT '',
	port INTEGER NOT NULL DEFAULT 445,
	share TEXT NOT NULL DEFAULT '',
	subpath TEXT NOT NULL DEFAULT '',
	username TEXT NOT NULL DEFAULT '',
	password_enc TEXT NOT NULL DEFAULT '',
	domain TEXT NOT NULL DEFAULT '',
	enabled INTEGER NOT NULL DEFAULT 1,
	last_sync_at INTEGER NOT NULL DEFAULT 0,
	last_error TEXT NOT NULL DEFAULT '',
	created_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_tracks_album ON tracks(album_id);
CREATE INDEX IF NOT EXISTS idx_tracks_artist ON tracks(artist_id);
CREATE INDEX IF NOT EXISTS idx_tracks_genre ON tracks(genre);
CREATE INDEX IF NOT EXISTS idx_tracks_created ON tracks(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_albums_artist ON albums(artist_id);
CREATE INDEX IF NOT EXISTS idx_albums_created ON albums(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_play_history_user_time ON play_history(user_id, played_at DESC);
CREATE INDEX IF NOT EXISTS idx_likes_user_time ON likes(user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_playlist_tracks_pos ON playlist_tracks(playlist_id, position ASC);
`
	_, err := d.Exec(schema)
	if err != nil {
		return err
	}
	// Backwards-compatible column migrations for existing Sonora databases
	alterCols := []string{
		`ALTER TABLE users ADD COLUMN role TEXT NOT NULL DEFAULT 'listener'`,
		`ALTER TABLE users ADD COLUMN is_active INTEGER NOT NULL DEFAULT 1`,
		`ALTER TABLE users ADD COLUMN can_stream INTEGER NOT NULL DEFAULT 1`,
		`ALTER TABLE users ADD COLUMN can_manage_playlists INTEGER NOT NULL DEFAULT 1`,
		`ALTER TABLE users ADD COLUMN can_download INTEGER NOT NULL DEFAULT 1`,
		`ALTER TABLE users ADD COLUMN totp_enabled INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE users ADD COLUMN totp_secret TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE users ADD COLUMN totp_pending_secret TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE users ADD COLUMN totp_recovery_hashes TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE users ADD COLUMN totp_last_step INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE users ADD COLUMN token_version INTEGER NOT NULL DEFAULT 1`,
		`ALTER TABLE users ADD COLUMN last_login_at INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE tracks ADD COLUMN source_id TEXT NOT NULL DEFAULT ''`,
	}
	for _, stmt := range alterCols {
		_, _ = d.Exec(stmt)
	}
	// Ensure legacy admin rows have role='admin'
	_, _ = d.Exec(`UPDATE users SET role = 'admin' WHERE is_admin = 1 AND role != 'admin'`)
	return nil
}

func NowUnix() int64 {
	return time.Now().Unix()
}
