export type UserRole = 'admin' | 'curator' | 'listener';

export interface MusicSource {
  id: string;
  name: string;
  type: 'smb' | 'local';
  syncMode: 'stream' | 'mirror';
  localPath: string;
  host: string;
  port: number;
  share: string;
  subpath: string;
  username: string;
  hasPassword: boolean;
  domain: string;
  enabled: boolean;
  lastSyncAt: number;
  lastError: string;
  trackCount: number;
  createdAt: number;
}

export interface User {
  id: string;
  username: string;
  displayName: string;
  isAdmin: boolean;
  role: UserRole;
  isActive: boolean;
  canStream: boolean;
  canManagePlaylists: boolean;
  canDownload: boolean;
  totpEnabled: boolean;
  lastLoginAt: number;
  createdAt: number;
}

export interface Artist {
  id: string;
  name: string;
  sortName: string;
  mbid?: string;
  bio?: string;
  artworkId: string;
  albumCount: number;
  trackCount: number;
}

export interface Album {
  id: string;
  artistId: string;
  artistName: string;
  title: string;
  sortTitle: string;
  year: number;
  genre: string;
  mbid?: string;
  artworkId: string;
  dominantColor: string;
  trackCount: number;
  totalDuration: number;
}

export interface Track {
  id: string;
  albumId: string;
  albumTitle: string;
  artistId: string;
  artistName: string;
  albumArtist: string;
  title: string;
  trackNumber: number;
  discNumber: number;
  duration: number;
  year: number;
  genre: string;
  fileSize: number;
  format: string;
  codec: string;
  bitrate: number;
  sampleRate: number;
  bitDepth: number;
  channels: number;
  artworkId: string;
  dominantColor: string;
  lyrics?: string;
  playCount: number;
  lastPlayedAt: number;
  liked: boolean;
}

export interface Playlist {
  id: string;
  userId: string;
  name: string;
  description: string;
  artworkId: string;
  coverArtIds: string[];
  trackCount: number;
  totalDuration: number;
}

export interface LibraryStats {
  tracks: number;
  albums: number;
  artists: number;
  playlists: number;
  totalDuration: number;
  totalBytes: number;
  genres: number;
}

export interface ScanStatus {
  scanning: boolean;
  scannedFiles: number;
  addedOrUpdated: number;
  removedFiles: number;
  errorCount: number;
  lastScanAt: number;
  lastDurationMs: number;
  currentFile?: string;
}

export interface HomeData {
  recentlyPlayed: Track[];
  recentAlbums: Album[];
  topTracks: Track[];
  artists: Artist[];
  playlists: Playlist[];
  stats: LibraryStats;
  scanStatus: ScanStatus;
}

export interface SearchResults {
  tracks: Track[];
  albums: Album[];
  artists: Artist[];
  playlists: Playlist[];
}

export interface GenreSummary {
  name: string;
  trackCount: number;
  albumCount: number;
  artworkId: string;
}

export type StreamQuality = 'original' | '320' | '256' | '192' | '128';
export type StreamFormat = 'mp3' | 'opus';
export type RepeatMode = 'off' | 'all' | 'one';

export type Route =
  | { page: 'home' }
  | { page: 'search'; initialQuery?: string }
  | { page: 'album'; id: string }
  | { page: 'artist'; id: string }
  | { page: 'playlist'; id: string }
  | { page: 'likes' }
  | { page: 'genre'; name: string }
  | { page: 'settings' }
  | { page: 'admin' };
