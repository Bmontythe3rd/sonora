# Sonora — Step-by-Step Setup & Installation Guide

This guide walks you through everything needed to get **Sonora** running from scratch in your home environment: installing the server (via **Docker** or **bare-metal Ubuntu Server**), securing your account with **2FA (TOTP)**, connecting your **NAS music share**, setting up **remote HTTPS access**, and sideloading the **Android companion APK**.

---

## Prerequisites

- **Server**: Either a machine running **Docker + Docker Compose**, or a fresh **Ubuntu Server** (22.04 / 24.04 / 26.04) with `sudo` access.
- **Music Library**: A NAS share (Synology, TrueNAS, Unraid, QNAP, Windows, or Linux Samba/NFS) **or** a local folder of music files (MP3, FLAC, ALAC, M4A, OGG, Opus, WAV, WMA, APE, DSD, etc.).
- **Android Phone** *(for mobile app)*: Android 8.0 (API 26) or newer.

---

## Step 1: Install & Start the Sonora Server

Choose **either** Option A (Docker) **or** Option B (Ubuntu Server bare metal).

### Option A: Docker Compose (Recommended)

1. **Clone the repository** on your server:
   ```bash
   git clone https://github.com/Bmontythe3rd/sonora.git
   cd sonora
   ```

2. **Review `docker-compose.yml`**:
   - By default, Sonora listens on port `4533`, stores its database/artwork/secrets in the named Docker volume `sonora_data`, and runs hardened (`cap_drop: ALL`, `read_only: true`, `no-new-privileges`).
   - If you plan to connect your **NAS share directly in the Admin UI** (recommended in Step 3), you do **not** need to edit any volume mounts — just create an empty placeholder folder (`mkdir -p music`) or leave `./music:/music:ro` as-is.
   - If you also want to mount a local folder on the host, replace `./music:/music:ro` with `/path/to/your/music:/music:ro`.

3. **Build and start the container**:
   ```bash
   mkdir -p music
   docker compose up -d --build
   ```

4. **Verify it is running**:
   ```bash
   docker compose ps
   curl http://localhost:4533/api/health
   # Expected: {"service":"sonora","status":"ok","version":"1.0.0"}
   ```

---

### Option B: Fresh Ubuntu Server (Bare Metal + Systemd)

1. **Install Git and clone the repository**:
   ```bash
   sudo apt update && sudo apt install -y git
   git clone https://github.com/Bmontythe3rd/sonora.git
   cd sonora
   ```

2. **Run the automated installer** (pass a local music folder path, or leave `/srv/music` as default if you will connect a NAS share in Step 3):
   ```bash
   chmod +x scripts/install-ubuntu.sh
   sudo ./scripts/install-ubuntu.sh /srv/music
   ```
   The installer automatically:
   - Installs `ffmpeg`, `ffprobe`, and build prerequisites (if compiling from source)
   - Builds and installs the single static binary to `/usr/local/bin/sonora`
   - Creates the unprivileged `sonora` system user and `/var/lib/sonora` data directory
   - Writes `/etc/sonora/sonora.env`
   - Installs and starts the hardened `sonora.service` systemd daemon

3. **Allow port `4533` through UFW** (if Ubuntu's firewall is enabled):
   ```bash
   sudo ufw allow 4533/tcp
   ```

4. **Verify the service is active**:
   ```bash
   sudo systemctl status sonora
   journalctl -u sonora -n 20 --no-pager
   ```

---

## Step 2: Create Your Admin Account & Enable 2FA (TOTP)

> [!IMPORTANT]
> Complete this step on your local network immediately after starting Sonora for the first time — the first account created becomes the server's **Admin**.

1. Open your browser and navigate to:
   ```text
   http://<your-server-ip>:4533
   ```
2. On the **Set up your Sonora server** screen, enter:
   - **Username** (e.g. `admin` or your name)
   - **Display Name**
   - **Password** (minimum 8 characters; use a strong password from your password manager)
3. Click **Create Account & Start**.
4. **Enable Two-Factor Authentication (2FA)**:
   - Click **Account & Quality** in the left sidebar.
   - Under **Two-Factor Authentication (TOTP)**, click **Set Up Authenticator App (2FA)**.
   - Scan the locally generated QR code with **Google Authenticator**, **1Password**, **Bitwarden**, **Authy**, or **Aegis** (or copy the Base32 key).
   - Enter the 6-digit code shown in your app and click **Verify & Enable**.
   - **Save your 8 single-use Recovery Codes** in your password manager!

---

## Step 3: Connect Your NAS Share & Import Music

### Method A: Direct SMB / CIFS NAS Share in Admin UI (Easiest — No Root or `fstab` Needed)

1. **On your NAS** (Synology / TrueNAS / Unraid / QNAP / Windows / Samba):
   - Ensure **SMB2/SMB3** is enabled.
   - Create a dedicated **read-only** NAS account (e.g. `sonora-ro`) with Read access to your music share. *(Read-only guarantees Sonora can never accidentally modify or delete your audio files.)*
2. **In Sonora's Web UI**:
   - Click **Admin & Users** in the left sidebar → switch to the **Music Sources (NAS)** tab.
   - Click **Add NAS Share / Folder** → ensure **SMB / CIFS NAS Share** is selected.
   - Fill in:
     - **Display Name**: e.g. `Home NAS — Music`
     - **NAS Host / IP**: e.g. `192.168.1.50`
     - **Port**: `445`
     - **Share Name**: top-level share name (e.g. `music`)
     - **Subfolder** *(optional)*: e.g. `FLAC/Albums`
     - **NAS Username & Password**: your read-only NAS credentials *(encrypted at rest in SQLite with AES-256-GCM)*
   - Choose your **Sync Mode**:
     - **Direct Stream from NAS *(Recommended)***: Indexes tags, cover art, and `.lrc` lyrics locally, and streams audio live straight from your NAS (no full-library disk duplication on the server).
     - **Pull & Mirror to Server**: Copies audio files into Sonora's data directory for local SSD playback.
3. Click **Test Connection** — confirm you see the green success message showing the top-level entry count.
4. Click **Save & Sync Now**.

### Method B: OS-Mounted NFS Share (Optional Alternative)

If you prefer **NFS** on Ubuntu Server:
```bash
sudo apt install -y nfs-common
sudo mkdir -p /mnt/nas/music
echo "192.168.1.50:/volume1/music /mnt/nas/music nfs ro,noatime,x-systemd.automount,_netdev 0 0" | sudo tee -a /etc/fstab
sudo mount -a
```
Then in Sonora, go to **Admin & Users → Music Sources (NAS) → Add NAS Share / Folder → Local / NFS Mount**, enter `/mnt/nas/music`, click **Test Connection**, and click **Save & Sync Now**.

### Checking Library Scan & Automatic Artwork Discovery
- Go to **Account & Quality → Music Library** to watch live scan progress and totals (Tracks, Albums, Artists, total storage & listening hours).
- Right after scanning finishes, Sonora automatically runs keyless online enrichment (**MusicBrainz**, **Cover Art Archive**, **iTunes**, and **Deezer**) in the background to fill in any missing album covers, release years, genres, and artist portrait photos.
- You can re-trigger this anytime by clicking **Auto-Discover Missing Art & Metadata**.

---

## Step 4: Add Family / Extra Users & Access Controls (Optional)

1. Go to **Admin & Users → Users & Access Control**.
2. Click **+ Add User** and configure:
   - **Username**, **Display Name**, and **Initial Password** (8+ chars)
   - **Role**: `Admin` (full control), `Curator`, or `Listener`
   - **Access Control Permissions**:
     - `Account Active` — suspend/re-enable login immediately
     - `Allow Audio Streaming` — enable/disable audio playback
     - `Allow Playlist Creation & Editing` — lock down playlists for guest/kids accounts
     - `Allow Lossless / Original Quality` — uncheck to cap a user's streaming bandwidth at `192 kbps` MP3/Opus
3. Every user can enable their own **2FA (TOTP)** under **Account & Quality**. If anyone gets locked out, Admins can click the **Reset 2FA** (key icon) or **Force Sign Out** button on their row.

---

## Step 5: Remote Access Over HTTPS (For Listening Away From Home)

The Android app enforces **HTTPS** for any public internet domain (HTTP is allowed only on local LAN IPs, `.local`, and Tailscale `100.64.0.0/10` addresses). Pick one of these two clean options:

### Option A: Tailscale (Easiest & Most Private — Zero Open Ports)
1. Install [Tailscale](https://tailscale.com) on your Sonora server and on your Android phone.
2. Connect using your server's Tailscale IP (`http://100.x.y.z:4533`) or Tailscale MagicDNS (`https://sonora.<your-tailnet>.ts.net` via `tailscale serve`).
3. No router port forwarding, no public exposure!

### Option B: Caddy Reverse Proxy (Automatic Let's Encrypt HTTPS)
1. Point a domain (e.g. `music.yourdomain.com`) to your home IP and forward ports `80`/`443` to your server.
2. Add to your `Caddyfile`:
   ```caddyfile
   music.yourdomain.com {
       reverse_proxy 127.0.0.1:4533
   }
   ```
3. Enable proxy IP trust in Sonora so rate limiting tracks real client IPs:
   - **Docker**: Set `SONORA_TRUST_PROXY: "true"` in `docker-compose.yml` and run `docker compose up -d`.
   - **Ubuntu**: Add `SONORA_TRUST_PROXY=true` to `/etc/sonora/sonora.env` and run `sudo systemctl restart sonora`.

---

## Step 6: Install & Pair the Android Companion App (APK)

No Google Play Store account is needed.

### 1. Get `sonora-android.apk`
Choose whichever is easiest:
- **Download from GitHub Actions**: Open your repo → **Actions** → latest green **Build & Test Sonora** run → **Artifacts → `sonora-android-apk`** → unzip to get `sonora-android.apk`.
- **Or build locally via Docker** (no Android Studio required):
  ```bash
  ./scripts/build-apk.sh
  # Output: dist/sonora-android.apk
  ```

### 2. Sideload onto Your Android Phone
- **Easy method**: Copy `sonora-android.apk` to your phone (USB cable, Google Drive, Nextcloud, or local file share), tap it in your phone's Files app, and allow **Install unknown apps** when prompted.
- **Via ADB** (with USB Debugging enabled):
  ```bash
  adb install -r dist/sonora-android.apk
  ```

### 3. Sign In & Configure Mobile Quality
1. Open the **Sonora** app on your phone.
2. Enter your **Server URL**:
   - Home Wi-Fi: `http://192.168.1.50:4533`
   - Tailscale: `http://100.x.y.z:4533`
   - Public Domain: `https://music.yourdomain.com`
3. Enter your **Username** and **Password**, then complete the **6-digit 2FA verification** if enabled.
4. *(Optional)* Tap **Library → Tune icon (top right)** to choose your preferred mobile streaming quality:
   - `Original (Lossless / Direct)` — best for Wi-Fi
   - `192 kbps` or `128 kbps` — great for saving cellular data with on-the-fly FFmpeg transcoding

---

## Step 7: Backups, Updates & Troubleshooting

### What to Back Up
Back up your Sonora data directory (`/var/lib/sonora` on Ubuntu, or the `sonora_data` Docker volume):
- `sonora.db` — SQLite database (users, playlists, likes, play history, library index, NAS configs)
- `.jwt_secret` — JWT signing secret
- `.enc_key` — **Critical!** AES-256 master key used to decrypt saved TOTP 2FA secrets and NAS passwords. Always back this up alongside `sonora.db`.
- `artwork/` — cached album covers and artist portraits

### Updating Sonora to the Latest Version
- **Docker**:
  ```bash
  cd sonora
  git pull
  docker compose up -d --build
  ```
- **Ubuntu Server**:
  ```bash
  cd sonora
  git pull
  rm -f dist/sonora
  sudo ./scripts/install-ubuntu.sh /srv/music
  ```

### Common Troubleshooting

| Symptom | Fix |
| --- | --- |
| **NAS Test Connection fails** | Verify SMB2/SMB3 is enabled on the NAS, port `445` is reachable from the Sonora host (`nc -zv <nas-ip> 445`), and the share name has no leading slashes (use `music`, not `/music`). |
| **Android says "HTTPS is required for public servers"** | Public internet domains require `https://` (see Step 5). Plain `http://` is permitted only on private LAN IPs (`192.168.x.x`, `10.x.x.x`, `172.16-31.x.x`), Tailscale (`100.64-127.x.x`), and `.local`/`.lan` hostnames. |
| **Tracks show up without album art** | Make sure `SONORA_ENABLE_ENRICHMENT=true`, your server has outbound internet access, and click **Account & Quality → Auto-Discover Missing Art & Metadata**. |
| **Locked out of 2FA** | Use one of your 8 saved recovery codes on the 2FA login prompt, or have an Admin click **Reset 2FA** in **Admin & Users**. |
| **Browser/Android cannot reach port `4533`** | Check server firewall (`sudo ufw allow 4533/tcp`) and verify Sonora is listening (`curl http://localhost:4533/api/health`). |
