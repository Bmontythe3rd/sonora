# Sonora Architecture Reference (Backend → Frontend → Android)

This document describes the complete technical architecture of **Sonora**, from storage and audio ingestion on the Go server to the embedded React web player and the native Kotlin/Compose Android companion app.

---

## 1. High-Level System Overview

```mermaid
flowchart LR
    subgraph Storage["Music Storage"]
        NAS["SMB2/3 NAS Share\n(Synology / TrueNAS / Unraid / Samba)"]
        NFS["Mounted NFS / Local Folders"]
    end

    subgraph Server["Sonora Server (Single Go Binary + SQLite + FFmpeg)"]
        SMB["Pure-Go SMB2/3 Client\n(internal/storage)"]
        SCAN["Incremental Scanner & Watcher\n(internal/scanner)"]
        PROBE["FFprobe Metadata & Art Extractor\n(internal/media)"]
        ENRICH["Keyless Online Enricher\n(MusicBrainz, CAA, iTunes, Deezer)"]
        DB[("SQLite WAL\nsonora.db")]
        ART["Artwork Store +\nDominant Color Cache"]
        TRANSCODE["Direct Range Server &\nFFmpeg Transcoder"]
        API["HTTP API + JWT + TOTP 2FA +\nRBAC Middleware"]
        EMBED["Embedded React SPA\n(go:embed web/dist)"]
    end

    subgraph Clients["Clients"]
        WEB["Browser Web App\n(React 19 + Tailwind)"]
        AND["Android Companion APK\n(Kotlin + Compose + Media3)"]
    end

    NAS <--> SMB
    SMB --> SCAN
    NFS --> SCAN
    SCAN --> PROBE
    PROBE --> DB
    PROBE --> ART
    SCAN --> ENRICH
    ENRICH --> DB
    ENRICH --> ART
    SMB --> TRANSCODE
    NFS --> TRANSCODE
    DB <--> API
    ART --> API
    TRANSCODE --> API
    EMBED --> API
    API <--> WEB
    API <--> AND
```

---

## 2. Backend Architecture (Go 1.24 + Pure-Go SQLite)

Sonora compiles to a **single static Linux binary** (`CGO_ENABLED=0`) using `modernc.org/sqlite`, requiring only `ffmpeg` / `ffprobe` on the host or container.

### Package Breakdown

| Package | Path | Responsibility |
| --- | --- | --- |
| **Entrypoint** | `cmd/sonora/main.go` | Loads env/flag config, initializes SQLite, artwork store, enricher, scanner, transcoder, HTTP server, and handles graceful `SIGINT`/`SIGTERM` shutdown. |
| **Config** | `internal/config/config.go` | Parses `SONORA_*` environment variables and CLI flags, ensures persistent data directories (`artwork/`, `nas-mirrors/`, `nas-cache/`), and auto-generates a persistent random JWT/encryption master key (`.jwt_secret`) if not provided. |
| **Database** | `internal/db/` | SQLite in WAL mode (`foreign_keys=ON`, `busy_timeout=10000`). Includes automatic forward-compatible schema migrations (`db.go`), library queries (`queries.go`), user RBAC & 2FA persistence (`users.go`), and NAS/folder source management (`sources.go`). |
| **Auth & Security** | `internal/auth/` | `bcrypt` password hashing, stdlib HS256 JWT with `token_version` & `purpose` (`access` vs `2fa_challenge`), pure-Go RFC 6238 TOTP (`totp.go`), local offline PNG QR generation (`qr.go`), and AES-256-GCM encryption for stored NAS passwords (`crypto.go`). |
| **Storage (NAS)** | `internal/storage/smb.go` | Pure-Go SMB2/3 client (`go-smb2`) that connects directly to NAS shares in user-space (zero root privileges or kernel `mount.cifs` required). Supports connection tests, recursive walks (skipping `#recycle`/`@eaDir`), direct `io.ReadSeeker` streaming, and file copies. |
| **Media Engine** | `internal/media/` | `formats.go` (30+ audio formats & browser-native codec matrix), `ffprobe.go` (universal tag/stream probing, embedded art extraction, sidecar `.lrc` lyrics, folder/filename fallback heuristics), and `transcoder.go` (direct HTTP `206 Partial Content` Range streaming for local & SMB files + concurrent-limited on-the-fly FFmpeg transcoding to MP3/Opus/AAC/FLAC). |
| **Metadata & Art** | `internal/metadata/` | `artwork.go` (content-addressed SHA-256 image cache, local folder cover discovery, RGB quantization vibrant dominant-color extractor) and `enricher.go` (polite rate-limited keyless lookups against MusicBrainz, Cover Art Archive, iTunes Search API, and Deezer Public API). |
| **Scanner** | `internal/scanner/scanner.go` | Incremental `mtime`-based diff scanner across the default local directory and every enabled `music_sources` entry (local/NFS folders + SMB NAS shares in `stream` or `mirror` mode), live `fsnotify` watching on local folders, periodic scheduled rescans, orphan pruning, and background enrichment dispatch. |
| **HTTP API** | `internal/api/` | Go 1.22+ `http.ServeMux` router (`router.go`), library & streaming handlers (`handlers.go`), 2FA & Admin User RBAC handlers (`handlers_admin_auth.go`), Music Sources & direct SMB streaming handlers (`handlers_sources.go`), and embedded SPA fallback. |

---

## 3. SQLite Database Schema

All persistent state lives in `<data-dir>/sonora.db`:

- **`users`**: `id`, `username`, `display_name`, `password_hash`, `is_admin`, `role` (`admin` | `curator` | `listener`), `is_active`, `can_stream`, `can_manage_playlists`, `can_download`, `totp_enabled`, `totp_secret`, `totp_pending_secret`, `totp_recovery_hashes` (JSON array of bcrypt hashes), `token_version`, `last_login_at`, `created_at`.
- **`music_sources`**: `id`, `name`, `type` (`smb` | `local`), `sync_mode` (`stream` | `mirror`), `local_path`, `host`, `port`, `share`, `subpath`, `username`, `password_enc` (AES-256-GCM), `domain`, `enabled`, `last_sync_at`, `last_error`, `created_at`.
- **`artists`**: `id`, `name`, `sort_name`, `mbid`, `bio`, `artwork_id`, `enriched_at`, timestamps.
- **`albums`**: `id`, `artist_id`, `title`, `sort_title`, `year`, `genre`, `mbid`, `artwork_id`, `dominant_color`, `enriched_at`, timestamps.
- **`tracks`**: `id`, `album_id`, `artist_id`, `album_artist`, `title`, `track_number`, `disc_number`, `duration_sec`, `year`, `genre`, `file_path` (local path or `smb://<sourceId>/<relPath>`), `source_id`, `file_size`, `file_mtime`, `format`, `codec`, `bitrate`, `sample_rate`, `bit_depth`, `channels`, `artwork_id`, `lyrics`, `play_count`, `last_played_at`, timestamps.
- **`playlists`** & **`playlist_tracks`**: Per-user ordered playlists with automatic 2×2 mosaic album cover resolution.
- **`likes`** & **`play_history`**: Per-user Liked Songs and chronological listening history.

---

## 4. Security, RBAC & 2FA Design

1. **Authentication Flow**:
   - First boot has zero users → `/api/auth/status` returns `needsSetup: true` → `/api/auth/setup` creates the initial `admin` user.
   - Standard login (`POST /api/auth/login`):
     - If `totp_enabled == false`, returns `{ token, user }`.
     - If `totp_enabled == true`, returns `{ requires2FA: true, challengeToken }` (5-minute JWT with `purpose: "2fa_challenge"` that is rejected by all normal endpoints).
   - 2FA completion (`POST /api/auth/login/2fa`): validates either a 6-digit RFC 6238 TOTP code (±30s skew window) or a single-use recovery backup code (consumed immediately upon use), then issues a 30-day access JWT.
2. **Live Session & RBAC Enforcement (`requireAuth` / `requireAdmin`)**:
   - Every authenticated request verifies the JWT signature, `purpose == "access"`, live `is_active == true`, and `claims.TokenVersion == user.TokenVersion`.
   - Suspending a user, changing a password, or clicking **Force Sign Out** increments `token_version` and revokes all existing tokens immediately.
   - Granular flags are enforced per request:
     - `canStream == false` → `403 Forbidden` on `/api/stream/{id}`.
     - `canManagePlaylists == false` → `403 Forbidden` on playlist create/update/delete/add/remove.
     - `canDownload == false` → `/api/stream/{id}` caps quality to a `192k` transcode (no raw lossless pass-through).

---

## 5. REST API Reference

### Auth & Account Security
| Method | Endpoint | Auth | Purpose |
| --- | --- | --- | --- |
| `GET` | `/api/health` | Public | Healthcheck (`{"status":"ok"}`) |
| `GET` | `/api/auth/status` | Public | Returns `needsSetup` status |
| `POST` | `/api/auth/setup` | Public (1st run) | Creates initial Admin account |
| `POST` | `/api/auth/login` | Public | Password login (or returns 2FA challenge) |
| `POST` | `/api/auth/login/2fa` | Challenge JWT | Completes TOTP / recovery code login |
| `GET` | `/api/auth/me` | User | Current user profile & permissions |
| `POST` | `/api/auth/password` | User | Change password & revoke other sessions |
| `POST` | `/api/auth/2fa/setup` | User | Generate pending TOTP secret + local PNG QR |
| `POST` | `/api/auth/2fa/verify` | User | Verify 6-digit code, enable 2FA, return 8 recovery codes |
| `POST` | `/api/auth/2fa/disable` | User | Disable 2FA (requires password + TOTP/recovery code) |

### Library, Playback & Playlists
| Method | Endpoint | Auth | Purpose |
| --- | --- | --- | --- |
| `GET` | `/api/home` | User | Home feed (recently played, recent albums, top tracks, artists, stats) |
| `GET` | `/api/search?q=...` | User | Search across tracks, albums, artists, playlists |
| `GET` | `/api/tracks`, `/api/tracks/{id}` | User | List/fetch tracks |
| `GET` | `/api/albums`, `/api/albums/{id}` | User | List/fetch albums with tracks |
| `GET` | `/api/artists`, `/api/artists/{id}` | User | List/fetch artist details, popular tracks, discography |
| `GET` | `/api/genres` | User | Genre summaries for Search browse cards |
| `GET` | `/api/art/{id}` | Public (cached) | Content-addressed cover art (`Cache-Control: immutable`) |
| `GET` | `/api/stream/{id}` | User (`canStream`) | Direct Range stream (local or SMB) or FFmpeg transcode (`?quality=original\|320\|256\|192\|128&format=mp3\|opus&offset=sec`) |
| `POST` | `/api/tracks/{id}/play` | User | Record play count & history |
| `POST` | `/api/tracks/{id}/like` | User | Toggle Liked Songs |
| `GET` | `/api/likes` | User | List Liked Songs |
| `GET/POST` | `/api/playlists` | User | List / create playlists |
| `GET/PUT/DELETE` | `/api/playlists/{id}` | User | View / rename / delete playlist |
| `POST/DELETE` | `/api/playlists/{id}/tracks[/{trackId}]` | User | Add / remove track in playlist |

### Admin Endpoints (`requireAdmin`)
| Method | Endpoint | Purpose |
| --- | --- | --- |
| `GET/POST` | `/api/admin/scan` | Check scan progress / trigger incremental or `?full=true` scan |
| `POST` | `/api/admin/enrich` | Trigger online metadata & cover art discovery |
| `GET` | `/api/admin/stats` | Library stats & active music directory |
| `GET/POST` | `/api/admin/users` | List / create users with roles & permissions |
| `PUT/DELETE` | `/api/admin/users/{id}` | Edit user access/password / delete user |
| `POST` | `/api/admin/users/{id}/reset-2fa` | Emergency 2FA reset & session revocation |
| `POST` | `/api/admin/users/{id}/revoke-sessions` | Force sign out all devices |
| `GET/POST` | `/api/admin/sources` | List / add SMB NAS shares or local/NFS folders |
| `POST` | `/api/admin/sources/test` | Live-test SMB NAS share or folder connectivity |
| `PUT/DELETE` | `/api/admin/sources/{id}` | Update / remove music source (cleans indexed tracks & mirrors) |
| `POST` | `/api/admin/sources/{id}/scan` | Immediately sync a specific NAS share or folder |

---

## 6. Web Frontend Architecture (React 19 + TypeScript + Tailwind v4)

Located in `web/`, compiled with Vite, and embedded directly into the Go binary via `web/embed.go` (`//go:embed all:dist`):

- **State & Audio Engine (`web/src/context/PlayerContext.tsx`)**:
  - Manages an HTML5 `Audio` instance, queue, shuffle, repeat (`off` / `all` / `one`), volume, and quality/codec preferences persisted in `localStorage`.
  - Handles **seamless seeking on both direct and transcoded streams**: direct streams seek natively via HTTP Range requests; transcoded streams restart smoothly from `?offset=<seconds>` while preserving continuous timeline UI.
  - Registers browser **Media Session API** metadata & handlers for OS media keys and lock-screen artwork, plus keyboard shortcuts (`Space` play/pause, `M` mute).
- **Spotify-Inspired Layout (`web/src/App.tsx` + `components/` + `views/`)**:
  - 3-panel shell: persistent `Sidebar` (Home, Search, Account & Quality, Admin & Users, Your Library), scrollable main viewport with dynamic dominant-color headers, toggleable `RightDrawer` (Now Playing + Audio Stream Info + Lyrics + Queue), and persistent bottom `PlayerBar`.
  - `AdminView.tsx` + `MusicSourcesPanel.tsx`: Two-tab Admin Console for **Users & Access Control** and **Music Sources (NAS & Folders)**.
  - `SettingsView.tsx`: Self-service **2FA (TOTP) QR setup**, recovery codes, password change, transcoding settings, library scan controls, and Android pairing helper.

---

## 7. Native Android Companion App (Kotlin + Jetpack Compose + Media3)

Located in `android/` and compiled reproducibly into a sideloadable APK via `android/Dockerfile` or GitHub Actions:

- **Networking (`data/SonoraApi.kt`, `data/Models.kt`, `data/SessionStore.kt`)**:
  - OkHttp + `kotlinx.serialization` client persisting server URL, JWT, username, and mobile streaming bitrate (`original` / `320` / `192` / `128`) in `SharedPreferences`.
  - Full 2-step **2FA (TOTP / recovery code)** login flow in `ui/LoginScreen.kt`.
- **Native Background Playback (`playback/PlaybackService.kt`, `playback/PlayerController.kt`)**:
  - Runs an AndroidX Media3 `MediaSessionService` + `ExoPlayer` foreground service with `C.USAGE_MEDIA` audio focus and `setHandleAudioBecomingNoisy(true)` (auto-pauses when headphones disconnect).
  - Supplies rich lock-screen artwork, notification shade controls, and Bluetooth/car media button support.
- **Compose UI (`ui/`)**:
  - Material 3 dark Spotify theme (`#000000` / `#121212` / `#1DB954`) with Home, Search, Library, Album/Artist/Playlist/Liked Songs screens, tinted Mini-Player, and full-screen Now Playing backdrop.
