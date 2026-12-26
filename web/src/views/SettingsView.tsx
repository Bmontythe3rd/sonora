import React, { useEffect, useState } from 'react';
import { HardDrive, RefreshCw, Smartphone, Sparkles, Volume2 } from 'lucide-react';
import { api, formatBytes, formatTotalTime } from '../api';
import { usePlayer } from '../context/PlayerContext';
import type { LibraryStats, ScanStatus, StreamFormat, StreamQuality } from '../types';

export const SettingsView: React.FC<{ onScanFinished: () => void }> = ({ onScanFinished }) => {
  const { quality, setQuality, streamFormat, setStreamFormat } = usePlayer();
  const [stats, setStats] = useState<LibraryStats | null>(null);
  const [scan, setScan] = useState<ScanStatus | null>(null);
  const [musicDir, setMusicDir] = useState('');
  const [message, setMessage] = useState<string | null>(null);

  const fetchStats = () => {
    api.stats().then((r) => {
      setStats(r.stats);
      setScan(r.scanStatus);
      setMusicDir(r.musicDir);
    });
  };

  useEffect(() => {
    fetchStats();
  }, []);

  useEffect(() => {
    if (!scan?.scanning) return;
    const id = setInterval(() => {
      api.scanStatus().then((st) => {
        setScan(st);
        if (!st.scanning) {
          fetchStats();
          onScanFinished();
        }
      });
    }, 1200);
    return () => clearInterval(id);
  }, [scan?.scanning, onScanFinished]);

  const handleScan = async (full: boolean) => {
    setMessage(null);
    const r = await api.triggerScan(full);
    setScan(r.status);
    setMessage(full ? 'Full library rescan started...' : 'Incremental library scan started...');
  };

  const handleEnrich = async () => {
    await api.triggerEnrich();
    setMessage('Online artwork & metadata auto-discovery started in the background.');
  };

  const serverOrigin = window.location.origin;

  return (
    <div className="px-6 py-8 max-w-4xl space-y-8 pb-16">
      <div>
        <h1 className="text-3xl font-black tracking-tight">Server & Playback Settings</h1>
        <p className="text-sm text-[#B3B3B3] mt-1">
          Configure transcoding quality, trigger library scans, and pair your Android companion app.
        </p>
      </div>

      {message && (
        <div className="px-4 py-3 rounded-lg bg-[#1DB954]/15 border border-[#1DB954]/40 text-sm text-[#1ED760]">
          {message}
        </div>
      )}

      {/* Library Stats + Scanner */}
      <section className="bg-[#181818] rounded-xl p-6 space-y-5 border border-white/[0.06]">
        <div className="flex items-center gap-2.5 text-lg font-bold">
          <HardDrive className="w-5 h-5 text-[#1DB954]" />
          Music Library
        </div>

        {stats && (
          <div className="grid grid-cols-2 sm:grid-cols-4 gap-3">
            <div className="bg-[#121212] rounded-lg p-3.5">
              <div className="text-2xl font-extrabold">{stats.tracks}</div>
              <div className="text-xs text-[#B3B3B3]">Tracks</div>
            </div>
            <div className="bg-[#121212] rounded-lg p-3.5">
              <div className="text-2xl font-extrabold">{stats.albums}</div>
              <div className="text-xs text-[#B3B3B3]">Albums</div>
            </div>
            <div className="bg-[#121212] rounded-lg p-3.5">
              <div className="text-2xl font-extrabold">{stats.artists}</div>
              <div className="text-xs text-[#B3B3B3]">Artists</div>
            </div>
            <div className="bg-[#121212] rounded-lg p-3.5">
              <div className="text-2xl font-extrabold">{formatBytes(stats.totalBytes)}</div>
              <div className="text-xs text-[#B3B3B3]">{formatTotalTime(stats.totalDuration)}</div>
            </div>
          </div>
        )}

        <div className="text-xs text-[#B3B3B3]">
          Watched music directory: <code className="text-white bg-black/50 px-2 py-0.5 rounded">{musicDir || '/music'}</code>
        </div>

        {scan?.scanning && (
          <div className="text-xs text-[#1ED760] flex items-center gap-2">
            <RefreshCw className="w-3.5 h-3.5 animate-spin" />
            Scanning ({scan.scannedFiles} files checked{scan.currentFile ? ` — ${scan.currentFile}` : ''})...
          </div>
        )}

        <div className="flex flex-wrap gap-3">
          <button
            onClick={() => handleScan(false)}
            disabled={scan?.scanning}
            className="px-4 py-2 rounded-full bg-[#1DB954] hover:bg-[#1ED760] text-black font-bold text-sm flex items-center gap-2 disabled:opacity-50"
          >
            <RefreshCw className={`w-4 h-4 ${scan?.scanning ? 'animate-spin' : ''}`} />
            Quick Scan
          </button>
          <button
            onClick={() => handleScan(true)}
            disabled={scan?.scanning}
            className="px-4 py-2 rounded-full bg-white/10 hover:bg-white/20 text-white font-semibold text-sm disabled:opacity-50"
          >
            Full Rescan
          </button>
          <button
            onClick={handleEnrich}
            className="px-4 py-2 rounded-full bg-white/10 hover:bg-white/20 text-white font-semibold text-sm flex items-center gap-2"
          >
            <Sparkles className="w-4 h-4 text-[#1DB954]" />
            Auto-Discover Missing Art & Metadata
          </button>
        </div>
      </section>

      {/* Audio Quality / FFmpeg Transcoding */}
      <section className="bg-[#181818] rounded-xl p-6 space-y-4 border border-white/[0.06]">
        <div className="flex items-center gap-2.5 text-lg font-bold">
          <Volume2 className="w-5 h-5 text-[#1DB954]" />
          Streaming & On-the-Fly Transcoding
        </div>
        <p className="text-xs text-[#B3B3B3]">
          Non-browser formats (ALAC, WMA, APE, DSD, AIFF, WavPack) are automatically transcoded via FFmpeg.
          Choose a bitrate limit below to save bandwidth on mobile or remote connections.
        </p>

        <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label className="block text-xs font-semibold uppercase tracking-wider text-[#B3B3B3] mb-2">
              Audio Quality
            </label>
            <select
              value={quality}
              onChange={(e) => setQuality(e.target.value as StreamQuality)}
              className="w-full bg-[#121212] border border-white/15 rounded-lg px-3.5 py-2.5 text-sm text-white focus:outline-none focus:border-[#1DB954]"
            >
              <option value="original">Original (Direct Play / Lossless)</option>
              <option value="320">Very High (320 kbps)</option>
              <option value="256">High (256 kbps)</option>
              <option value="192">Normal (192 kbps)</option>
              <option value="128">Data Saver (128 kbps)</option>
            </select>
          </div>

          <div>
            <label className="block text-xs font-semibold uppercase tracking-wider text-[#B3B3B3] mb-2">
              Transcode Format
            </label>
            <select
              value={streamFormat}
              onChange={(e) => setStreamFormat(e.target.value as StreamFormat)}
              className="w-full bg-[#121212] border border-white/15 rounded-lg px-3.5 py-2.5 text-sm text-white focus:outline-none focus:border-[#1DB954]"
            >
              <option value="mp3">MP3 (Universal compatibility)</option>
              <option value="opus">Opus (Best quality per kbps)</option>
            </select>
          </div>
        </div>
      </section>

      {/* Android Companion Pairing */}
      <section className="bg-[#181818] rounded-xl p-6 space-y-3 border border-white/[0.06]">
        <div className="flex items-center gap-2.5 text-lg font-bold">
          <Smartphone className="w-5 h-5 text-[#1DB954]" />
          Android Companion App
        </div>
        <p className="text-xs text-[#B3B3B3]">
          Install the Sonora Android APK on your phone and sign in with your account using this server address:
        </p>
        <div className="bg-[#121212] border border-white/10 rounded-lg px-4 py-3 font-mono text-sm text-[#1ED760] select-all">
          {serverOrigin}
        </div>
      </section>
    </div>
  );
};
