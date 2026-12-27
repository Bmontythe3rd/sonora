import React, { useCallback, useEffect, useState } from 'react';
import {
  AlertCircle,
  CheckCircle2,
  Edit3,
  FolderOpen,
  HardDrive,
  Network,
  Plus,
  RefreshCw,
  Server,
  Trash2,
  X,
} from 'lucide-react';
import { api } from '../api';
import type { MusicSource } from '../types';

function formatSyncTime(unixSec: number): string {
  if (!unixSec) return 'Not synced yet';
  const diff = Math.max(0, Math.floor(Date.now() / 1000) - unixSec);
  if (diff < 60) return 'Synced just now';
  if (diff < 3600) return `Synced ${Math.floor(diff / 60)}m ago`;
  if (diff < 86400) return `Synced ${Math.floor(diff / 3600)}h ago`;
  return `Synced ${new Date(unixSec * 1000).toLocaleDateString()}`;
}

export const MusicSourcesPanel: React.FC = () => {
  const [sources, setSources] = useState<MusicSource[]>([]);
  const [defaultDir, setDefaultDir] = useState('');
  const [loading, setLoading] = useState(true);
  const [notice, setNotice] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  // Modal state
  const [modalMode, setModalMode] = useState<'create' | 'edit' | null>(null);
  const [editing, setEditing] = useState<MusicSource | null>(null);
  const [name, setName] = useState('');
  const [srcType, setSrcType] = useState<'smb' | 'local'>('smb');
  const [syncMode, setSyncMode] = useState<'stream' | 'mirror'>('stream');
  const [localPath, setLocalPath] = useState('');
  const [host, setHost] = useState('');
  const [port, setPort] = useState(445);
  const [share, setShare] = useState('');
  const [subpath, setSubpath] = useState('');
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [domain, setDomain] = useState('');
  const [enabled, setEnabled] = useState(true);
  const [testing, setTesting] = useState(false);
  const [testResult, setTestResult] = useState<{ ok: boolean; text: string } | null>(null);
  const [saving, setSaving] = useState(false);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const r = await api.adminSources();
      setSources(r.sources || []);
      setDefaultDir(r.defaultDir || '');
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Failed to load music sources');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  const openCreate = () => {
    setModalMode('create');
    setEditing(null);
    setName('');
    setSrcType('smb');
    setSyncMode('stream');
    setLocalPath('');
    setHost('');
    setPort(445);
    setShare('');
    setSubpath('');
    setUsername('');
    setPassword('');
    setDomain('');
    setEnabled(true);
    setTestResult(null);
    setError(null);
  };

  const openEdit = (s: MusicSource) => {
    setModalMode('edit');
    setEditing(s);
    setName(s.name);
    setSrcType(s.type);
    setSyncMode(s.syncMode);
    setLocalPath(s.localPath);
    setHost(s.host);
    setPort(s.port || 445);
    setShare(s.share);
    setSubpath(s.subpath);
    setUsername(s.username);
    setPassword('');
    setDomain(s.domain);
    setEnabled(s.enabled);
    setTestResult(null);
    setError(null);
  };

  const handleTestConnection = async () => {
    setTesting(true);
    setTestResult(null);
    try {
      const res = await api.adminTestSource({
        type: srcType,
        localPath,
        host,
        port,
        share,
        subpath,
        username,
        password,
        domain,
      });
      setTestResult({ ok: true, text: res.message });
    } catch (e) {
      setTestResult({ ok: false, text: e instanceof Error ? e.message : 'Connection failed' });
    } finally {
      setTesting(false);
    }
  };

  const submitForm = async (e: React.FormEvent) => {
    e.preventDefault();
    setSaving(true);
    setError(null);
    setNotice(null);
    try {
      const payload = {
        name,
        type: srcType,
        syncMode,
        localPath,
        host,
        port: Number(port) || 445,
        share,
        subpath,
        username,
        password,
        domain,
        enabled,
        scanNow: true,
      };
      if (modalMode === 'create') {
        await api.adminCreateSource(payload);
        setNotice(`Added "${name}" and started syncing music library.`);
      } else if (modalMode === 'edit' && editing) {
        await api.adminUpdateSource(editing.id, payload);
        setNotice(`Updated "${name}".`);
      }
      setModalMode(null);
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to save music source');
    } finally {
      setSaving(false);
    }
  };

  const handleScan = async (s: MusicSource) => {
    setNotice(null);
    setError(null);
    try {
      await api.adminScanSource(s.id, false);
      setNotice(`Started syncing "${s.name}" in the background...`);
      setTimeout(load, 2500);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Failed to start scan');
    }
  };

  const handleDelete = async (s: MusicSource) => {
    if (!confirm(`Remove source "${s.name}" and remove its ${s.trackCount} indexed tracks from Sonora?`)) return;
    setError(null);
    try {
      await api.adminDeleteSource(s.id);
      setNotice(`Removed music source "${s.name}".`);
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Failed to delete source');
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h2 className="text-xl font-bold">NAS Shares & Music Folders</h2>
          <p className="text-xs text-[#B3B3B3] mt-0.5">
            Connect SMB/CIFS NAS shares (Synology, TrueNAS, Unraid, Windows, Samba) directly — no root mount or fstab required — or add OS-mounted NFS/local directories.
          </p>
        </div>
        <button
          onClick={openCreate}
          className="px-5 py-2.5 rounded-full bg-[#1DB954] hover:bg-[#1ED760] text-black font-bold text-sm flex items-center gap-2 shadow-lg hover:scale-[1.02] transition-transform"
        >
          <Plus className="w-4 h-4 stroke-[2.8]" />
          Add NAS Share / Folder
        </button>
      </div>

      {notice && (
        <div className="px-4 py-3 rounded-lg bg-[#1DB954]/15 border border-[#1DB954]/40 text-sm text-[#1ED760]">
          {notice}
        </div>
      )}
      {error && (
        <div className="px-4 py-3 rounded-lg bg-red-500/15 border border-red-500/40 text-sm text-red-300">
          {error}
        </div>
      )}

      {/* Default Configured Server Directory */}
      <div className="bg-[#181818] border border-white/[0.06] rounded-xl p-5 flex flex-wrap items-center justify-between gap-4">
        <div className="flex items-center gap-3.5">
          <div className="w-11 h-11 rounded-lg bg-white/10 flex items-center justify-center text-[#B3B3B3]">
            <HardDrive className="w-5 h-5" />
          </div>
          <div>
            <div className="flex items-center gap-2">
              <span className="font-bold text-white">Default Local Music Directory</span>
              <span className="text-[10px] font-bold uppercase px-2 py-0.5 rounded-full bg-white/10 text-[#B3B3B3]">
                Built-in
              </span>
            </div>
            <div className="text-xs font-mono text-[#B3B3B3] mt-0.5">{defaultDir || '/music'}</div>
          </div>
        </div>
        <div className="text-xs text-[#B3B3B3]">Configured via SONORA_MUSIC_DIR / Docker volume</div>
      </div>

      {/* Configured NAS Shares & Additional Sources */}
      {loading ? (
        <div className="text-sm text-[#B3B3B3] py-8 text-center">Loading music sources...</div>
      ) : sources.length === 0 ? (
        <div className="bg-[#181818] border border-dashed border-white/15 rounded-xl p-8 text-center space-y-2">
          <Network className="w-8 h-8 text-[#1DB954] mx-auto opacity-80" />
          <div className="font-bold text-white">No NAS shares added yet</div>
          <p className="text-xs text-[#B3B3B3] max-w-md mx-auto">
            Click &ldquo;Add NAS Share / Folder&rdquo; above to stream directly from your home NAS over SMB2/3 or pull &amp; mirror your collection automatically.
          </p>
        </div>
      ) : (
        <div className="space-y-3">
          {sources.map((s) => (
            <div
              key={s.id}
              className="bg-[#181818] border border-white/[0.06] rounded-xl p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-4"
            >
              <div className="flex items-start gap-3.5 min-w-0">
                <div
                  className={`w-11 h-11 rounded-lg flex items-center justify-center shrink-0 ${
                    s.type === 'smb'
                      ? 'bg-[#1DB954]/15 text-[#1DB954]'
                      : 'bg-sky-500/15 text-sky-400'
                  }`}
                >
                  {s.type === 'smb' ? <Server className="w-5 h-5" /> : <FolderOpen className="w-5 h-5" />}
                </div>
                <div className="min-w-0">
                  <div className="flex flex-wrap items-center gap-2">
                    <span className="font-bold text-white">{s.name}</span>
                    <span
                      className={`text-[10px] font-bold uppercase px-2 py-0.5 rounded-full ${
                        s.type === 'smb'
                          ? 'bg-[#1DB954]/20 text-[#1ED760]'
                          : 'bg-sky-500/20 text-sky-300'
                      }`}
                    >
                      {s.type === 'smb' ? 'SMB/CIFS NAS' : 'Local / NFS Mount'}
                    </span>
                    {s.type === 'smb' && (
                      <span className="text-[10px] font-semibold px-2 py-0.5 rounded-full bg-white/10 text-[#D4D4D4]">
                        {s.syncMode === 'mirror' ? 'Pull & Mirror Copy' : 'Direct Stream from NAS'}
                      </span>
                    )}
                    {!s.enabled && (
                      <span className="text-[10px] font-semibold px-2 py-0.5 rounded-full bg-amber-500/20 text-amber-300">
                        Paused
                      </span>
                    )}
                  </div>

                  <div className="text-xs font-mono text-[#B3B3B3] mt-1 truncate">
                    {s.type === 'smb'
                      ? `\\\\${s.host}\\${s.share}${s.subpath ? '\\' + s.subpath.replace(/\//g, '\\') : ''}`
                      : s.localPath}
                  </div>

                  <div className="text-xs text-[#888] mt-1 flex flex-wrap items-center gap-2">
                    <span>{s.trackCount} tracks indexed</span>
                    <span>•</span>
                    <span>{formatSyncTime(s.lastSyncAt)}</span>
                    {s.type === 'smb' && s.username && (
                      <>
                        <span>•</span>
                        <span>User: {s.username}</span>
                      </>
                    )}
                  </div>

                  {s.lastError && (
                    <div className="mt-2 text-xs text-red-300 flex items-center gap-1.5">
                      <AlertCircle className="w-3.5 h-3.5 shrink-0" />
                      <span>{s.lastError}</span>
                    </div>
                  )}
                </div>
              </div>

              <div className="flex items-center gap-2 shrink-0">
                <button
                  onClick={() => handleScan(s)}
                  className="px-3.5 py-1.5 rounded-full bg-white/10 hover:bg-white/20 text-xs font-semibold text-white flex items-center gap-1.5"
                >
                  <RefreshCw className="w-3.5 h-3.5" />
                  Sync Now
                </button>
                <button
                  onClick={() => openEdit(s)}
                  className="p-2 rounded-md text-[#B3B3B3] hover:text-white hover:bg-white/10"
                  title="Edit source"
                >
                  <Edit3 className="w-4 h-4" />
                </button>
                <button
                  onClick={() => handleDelete(s)}
                  className="p-2 rounded-md text-[#B3B3B3] hover:text-red-400 hover:bg-white/10"
                  title="Remove source"
                >
                  <Trash2 className="w-4 h-4" />
                </button>
              </div>
            </div>
          ))}
        </div>
      )}

      {/* Add / Edit Music Source Modal */}
      {modalMode && (
        <div className="fixed inset-0 z-50 bg-black/75 backdrop-blur-sm flex items-center justify-center p-4 overflow-y-auto">
          <div className="w-full max-w-xl bg-[#181818] border border-white/15 rounded-2xl p-6 shadow-2xl my-6">
            <div className="flex items-center justify-between mb-5">
              <h2 className="text-xl font-black">
                {modalMode === 'create' ? 'Add Music Source (NAS / Folder)' : `Edit ${editing?.name}`}
              </h2>
              <button
                onClick={() => setModalMode(null)}
                className="p-1.5 rounded-full text-[#B3B3B3] hover:text-white hover:bg-white/10"
              >
                <X className="w-5 h-5" />
              </button>
            </div>

            <form onSubmit={submitForm} className="space-y-4">
              {/* Source Type Toggle */}
              {modalMode === 'create' && (
                <div className="grid grid-cols-2 gap-2 p-1 bg-[#121212] rounded-xl border border-white/10">
                  <button
                    type="button"
                    onClick={() => {
                      setSrcType('smb');
                      setTestResult(null);
                    }}
                    className={`py-2 px-3 rounded-lg text-xs font-bold flex items-center justify-center gap-2 transition-colors ${
                      srcType === 'smb' ? 'bg-[#1DB954] text-black' : 'text-[#B3B3B3] hover:text-white'
                    }`}
                  >
                    <Server className="w-4 h-4" />
                    SMB / CIFS NAS Share
                  </button>
                  <button
                    type="button"
                    onClick={() => {
                      setSrcType('local');
                      setTestResult(null);
                    }}
                    className={`py-2 px-3 rounded-lg text-xs font-bold flex items-center justify-center gap-2 transition-colors ${
                      srcType === 'local' ? 'bg-[#1DB954] text-black' : 'text-[#B3B3B3] hover:text-white'
                    }`}
                  >
                    <FolderOpen className="w-4 h-4" />
                    Local / NFS Mount
                  </button>
                </div>
              )}

              <div>
                <label className="block text-xs font-semibold text-[#B3B3B3] mb-1">Display Name</label>
                <input
                  type="text"
                  required
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  placeholder={srcType === 'smb' ? 'e.g. Synology NAS — FLAC Library' : 'e.g. NFS Music Mount'}
                  className="w-full bg-[#121212] border border-white/15 rounded-lg px-3.5 py-2.5 text-sm text-white focus:outline-none focus:border-[#1DB954]"
                />
              </div>

              {srcType === 'smb' ? (
                <>
                  <div className="grid grid-cols-3 gap-3">
                    <div className="col-span-2">
                      <label className="block text-xs font-semibold text-[#B3B3B3] mb-1">NAS Host / IP</label>
                      <input
                        type="text"
                        required
                        value={host}
                        onChange={(e) => setHost(e.target.value)}
                        placeholder="192.168.1.50 or nas.local"
                        className="w-full bg-[#121212] border border-white/15 rounded-lg px-3.5 py-2.5 text-sm text-white focus:outline-none focus:border-[#1DB954]"
                      />
                    </div>
                    <div>
                      <label className="block text-xs font-semibold text-[#B3B3B3] mb-1">Port</label>
                      <input
                        type="number"
                        value={port}
                        onChange={(e) => setPort(parseInt(e.target.value, 10) || 445)}
                        className="w-full bg-[#121212] border border-white/15 rounded-lg px-3.5 py-2.5 text-sm text-white focus:outline-none focus:border-[#1DB954]"
                      />
                    </div>
                  </div>

                  <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
                    <div>
                      <label className="block text-xs font-semibold text-[#B3B3B3] mb-1">Share Name</label>
                      <input
                        type="text"
                        required
                        value={share}
                        onChange={(e) => setShare(e.target.value)}
                        placeholder="music"
                        className="w-full bg-[#121212] border border-white/15 rounded-lg px-3.5 py-2.5 text-sm text-white focus:outline-none focus:border-[#1DB954]"
                      />
                    </div>
                    <div>
                      <label className="block text-xs font-semibold text-[#B3B3B3] mb-1">
                        Subfolder (optional)
                      </label>
                      <input
                        type="text"
                        value={subpath}
                        onChange={(e) => setSubpath(e.target.value)}
                        placeholder="e.g. Lossless/Albums"
                        className="w-full bg-[#121212] border border-white/15 rounded-lg px-3.5 py-2.5 text-sm text-white focus:outline-none focus:border-[#1DB954]"
                      />
                    </div>
                  </div>

                  <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
                    <div>
                      <label className="block text-xs font-semibold text-[#B3B3B3] mb-1">NAS Username</label>
                      <input
                        type="text"
                        value={username}
                        onChange={(e) => setUsername(e.target.value)}
                        placeholder="media (blank for guest)"
                        className="w-full bg-[#121212] border border-white/15 rounded-lg px-3.5 py-2.5 text-sm text-white focus:outline-none focus:border-[#1DB954]"
                      />
                    </div>
                    <div>
                      <label className="block text-xs font-semibold text-[#B3B3B3] mb-1">
                        NAS Password {editing?.hasPassword ? '(leave blank to keep)' : ''}
                      </label>
                      <input
                        type="password"
                        value={password}
                        onChange={(e) => setPassword(e.target.value)}
                        placeholder="Encrypted at rest (AES-256-GCM)"
                        className="w-full bg-[#121212] border border-white/15 rounded-lg px-3.5 py-2.5 text-sm text-white focus:outline-none focus:border-[#1DB954]"
                      />
                    </div>
                  </div>

                  {/* Sync Mode Selector */}
                  <div className="bg-[#121212] border border-white/10 rounded-xl p-3.5 space-y-2">
                    <div className="text-xs font-bold uppercase tracking-wider text-[#B3B3B3]">Sync Mode</div>
                    <label className="flex items-start gap-2.5 cursor-pointer">
                      <input
                        type="radio"
                        name="syncMode"
                        checked={syncMode === 'stream'}
                        onChange={() => setSyncMode('stream')}
                        className="accent-[#1DB954] mt-1"
                      />
                      <div>
                        <div className="text-sm font-semibold text-white">
                          Direct Stream from NAS <span className="text-[#1DB954] text-xs">(Recommended)</span>
                        </div>
                        <div className="text-xs text-[#B3B3B3]">
                          Indexes metadata &amp; cover art locally, streams audio live over SMB2/3 with zero full-library disk duplication.
                        </div>
                      </div>
                    </label>
                    <label className="flex items-start gap-2.5 cursor-pointer">
                      <input
                        type="radio"
                        name="syncMode"
                        checked={syncMode === 'mirror'}
                        onChange={() => setSyncMode('mirror')}
                        className="accent-[#1DB954] mt-1"
                      />
                      <div>
                        <div className="text-sm font-semibold text-white">Pull &amp; Mirror to Server</div>
                        <div className="text-xs text-[#B3B3B3]">
                          Copies audio files from the NAS into Sonora&apos;s data directory for ultra-fast local disk playback.
                        </div>
                      </div>
                    </label>
                  </div>
                </>
              ) : (
                <div>
                  <label className="block text-xs font-semibold text-[#B3B3B3] mb-1">
                    Server Path (Local folder or mounted NFS/CIFS path)
                  </label>
                  <input
                    type="text"
                    required
                    value={localPath}
                    onChange={(e) => setLocalPath(e.target.value)}
                    placeholder="/mnt/nas/music"
                    className="w-full bg-[#121212] border border-white/15 rounded-lg px-3.5 py-2.5 text-sm font-mono text-white focus:outline-none focus:border-[#1DB954]"
                  />
                </div>
              )}

              {testResult && (
                <div
                  className={`px-3.5 py-2.5 rounded-lg text-xs flex items-center gap-2 ${
                    testResult.ok
                      ? 'bg-[#1DB954]/15 border border-[#1DB954]/40 text-[#1ED760]'
                      : 'bg-red-500/15 border border-red-500/40 text-red-300'
                  }`}
                >
                  {testResult.ok ? (
                    <CheckCircle2 className="w-4 h-4 shrink-0" />
                  ) : (
                    <AlertCircle className="w-4 h-4 shrink-0" />
                  )}
                  <span>{testResult.text}</span>
                </div>
              )}

              <div className="flex flex-wrap items-center justify-between gap-2 pt-2">
                <button
                  type="button"
                  onClick={handleTestConnection}
                  disabled={testing}
                  className="px-4 py-2 rounded-full bg-white/10 hover:bg-white/20 text-xs font-semibold text-white disabled:opacity-50"
                >
                  {testing ? 'Testing...' : 'Test Connection'}
                </button>
                <div className="flex gap-2">
                  <button
                    type="button"
                    onClick={() => setModalMode(null)}
                    className="px-4 py-2 rounded-full bg-white/10 hover:bg-white/15 text-sm font-semibold text-[#B3B3B3]"
                  >
                    Cancel
                  </button>
                  <button
                    type="submit"
                    disabled={saving}
                    className="px-6 py-2 rounded-full bg-[#1DB954] hover:bg-[#1ED760] text-black font-bold text-sm disabled:opacity-50"
                  >
                    {saving ? 'Saving...' : modalMode === 'create' ? 'Save & Sync Now' : 'Save Changes'}
                  </button>
                </div>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
};
