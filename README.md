# Sonora

**Sonora** is an open-source, self-hosted personal music player and streaming server inspired by Spotify and Navidrome — complete with direct **SMB/CIFS NAS share streaming**, **Admin User Management & RBAC**, **TOTP 2FA**, and a **native Android companion APK**.

## Highlights

- **Spotify-Inspired Web & Android UI**: Dark `#121212` / `#1DB954` interface with dynamic album-art color gradients, quick-pick home grid, instant search & genre browse cards, playlists with 2×2 mosaic covers, Liked Songs, Queue drawer, and Lyrics viewer.
- **Native NAS Share Support (SMB2/3 + NFS + Local)**: Connect directly to Synology, TrueNAS, Unraid, Windows, or Samba NAS shares from the Admin UI with zero root mounts or `fstab` required — stream straight from your NAS (no disk duplication) or pull & mirror locally.
- **Universal Audio Format Support & On-the-Fly FFmpeg Transcoding**: Supports 30+ formats (`MP3`, `FLAC`, `ALAC`, `M4A/AAC`, `OGG`, `Opus`, `WAV`, `AIFF`, `WMA`, `APE`, `WavPack`, `DSD/DSF/DFF`, `Musepack`, etc.) with HTTP Range direct play and configurable mobile bitrates (`Original`, `320k`, `256k`, `192k`, `128k` MP3/Opus).
- **Automatic Metadata & Album Art Discovery**: Reads embedded tags & cover art, folder covers (`cover.jpg`/`folder.png`), `.lrc` lyrics, and smart path heuristics, then enriches missing covers & artist portraits keyless via **MusicBrainz**, **Cover Art Archive**, **iTunes**, and **Deezer**.
- **User Management, RBAC & 2FA (TOTP)**: Multi-user Admin Console with roles (`Admin`, `Curator`, `Listener`), per-user permissions (`Stream`, `Playlists`, `Lossless`), instant session revocation, and RFC 6238 TOTP 2FA (local QR codes + 8 recovery backup codes) across both Web and Android.
- **Single Static Go Binary + SQLite**: Ultra-lightweight deployment on **Docker** or a fresh **Ubuntu Server**.

---

## Documentation

- **[Step-by-Step Setup & Installation Guide](docs/SETUP_GUIDE.md)** — Complete walkthrough from fresh server (Docker or Ubuntu) to 2FA setup, NAS connection, HTTPS remote access, Android APK sideloading, and backups.
- **[Full Architecture Guide (Backend → Frontend → Android)](docs/ARCHITECTURE.md)** — System diagrams, Go packages, SQLite schema, REST API reference, security/2FA design, React audio engine, and Android Media3 architecture.
- **[Music Ingestion & NAS Setup Guide](docs/MUSIC_AND_NAS_GUIDE.md)** — Deep dive into SMB/CIFS NAS shares, NFS mounts, local folders, metadata/artwork auto-discovery, and supported formats.

---

## Quick Start: Docker

```bash
docker compose up -d --build
```

Open `http://<your-server-ip>:4533`, create your Admin account, then add your NAS share under **Admin & Users → Music Sources (NAS)** (or mount a local/NFS folder in `docker-compose.yml`).

---

## Quick Start: Fresh Ubuntu Server (Bare Metal)

```bash
chmod +x scripts/install-ubuntu.sh
sudo ./scripts/install-ubuntu.sh /srv/music
```

Installs `ffmpeg`, compiles the single static `sonora` binary (with the React UI embedded), configures `/etc/sonora/sonora.env`, and enables the `sonora.service` systemd daemon.

---

## Android Companion APK (No Play Store Needed)

Build the signed APK reproducibly via Docker (no Android Studio needed):

```bash
chmod +x scripts/build-apk.sh
./scripts/build-apk.sh
```

Or download the prebuilt `sonora-android.apk` directly from **GitHub Actions → Build & Test Sonora → Artifacts**, sideload it onto your Android phone, and sign in with your Sonora server URL (2FA supported).
