import type {
  Album,
  Artist,
  GenreSummary,
  HomeData,
  LibraryStats,
  MusicSource,
  Playlist,
  ScanStatus,
  SearchResults,
  StreamFormat,
  StreamQuality,
  Track,
  User,
} from './types';

const TOKEN_KEY = 'sonora_token';

let cachedStreamToken: { token: string; expiresAtMs: number } | null = null;

export function getToken(): string | null {
  return localStorage.getItem(TOKEN_KEY);
}

export function setToken(token: string | null) {
  cachedStreamToken = null;
  if (token) {
    localStorage.setItem(TOKEN_KEY, token);
  } else {
    localStorage.removeItem(TOKEN_KEY);
  }
}

export async function ensureStreamToken(): Promise<string> {
  if (cachedStreamToken && Date.now() < cachedStreamToken.expiresAtMs - 120_000) {
    return cachedStreamToken.token;
  }
  const resp = await request<{ streamToken: string; expiresIn: number }>('/api/auth/stream-token', {
    method: 'POST',
  });
  cachedStreamToken = {
    token: resp.streamToken,
    expiresAtMs: Date.now() + (resp.expiresIn || 900) * 1000,
  };
  return resp.streamToken;
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const token = getToken();
  const headers: Record<string, string> = {
    ...(init.headers as Record<string, string> | undefined),
  };
  if (init.body && !headers['Content-Type']) {
    headers['Content-Type'] = 'application/json';
  }
  if (token) {
    headers['Authorization'] = `Bearer ${token}`;
  }
  const resp = await fetch(path, { ...init, headers });
  if (resp.status === 401) {
    setToken(null);
    window.dispatchEvent(new Event('sonora:unauthorized'));
  }
  if (!resp.ok) {
    const data = await resp.json().catch(() => ({ error: resp.statusText }));
    throw new Error(data.error || `HTTP ${resp.status}`);
  }
  return resp.json();
}

export function artworkUrl(artworkId?: string): string | null {
  if (!artworkId) return null;
  return `/api/art/${encodeURIComponent(artworkId)}`;
}

export function streamUrl(
  trackId: string,
  quality: StreamQuality,
  format: StreamFormat,
  offsetSec = 0,
  streamToken = ''
): string {
  const params = new URLSearchParams();
  if (streamToken) params.set('st', streamToken);
  params.set('quality', quality);
  if (quality !== 'original') params.set('format', format);
  if (offsetSec > 0.5) params.set('offset', offsetSec.toFixed(1));
  return `/api/stream/${encodeURIComponent(trackId)}?${params.toString()}`;
}

export const api = {
  authStatus: () => request<{ needsSetup: boolean; appName: string; version: string }>('/api/auth/status'),
  setup: (username: string, displayName: string, password: string) =>
    request<{ token: string; user: User }>('/api/auth/setup', {
      method: 'POST',
      body: JSON.stringify({ username, displayName, password }),
    }),
  login: (username: string, password: string) =>
    request<{
      token?: string;
      user?: User;
      requires2FA?: boolean;
      challengeToken?: string;
      username?: string;
    }>('/api/auth/login', {
      method: 'POST',
      body: JSON.stringify({ username, password }),
    }),
  login2FA: (challengeToken: string, code: string) =>
    request<{ token: string; user: User }>('/api/auth/login/2fa', {
      method: 'POST',
      body: JSON.stringify({ challengeToken, code }),
    }),
  me: () => request<User>('/api/auth/me'),
  changePassword: (currentPassword: string, newPassword: string) =>
    request<{ ok: boolean; token: string }>('/api/auth/password', {
      method: 'POST',
      body: JSON.stringify({ currentPassword, newPassword }),
    }),
  setup2FA: () =>
    request<{ secret: string; otpauthUrl: string; qrDataUrl: string }>('/api/auth/2fa/setup', {
      method: 'POST',
    }),
  verify2FA: (code: string) =>
    request<{ enabled: boolean; recoveryCodes: string[]; user: User }>('/api/auth/2fa/verify', {
      method: 'POST',
      body: JSON.stringify({ code }),
    }),
  disable2FA: (password: string, code: string) =>
    request<{ enabled: boolean; user: User }>('/api/auth/2fa/disable', {
      method: 'POST',
      body: JSON.stringify({ password, code }),
    }),

  home: () => request<HomeData>('/api/home'),
  search: (q: string) => request<SearchResults>(`/api/search?q=${encodeURIComponent(q)}`),
  albums: (sort = 'recent', genre = '') => {
    const p = new URLSearchParams({ limit: '200', sort });
    if (genre) p.set('genre', genre);
    return request<{ albums: Album[] }>(`/api/albums?${p.toString()}`);
  },
  album: (id: string) => request<{ album: Album; tracks: Track[] }>(`/api/albums/${encodeURIComponent(id)}`),
  artists: (sort = 'name') => request<{ artists: Artist[] }>(`/api/artists?limit=200&sort=${sort}`),
  artist: (id: string) =>
    request<{ artist: Artist; albums: Album[]; tracks: Track[] }>(`/api/artists/${encodeURIComponent(id)}`),
  genres: () => request<{ genres: GenreSummary[] }>('/api/genres'),
  tracks: (sort = 'recent') => request<{ tracks: Track[] }>(`/api/tracks?limit=300&sort=${sort}`),

  likes: () => request<{ tracks: Track[] }>('/api/likes'),
  toggleLike: (trackId: string) =>
    request<{ liked: boolean }>(`/api/tracks/${encodeURIComponent(trackId)}/like`, { method: 'POST' }),
  recordPlay: (trackId: string) =>
    request<{ ok: boolean }>(`/api/tracks/${encodeURIComponent(trackId)}/play`, { method: 'POST' }),

  playlists: () => request<{ playlists: Playlist[] }>('/api/playlists'),
  createPlaylist: (name: string, description = '') =>
    request<Playlist>('/api/playlists', {
      method: 'POST',
      body: JSON.stringify({ name, description }),
    }),
  playlist: (id: string) =>
    request<{ playlist: Playlist; tracks: Track[] }>(`/api/playlists/${encodeURIComponent(id)}`),
  updatePlaylist: (id: string, name: string, description: string) =>
    request<{ ok: boolean }>(`/api/playlists/${encodeURIComponent(id)}`, {
      method: 'PUT',
      body: JSON.stringify({ name, description }),
    }),
  deletePlaylist: (id: string) =>
    request<{ ok: boolean }>(`/api/playlists/${encodeURIComponent(id)}`, { method: 'DELETE' }),
  addPlaylistTrack: (playlistId: string, trackId: string) =>
    request<{ ok: boolean }>(`/api/playlists/${encodeURIComponent(playlistId)}/tracks`, {
      method: 'POST',
      body: JSON.stringify({ trackId }),
    }),
  removePlaylistTrack: (playlistId: string, trackId: string) =>
    request<{ ok: boolean }>(
      `/api/playlists/${encodeURIComponent(playlistId)}/tracks/${encodeURIComponent(trackId)}`,
      { method: 'DELETE' }
    ),

  scanStatus: () => request<ScanStatus>('/api/admin/scan'),
  triggerScan: (full = false) =>
    request<{ started: boolean; status: ScanStatus }>(`/api/admin/scan?full=${full}`, { method: 'POST' }),
  triggerEnrich: () => request<{ started: boolean }>('/api/admin/enrich', { method: 'POST' }),
  stats: () =>
    request<{ stats: LibraryStats; scanStatus: ScanStatus; musicDir: string; enableEnrichment: boolean }>(
      '/api/admin/stats'
    ),

  // Admin User Management & Access Control
  adminUsers: () => request<{ users: User[] }>('/api/admin/users'),
  adminCreateUser: (payload: {
    username: string;
    displayName: string;
    password: string;
    role: string;
    isActive: boolean;
    canStream: boolean;
    canManagePlaylists: boolean;
    canDownload: boolean;
  }) =>
    request<{ user: User }>('/api/admin/users', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),
  adminUpdateUser: (
    id: string,
    payload: {
      displayName: string;
      role: string;
      isActive: boolean;
      canStream: boolean;
      canManagePlaylists: boolean;
      canDownload: boolean;
      newPassword?: string;
    }
  ) =>
    request<{ user: User }>(`/api/admin/users/${encodeURIComponent(id)}`, {
      method: 'PUT',
      body: JSON.stringify(payload),
    }),
  adminDeleteUser: (id: string) =>
    request<{ ok: boolean }>(`/api/admin/users/${encodeURIComponent(id)}`, { method: 'DELETE' }),
  adminResetUser2FA: (id: string) =>
    request<{ ok: boolean; user: User }>(`/api/admin/users/${encodeURIComponent(id)}/reset-2fa`, {
      method: 'POST',
    }),
  adminRevokeUserSessions: (id: string) =>
    request<{ ok: boolean }>(`/api/admin/users/${encodeURIComponent(id)}/revoke-sessions`, {
      method: 'POST',
    }),

  // Admin Music Sources (NAS & Local/NFS Folders)
  adminSources: () => request<{ sources: MusicSource[]; defaultDir: string }>('/api/admin/sources'),
  adminTestSource: (payload: Record<string, unknown>) =>
    request<{ ok: boolean; message: string }>('/api/admin/sources/test', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),
  adminCreateSource: (payload: Record<string, unknown>) =>
    request<{ source: MusicSource }>('/api/admin/sources', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),
  adminUpdateSource: (id: string, payload: Record<string, unknown>) =>
    request<{ source: MusicSource }>(`/api/admin/sources/${encodeURIComponent(id)}`, {
      method: 'PUT',
      body: JSON.stringify(payload),
    }),
  adminScanSource: (id: string, full = false) =>
    request<{ started: boolean; status: ScanStatus }>(
      `/api/admin/sources/${encodeURIComponent(id)}/scan?full=${full}`,
      { method: 'POST' }
    ),
  adminDeleteSource: (id: string) =>
    request<{ ok: boolean }>(`/api/admin/sources/${encodeURIComponent(id)}`, { method: 'DELETE' }),
};

export function formatDuration(sec: number): string {
  if (!sec || !isFinite(sec) || sec < 0) return '0:00';
  const total = Math.floor(sec);
  const h = Math.floor(total / 3600);
  const m = Math.floor((total % 3600) / 60);
  const s = total % 60;
  if (h > 0) {
    return `${h}:${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`;
  }
  return `${m}:${String(s).padStart(2, '0')}`;
}

export function formatTotalTime(sec: number): string {
  if (!sec || sec < 60) return '< 1 min';
  const mins = Math.round(sec / 60);
  const h = Math.floor(mins / 60);
  const m = mins % 60;
  if (h > 0) return `${h} hr ${m} min`;
  return `${m} min`;
}

export function formatBytes(bytes: number): string {
  if (!bytes) return '0 B';
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  let idx = 0;
  let val = bytes;
  while (val >= 1024 && idx < units.length - 1) {
    val /= 1024;
    idx++;
  }
  return `${val.toFixed(idx >= 2 ? 1 : 0)} ${units[idx]}`;
}
