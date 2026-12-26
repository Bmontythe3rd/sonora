import type {
  Album,
  Artist,
  GenreSummary,
  HomeData,
  LibraryStats,
  Playlist,
  ScanStatus,
  SearchResults,
  StreamFormat,
  StreamQuality,
  Track,
  User,
} from './types';

const TOKEN_KEY = 'sonora_token';

export function getToken(): string | null {
  return localStorage.getItem(TOKEN_KEY);
}

export function setToken(token: string | null) {
  if (token) {
    localStorage.setItem(TOKEN_KEY, token);
  } else {
    localStorage.removeItem(TOKEN_KEY);
  }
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
  offsetSec = 0
): string {
  const params = new URLSearchParams();
  const token = getToken();
  if (token) params.set('token', token);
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
    request<{ token: string; user: User }>('/api/auth/login', {
      method: 'POST',
      body: JSON.stringify({ username, password }),
    }),
  me: () => request<User>('/api/auth/me'),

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
