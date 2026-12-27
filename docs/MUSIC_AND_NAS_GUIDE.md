# Adding Music & Connecting NAS Shares to Sonora

Sonora is designed so you **never have to duplicate your multi-terabyte music library onto the application server** unless you want to. You can pull and stream music directly from a **NAS share** (Synology, TrueNAS, Unraid, QNAP, Windows Share, or Linux Samba/NFS) or from local directories.

---

## Option 1: Direct SMB / CIFS NAS Share in the Admin UI (Recommended)

Sonora includes a **built-in pure-Go SMB2/3 client**. You do **not** need root privileges, `cifs-utils`, `/etc/fstab`, or Docker `CAP_SYS_ADMIN` — it works out of the box in standard Docker containers and on bare Ubuntu Server.

### Step-by-Step Setup
1. Sign in to Sonora as an **Admin** and open **Admin & Users → Music Sources (NAS)** in the left sidebar.
2. Click **Add NAS Share / Folder** and select **SMB / CIFS NAS Share**.
3. Enter your NAS details:
   - **Display Name**: e.g. `Synology NAS — Music`
   - **NAS Host / IP**: e.g. `192.168.1.50` or `nas.local`
   - **Port**: `445` (default SMB2/3 port)
   - **Share Name**: e.g. `music` (top-level share name, without leading slashes)
   - **Subfolder** *(optional)*: e.g. `Lossless/Albums`
   - **NAS Username & Password**: Create a **read-only** user on your NAS (recommended). Sonora encrypts the password at rest in SQLite using **AES-256-GCM**.
4. Choose your **Sync Mode**:
   - **Direct Stream from NAS *(Recommended)***:
     - Sonora walks your NAS over SMB2/3, probes tags and artwork into its local SQLite database & artwork cache, and leaves all audio files on the NAS (zero full-library storage used on the Sonora server).
     - When you press Play, native formats (`FLAC`, `MP3`, `M4A/AAC`, `OGG`, `Opus`, `WAV`) stream **directly from the NAS over SMB2/3 with full HTTP byte-range seeking**.
     - Transcoded tracks (e.g. `ALAC`, `WMA`, `DSD`, or mobile `192k` streams) are temporarily staged in `<data-dir>/nas-cache/` (automatically pruned to stay under 1 GB).
   - **Pull & Mirror to Server**:
     - Sonora incrementally copies new and modified tracks from your NAS into `<data-dir>/nas-mirrors/<source-id>/` and removes deleted tracks during sync. Great if your NAS sleeps often or sits on a slower link and your Sonora server has plenty of SSD space.
5. Click **Test Connection** to verify login and share visibility, then click **Save & Sync Now**.

### NAS-Specific Tips
- **Synology DSM**: Control Panel → File Services → SMB → Enable SMB Service (Min SMB2, Max SMB3). Create a dedicated `sonora` user with **Read-Only** permission on your `music` shared folder. Sonora automatically ignores Synology's `@eaDir` and `#recycle` folders.
- **TrueNAS SCALE / CORE**: Enable SMB service, add a Share pointing to your music dataset, and grant read-only ACL access to your media user.
- **Unraid**: Set your `music` share Export to `Yes` (Private or Secure) and grant read-only access to a dedicated user.

---

## Option 2: OS-Mounted NFS or SMB Share (Docker or Ubuntu Server)

If you prefer **NFS** (lowest overhead on Linux) or already mount your NAS on the host OS:

### On Ubuntu Server (Bare Metal)
1. Install NFS client (`sudo apt install nfs-common`) or CIFS utils (`sudo apt install cifs-utils`).
2. Create a mount point: `sudo mkdir -p /mnt/nas/music`
3. Add a resilient systemd automount entry to `/etc/fstab`:
   ```fstab
   # NFS example (Synology / TrueNAS / Unraid):
   192.168.1.50:/volume1/music  /mnt/nas/music  nfs  ro,noatime,x-systemd.automount,_netdev  0  0

   # Or SMB/CIFS example:
   //192.168.1.50/music  /mnt/nas/music  cifs  ro,credentials=/etc/sonora/nas.cred,vers=3.0,x-systemd.automount,_netdev  0  0
   ```
4. Mount it (`sudo mount -a`), then either:
   - Point `SONORA_MUSIC_DIR=/mnt/nas/music` in `/etc/sonora/sonora.env` and restart (`sudo systemctl restart sonora`), **OR**
   - Add `/mnt/nas/music` dynamically in **Admin & Users → Music Sources (NAS) → Local / NFS Mount**.

### In Docker Compose (Built-in NFS Volume Driver)
You can mount an NFS NAS share directly into the Sonora container in `docker-compose.yml` without touching host `/etc/fstab`:

```yaml
services:
  sonora:
    build: .
    ports:
      - "4533:4533"
    volumes:
      - nas_music:/music:ro
      - sonora_data:/data

volumes:
  sonora_data:
  nas_music:
    driver: local
    driver_opts:
      type: nfs
      o: addr=192.168.1.50,ro,nfsvers=4,soft,timeo=180
      device: ":/volume1/music"
```

---

## Option 3: Local Server Folders

- Drop music into the folder configured by `SONORA_MUSIC_DIR` (or `-music-dir`).
- Sonora watches local directories live using `fsnotify` (automatically indexing new albums seconds after you copy them in) and runs a periodic background scan every `SONORA_SCAN_INTERVAL_MIN` minutes (default `30`).
- You can also add additional local directories anytime under **Admin & Users → Music Sources (NAS) → Local / NFS Mount**.

---

## How Scanning, Metadata & Album Art Auto-Discovery Work

When Sonora scans any source (NAS or local), each audio file goes through a 4-stage pipeline:

1. **Incremental Diffing**:
   - Sonora compares every file's modification time (`mtime`) against SQLite. Unchanged files are skipped in milliseconds. Deleted files are pruned automatically along with orphaned empty albums/artists.
2. **Universal Tag & Stream Probing (`ffprobe`)**:
   - Reads embedded tags (`ID3v1/v2`, `Vorbis Comments`, `FLAC`, `MP4/iTunes`, `ASF/WMA`, `APE`) and technical audio properties (codec, bitrate, sample rate, bit depth, channels, duration).
   - Loads embedded lyrics or sidecar `.lrc` files (`01 - Track.lrc` right next to `01 - Track.flac` — works on both local folders and SMB NAS shares!).
   - **Untagged file fallback**: If tags are missing, Sonora parses folder & filename conventions automatically:
     ```
     Artist Name/Album Title (2024)/01 - Track Title.flac
     Artist Name/Album Title/CD1/02_Track_Title.mp3
     Artist - Track Title.wav
     ```
3. **Local Artwork & Spotify Dynamic Colors**:
   - Checks embedded cover art first (`ffmpeg`), then folder images (`cover.jpg`, `folder.png`, `front.jpg`, `album.jpg`, etc.) — locally or over SMB.
   - Deduplicates images by SHA-256 hash into `<data-dir>/artwork/` and extracts a vibrant **dominant color** for Spotify-style album & Now Playing gradients.
4. **Keyless Online Auto-Enrichment** *(enabled by default; toggle with `SONORA_ENABLE_ENRICHMENT=true`)*:
   - Any album or artist still missing artwork, release year, genre, or portraits is enriched automatically in the background with **zero API keys required**:
     1. **MusicBrainz** + **Cover Art Archive** (album covers, release years, MBIDs)
     2. **iTunes Search API** fallback (high-res `1000×1000` album covers, year, genre)
     3. **Deezer Public API** fallback (album covers + **artist portrait photos**)

---

## Supported Audio Formats & Transcoding

| Category | Formats | Playback Behavior |
| --- | --- | --- |
| **Native Direct Play** | `MP3`, `FLAC`, `M4A (AAC)`, `AAC`, `OGG`, `Opus`, `WAV`, `WEBA` | Direct byte-range streaming (`Original` quality) or on-the-fly FFmpeg transcode when a mobile bitrate cap (`320k`/`256k`/`192k`/`128k`) is selected. |
| **Auto-Transcoded Lossless & Legacy** | `ALAC (M4A)`, `AIFF/AIF`, `WMA`, `APE (Monkey's Audio)`, `WavPack (WV)`, `DSD (DSF/DFF)`, `Musepack (MPC)`, `MKA`, `AC3`, `DTS`, `TTA`, `TAK`, `CAF`, `AMR`, `Speex` | Automatically decoded & streamed on the fly via FFmpeg (`MP3` or `Opus`) so every format plays smoothly in both Web browsers and the Android app. |
