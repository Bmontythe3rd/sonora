# Sonora

**Sonora** is an open-source, self-hosted personal music player and streaming server inspired by Spotify and Navidrome — paired with a native Android companion app (APK).

## Highlights

- **Spotify-inspired Web & Android UI**: Dark `#121212` / `#1DB954` interface with dynamic album-art dominant color gradients, quick-pick home grid, instant search, playlists with 2x2 mosaic artwork, liked songs, queue drawer, and lyrics display.
- **Universal Audio Format Support**: Uses `ffprobe` + `ffmpeg` to read and stream **all audio formats** (`MP3`, `FLAC`, `ALAC`, `M4A/AAC`, `OGG`, `Opus`, `WAV`, `AIFF`, `WMA`, `APE`, `WavPack`, `DSD/DSF/DFF`, `Musepack`, `MKA`, etc.).
- **On-the-Fly FFmpeg Transcoding**: Plays native formats directly with HTTP Range seeking, automatically transcodes unsupported formats, and supports mobile bitrate limits (`Original`, `320k`, `256k`, `192k`, `128k` MP3/Opus).
- **Automatic Metadata & Album Art Discovery**:
  1. Reads embedded tags (ID3, Vorbis, FLAC, MP4, WMA, etc.) + embedded cover art
  2. Falls back to folder artwork (`cover.jpg`, `folder.png`, etc.) & smart folder/filename heuristics
  3. Keyless online auto-enrichment via **MusicBrainz**, **Cover Art Archive**, **iTunes Search API**, and **Deezer Public API** (album covers + artist portrait photos)
- **Single Static Go Binary + SQLite**: Lightweight like Navidrome, runs identically in **Docker** or directly on a fresh **Ubuntu Server**.
- **Native Android Companion APK**: Written in Kotlin + Jetpack Compose + AndroidX Media3 (`ExoPlayer` + `MediaSessionService`) with background playback, lock-screen controls, Bluetooth support, and no Google Play Store required.

---

## Quick Start: Docker

1. Edit `docker-compose.yml` to point `./music:/music:ro` to your music library directory.
2. Start the server:

```bash
docker compose up -d --build
```

3. Open `http://<your-server-ip>:4533` in your browser and create your admin account.

---

## Quick Start: Fresh Ubuntu Server (Bare Metal)

On a fresh Ubuntu Server (22.04 / 24.04 / 26.04):

```bash
chmod +x scripts/install-ubuntu.sh
sudo ./scripts/install-ubuntu.sh /path/to/your/music
```

This installs `ffmpeg`, compiles the single static `sonora` binary (with the React UI embedded), sets up `/etc/sonora/sonora.env`, and enables the `sonora.service` systemd daemon.

---

## Building the Android Companion APK (No Android Studio Needed)

Build a ready-to-sideload APK reproducibly inside Docker:

```bash
chmod +x scripts/build-apk.sh
./scripts/build-apk.sh
```

The signed APK is saved to `dist/sonora-android.apk`. Copy it to your Android phone (via USB, Nextcloud, local HTTP, or `adb install dist/sonora-android.apk`), open it to install, and sign in with your Sonora server URL (e.g. `http://192.168.1.50:4533` or your Tailscale/reverse-proxy HTTPS URL).
