import React, { useEffect, useRef, useState } from 'react';
import {
  Check,
  Copy,
  HardDrive,
  KeyRound,
  RefreshCw,
  ShieldAlert,
  ShieldCheck,
  Smartphone,
  Sparkles,
  Volume2,
} from 'lucide-react';
import { api, formatBytes, formatTotalTime, setToken } from '../api';
import { usePlayer } from '../context/PlayerContext';
import type { LibraryStats, ScanStatus, StreamFormat, StreamQuality, User } from '../types';

async function copyToClipboard(text: string): Promise<boolean> {
  if (navigator.clipboard && window.isSecureContext) {
    try {
      await navigator.clipboard.writeText(text);
      return true;
    } catch {
      // Fall through to legacy textarea copy (e.g. clipboard permission denied)
    }
  }

  const textarea = document.createElement('textarea');
  textarea.value = text;
  textarea.setAttribute('readonly', '');
  textarea.style.position = 'fixed';
  textarea.style.top = '0';
  textarea.style.left = '-9999px';
  textarea.style.opacity = '0';
  document.body.appendChild(textarea);

  try {
    textarea.focus();
    textarea.select();
    textarea.setSelectionRange(0, text.length);
    return document.execCommand('copy');
  } catch {
    return false;
  } finally {
    document.body.removeChild(textarea);
  }
}

export const SettingsView: React.FC<{
  user: User;
  onUserUpdated: (u: User) => void;
  onScanFinished: () => void;
}> = ({ user, onUserUpdated, onScanFinished }) => {
  const { quality, setQuality, streamFormat, setStreamFormat } = usePlayer();
  const [stats, setStats] = useState<LibraryStats | null>(null);
  const [scan, setScan] = useState<ScanStatus | null>(null);
  const [musicDir, setMusicDir] = useState('');
  const [message, setMessage] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  // 2FA TOTP Setup State
  const [totpSetup, setTotpSetup] = useState<{ secret: string; otpauthUrl: string; qrDataUrl: string } | null>(null);
  const [totpCode, setTotpCode] = useState('');
  const [recoveryCodes, setRecoveryCodes] = useState<string[] | null>(null);
  const [copiedTarget, setCopiedTarget] = useState<'secret' | 'recovery' | null>(null);
  const copyTimerRef = useRef<number | null>(null);

  // Disable 2FA State
  const [showDisable2FA, setShowDisable2FA] = useState(false);
  const [disablePassword, setDisablePassword] = useState('');
  const [disableCode, setDisableCode] = useState('');

  // Change Password State
  const [curPw, setCurPw] = useState('');
  const [newPw, setNewPw] = useState('');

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
    setError(null);
    try {
      const r = await api.triggerScan(full);
      setScan(r.status);
      setMessage(full ? 'Full library rescan started...' : 'Incremental library scan started...');
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Scan failed');
    }
  };

  const handleEnrich = async () => {
    setMessage(null);
    setError(null);
    try {
      await api.triggerEnrich();
      setMessage('Online artwork & metadata auto-discovery started in the background.');
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Enrichment failed');
    }
  };

  const start2FASetup = async () => {
    setError(null);
    setMessage(null);
    try {
      const res = await api.setup2FA();
      setTotpSetup(res);
      setTotpCode('');
      setRecoveryCodes(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Failed to initialize 2FA');
    }
  };

  const confirm2FA = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    try {
      const res = await api.verify2FA(totpCode);
      setTotpSetup(null);
      setTotpCode('');
      setRecoveryCodes(res.recoveryCodes);
      onUserUpdated(res.user);
      setMessage('Two-Factor Authentication (TOTP) is now enabled! Save your recovery codes below.');
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Invalid verification code');
    }
  };

  const submitDisable2FA = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    try {
      const res = await api.disable2FA(disablePassword, disableCode);
      setShowDisable2FA(false);
      setDisablePassword('');
      setDisableCode('');
      setRecoveryCodes(null);
      onUserUpdated(res.user);
      setMessage('Two-Factor Authentication has been disabled.');
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to disable 2FA');
    }
  };

  const submitPasswordChange = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    setMessage(null);
    try {
      const res = await api.changePassword(curPw, newPw);
      setToken(res.token);
      setCurPw('');
      setNewPw('');
      setMessage('Password updated. Other active sessions have been signed out.');
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to change password');
    }
  };

  useEffect(() => {
    return () => {
      if (copyTimerRef.current !== null) {
        window.clearTimeout(copyTimerRef.current);
      }
    };
  }, []);

  const copyText = async (text: string, target: 'secret' | 'recovery') => {
    setError(null);
    const ok = await copyToClipboard(text);
    if (!ok) {
      setError('Could not copy automatically — please select and copy the text manually.');
      return;
    }
    setCopiedTarget(target);
    if (copyTimerRef.current !== null) {
      window.clearTimeout(copyTimerRef.current);
    }
    copyTimerRef.current = window.setTimeout(() => {
      setCopiedTarget(null);
      copyTimerRef.current = null;
    }, 2000);
  };

  const serverOrigin = window.location.origin;

  return (
    <div className="px-6 py-8 max-w-4xl space-y-7 pb-16">
      <div>
        <h1 className="text-3xl font-black tracking-tight">Account, Security & Playback</h1>
        <p className="text-sm text-[#B3B3B3] mt-1">
          Configure 2FA (TOTP), streaming quality, library scanning, and Android companion pairing.
        </p>
      </div>

      {message && (
        <div className="px-4 py-3 rounded-lg bg-[#1DB954]/15 border border-[#1DB954]/40 text-sm text-[#1ED760]">
          {message}
        </div>
      )}
      {error && (
        <div className="px-4 py-3 rounded-lg bg-red-500/15 border border-red-500/40 text-sm text-red-300">
          {error}
        </div>
      )}

      {/* Account Security & 2FA (TOTP) */}
      <section className="bg-[#181818] rounded-xl p-6 space-y-5 border border-white/[0.06]">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex items-center gap-2.5 text-lg font-bold">
            {user.totpEnabled ? (
              <ShieldCheck className="w-5 h-5 text-[#1DB954]" />
            ) : (
              <ShieldAlert className="w-5 h-5 text-amber-400" />
            )}
            Two-Factor Authentication (TOTP)
          </div>
          <span
            className={`text-xs font-bold px-3 py-1 rounded-full ${
              user.totpEnabled
                ? 'bg-[#1DB954]/20 text-[#1ED760] border border-[#1DB954]/40'
                : 'bg-amber-500/15 text-amber-300 border border-amber-500/30'
            }`}
          >
            {user.totpEnabled ? 'Protected with Authenticator App' : 'Not Enabled'}
          </span>
        </div>

        <p className="text-xs text-[#B3B3B3] leading-relaxed">
          Protect your Sonora account with any standard TOTP authenticator app (Google Authenticator, 1Password,
          Bitwarden, Authy, Aegis). QR codes are generated locally on your server and never leave your network.
        </p>

        {!user.totpEnabled && !totpSetup && (
          <button
            onClick={start2FASetup}
            className="px-5 py-2.5 rounded-full bg-[#1DB954] hover:bg-[#1ED760] text-black font-bold text-sm flex items-center gap-2"
          >
            <ShieldCheck className="w-4 h-4" />
            Set Up Authenticator App (2FA)
          </button>
        )}

        {/* Active 2FA Setup QR Wizard */}
        {totpSetup && (
          <div className="bg-[#121212] border border-white/10 rounded-xl p-5 flex flex-col sm:flex-row gap-6 items-center sm:items-start">
            <div className="bg-white p-3 rounded-xl shrink-0 shadow-lg">
              <img src={totpSetup.qrDataUrl} alt="TOTP QR Code" className="w-44 h-44" />
            </div>
            <div className="flex-1 space-y-4 w-full">
              <div>
                <div className="text-sm font-bold text-white">1. Scan QR Code</div>
                <p className="text-xs text-[#B3B3B3] mt-0.5">
                  Open your authenticator app and scan this QR code, or enter the setup key manually:
                </p>
                <div className="mt-2 flex items-center gap-2 bg-black/50 border border-white/10 rounded-lg px-3 py-2">
                  <code className="text-xs font-mono text-[#1ED760] tracking-wider flex-1 break-all">
                    {totpSetup.secret}
                  </code>
                  <button
                    type="button"
                    onClick={() => copyText(totpSetup.secret, 'secret')}
                    className="text-[#B3B3B3] hover:text-white p-1"
                    title="Copy secret key"
                  >
                    {copiedTarget === 'secret' ? (
                      <Check className="w-4 h-4 text-[#1DB954]" />
                    ) : (
                      <Copy className="w-4 h-4" />
                    )}
                  </button>
                </div>
              </div>

              <form onSubmit={confirm2FA} className="space-y-3">
                <div className="text-sm font-bold text-white">2. Enter 6-Digit Verification Code</div>
                <div className="flex flex-wrap items-center gap-2.5">
                  <input
                    type="text"
                    required
                    value={totpCode}
                    onChange={(e) => setTotpCode(e.target.value)}
                    placeholder="000000"
                    maxLength={8}
                    className="w-40 bg-[#181818] border border-white/15 rounded-lg px-3.5 py-2 text-center font-mono text-base tracking-[0.25em] text-white focus:outline-none focus:border-[#1DB954]"
                  />
                  <button
                    type="submit"
                    className="px-5 py-2 rounded-full bg-[#1DB954] hover:bg-[#1ED760] text-black font-bold text-sm"
                  >
                    Verify & Enable
                  </button>
                  <button
                    type="button"
                    onClick={() => setTotpSetup(null)}
                    className="px-4 py-2 rounded-full bg-white/10 hover:bg-white/15 text-xs text-[#B3B3B3]"
                  >
                    Cancel
                  </button>
                </div>
              </form>
            </div>
          </div>
        )}

        {/* Recovery Backup Codes (shown once after enabling) */}
        {recoveryCodes && (
          <div className="bg-amber-500/10 border border-amber-500/30 rounded-xl p-5 space-y-3">
            <div className="flex items-center justify-between gap-2">
              <div className="text-sm font-bold text-amber-300">Save Your Single-Use Recovery Codes</div>
              <button
                type="button"
                onClick={() => copyText(recoveryCodes.join('\n'), 'recovery')}
                className="text-xs px-3 py-1 rounded-full bg-white/10 hover:bg-white/20 text-white flex items-center gap-1.5 transition-colors"
              >
                {copiedTarget === 'recovery' ? (
                  <>
                    <Check className="w-3.5 h-3.5 text-[#1DB954]" />
                    Copied!
                  </>
                ) : (
                  <>
                    <Copy className="w-3.5 h-3.5" />
                    Copy All
                  </>
                )}
              </button>
            </div>
            <p className="text-xs text-[#B3B3B3]">
              Store these in a password manager. Each code can be used once if you ever lose access to your authenticator device.
            </p>
            <div className="grid grid-cols-2 sm:grid-cols-4 gap-2">
              {recoveryCodes.map((c) => (
                <code
                  key={c}
                  className="bg-black/60 border border-white/10 rounded-md py-1.5 text-center font-mono text-xs text-white select-all"
                >
                  {c}
                </code>
              ))}
            </div>
          </div>
        )}

        {/* Disable 2FA */}
        {user.totpEnabled && !showDisable2FA && (
          <button
            onClick={() => setShowDisable2FA(true)}
            className="px-4 py-2 rounded-full bg-white/10 hover:bg-red-500/20 hover:text-red-300 text-xs font-semibold text-[#B3B3B3] transition-colors"
          >
            Disable Two-Factor Authentication
          </button>
        )}

        {showDisable2FA && (
          <form onSubmit={submitDisable2FA} className="bg-[#121212] border border-white/10 rounded-xl p-4 space-y-3">
            <div className="text-sm font-bold text-white">Confirm disabling 2FA</div>
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
              <input
                type="password"
                required
                value={disablePassword}
                onChange={(e) => setDisablePassword(e.target.value)}
                placeholder="Current password"
                className="bg-[#181818] border border-white/15 rounded-lg px-3.5 py-2 text-sm text-white focus:outline-none focus:border-[#1DB954]"
              />
              <input
                type="text"
                required
                value={disableCode}
                onChange={(e) => setDisableCode(e.target.value)}
                placeholder="6-digit code or recovery code"
                className="bg-[#181818] border border-white/15 rounded-lg px-3.5 py-2 text-sm font-mono text-white focus:outline-none focus:border-[#1DB954]"
              />
            </div>
            <div className="flex gap-2">
              <button
                type="submit"
                className="px-4 py-2 rounded-full bg-red-500 hover:bg-red-600 text-white font-bold text-xs"
              >
                Disable 2FA
              </button>
              <button
                type="button"
                onClick={() => setShowDisable2FA(false)}
                className="px-4 py-2 rounded-full bg-white/10 text-xs text-[#B3B3B3]"
              >
                Cancel
              </button>
            </div>
          </form>
        )}

        {/* Change Password */}
        <div className="pt-4 border-t border-white/[0.07]">
          <div className="flex items-center gap-2 text-sm font-bold mb-3">
            <KeyRound className="w-4 h-4 text-[#B3B3B3]" />
            Change Password
          </div>
          <form onSubmit={submitPasswordChange} className="flex flex-wrap gap-3 items-center">
            <input
              type="password"
              required
              value={curPw}
              onChange={(e) => setCurPw(e.target.value)}
              placeholder="Current password"
              className="bg-[#121212] border border-white/15 rounded-lg px-3.5 py-2 text-sm text-white focus:outline-none focus:border-[#1DB954] w-52"
            />
            <input
              type="password"
              required
              minLength={8}
              value={newPw}
              onChange={(e) => setNewPw(e.target.value)}
              placeholder="New password (min 8 chars)"
              className="bg-[#121212] border border-white/15 rounded-lg px-3.5 py-2 text-sm text-white focus:outline-none focus:border-[#1DB954] w-56"
            />
            <button
              type="submit"
              className="px-4 py-2 rounded-full bg-white/10 hover:bg-white/20 text-white font-semibold text-xs"
            >
              Update Password
            </button>
          </form>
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
          {!user.canDownload && ' Note: Your account is capped at 192 kbps by an administrator.'}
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
          Watched music directory:{' '}
          <code className="text-white bg-black/50 px-2 py-0.5 rounded">{musicDir || '/music'}</code>
        </div>

        {scan?.scanning && (
          <div className="text-xs text-[#1ED760] flex items-center gap-2">
            <RefreshCw className="w-3.5 h-3.5 animate-spin" />
            Scanning ({scan.scannedFiles} files checked{scan.currentFile ? ` — ${scan.currentFile}` : ''})...
          </div>
        )}

        {user.isAdmin && (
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
        )}
      </section>

      {/* Android Companion Pairing */}
      <section className="bg-[#181818] rounded-xl p-6 space-y-3 border border-white/[0.06]">
        <div className="flex items-center gap-2.5 text-lg font-bold">
          <Smartphone className="w-5 h-5 text-[#1DB954]" />
          Android Companion App
        </div>
        <p className="text-xs text-[#B3B3B3]">
          Install the Sonora Android APK on your phone and sign in (2FA supported) using this server address:
        </p>
        <div className="bg-[#121212] border border-white/10 rounded-lg px-4 py-3 font-mono text-sm text-[#1ED760] select-all">
          {serverOrigin}
        </div>
      </section>
    </div>
  );
};
