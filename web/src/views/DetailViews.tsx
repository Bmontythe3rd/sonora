import React, { useEffect, useState } from 'react';
import { Heart, Play, Shuffle, Trash2 } from 'lucide-react';
import { api, artworkUrl, formatTotalTime } from '../api';
import { Artwork, PlaylistMosaic } from '../components/Artwork';
import { TrackTable } from '../components/TrackTable';
import { usePlayer } from '../context/PlayerContext';
import type { Album, Artist, Playlist, Route, Track } from '../types';

interface CommonProps {
  playlists: Playlist[];
  onNavigate: (r: Route) => void;
  onAddToPlaylist: (playlistId: string, trackId: string) => void;
  onRefreshPlaylists: () => void;
}

export const AlbumView: React.FC<CommonProps & { albumId: string }> = ({
  albumId,
  playlists,
  onNavigate,
  onAddToPlaylist,
}) => {
  const { playTrack, toggleShuffle, shuffle } = usePlayer();
  const [album, setAlbum] = useState<Album | null>(null);
  const [tracks, setTracks] = useState<Track[]>([]);

  useEffect(() => {
    api.album(albumId).then((r) => {
      setAlbum(r.album);
      setTracks(r.tracks);
    });
  }, [albumId]);

  if (!album) return <div className="p-8 text-sm text-[#B3B3B3]">Loading album...</div>;

  const bg = album.dominantColor || '#284B63';

  return (
    <div className="min-h-full pb-12">
      <div
        className="px-6 pt-10 pb-7 flex flex-col sm:flex-row items-start sm:items-end gap-6"
        style={{ background: `linear-gradient(180deg, ${bg}CC 0%, ${bg}44 75%, #121212 100%)` }}
      >
        <Artwork artworkId={album.artworkId} alt={album.title} className="w-48 h-48 lg:w-56 lg:h-56 shadow-2xl" />
        <div className="min-w-0">
          <div className="text-xs font-bold uppercase tracking-wider">Album</div>
          <h1 className="text-3xl sm:text-5xl font-black tracking-tight mt-2 mb-4 break-words">{album.title}</h1>
          <div className="flex flex-wrap items-center gap-1.5 text-sm text-white/90">
            <button
              onClick={() => onNavigate({ page: 'artist', id: album.artistId })}
              className="font-bold hover:underline"
            >
              {album.artistName}
            </button>
            {album.year > 0 && <span className="text-white/75">• {album.year}</span>}
            {album.genre && <span className="text-white/75">• {album.genre}</span>}
            <span className="text-white/75">
              • {tracks.length} songs, {formatTotalTime(album.totalDuration)}
            </span>
          </div>
        </div>
      </div>

      <div className="px-6 py-4 flex items-center gap-5">
        <button
          onClick={() => tracks.length > 0 && playTrack(tracks[0], tracks, 0)}
          className="w-14 h-14 rounded-full bg-[#1DB954] hover:bg-[#1ED760] text-black flex items-center justify-center shadow-xl hover:scale-105 transition-transform"
          title="Play album"
        >
          <Play className="w-6 h-6 fill-black ml-0.5" />
        </button>
        <button
          onClick={() => {
            if (!shuffle) toggleShuffle();
            if (tracks.length > 0) {
              const r = Math.floor(Math.random() * tracks.length);
              playTrack(tracks[r], tracks, r);
            }
          }}
          className="text-[#B3B3B3] hover:text-white p-2"
          title="Shuffle play"
        >
          <Shuffle className="w-6 h-6" />
        </button>
      </div>

      <div className="px-4">
        <TrackTable
          tracks={tracks}
          playlists={playlists}
          showAlbum={false}
          showCover={false}
          onNavigate={onNavigate}
          onAddToPlaylist={onAddToPlaylist}
        />
      </div>
    </div>
  );
};

export const ArtistView: React.FC<CommonProps & { artistId: string }> = ({
  artistId,
  playlists,
  onNavigate,
  onAddToPlaylist,
}) => {
  const { playTrack } = usePlayer();
  const [artist, setArtist] = useState<Artist | null>(null);
  const [albums, setAlbums] = useState<Album[]>([]);
  const [tracks, setTracks] = useState<Track[]>([]);

  useEffect(() => {
    api.artist(artistId).then((r) => {
      setArtist(r.artist);
      setAlbums(r.albums);
      setTracks(r.tracks);
    });
  }, [artistId]);

  if (!artist) return <div className="p-8 text-sm text-[#B3B3B3]">Loading artist...</div>;

  const heroImg = artworkUrl(artist.artworkId);

  return (
    <div className="min-h-full pb-12">
      <div className="relative h-72 flex items-end px-6 pb-7 overflow-hidden bg-[#222]">
        {heroImg && (
          <img
            src={heroImg}
            alt={artist.name}
            className="absolute inset-0 w-full h-full object-cover object-center opacity-55 scale-105 blur-[1px]"
          />
        )}
        <div className="absolute inset-0 bg-gradient-to-t from-[#121212] via-[#121212]/40 to-transparent" />
        <div className="relative z-10 flex items-end gap-5">
          <Artwork artworkId={artist.artworkId} alt={artist.name} className="w-36 h-36 shadow-2xl" rounded="full" kind="artist" />
          <div>
            <div className="text-xs font-bold uppercase tracking-wider text-white/90">Artist</div>
            <h1 className="text-4xl sm:text-6xl font-black tracking-tight mt-1">{artist.name}</h1>
            <p className="text-sm text-white/80 mt-2">
              {artist.albumCount} albums • {artist.trackCount} songs in your library
            </p>
          </div>
        </div>
      </div>

      <div className="px-6 py-4">
        <button
          onClick={() => tracks.length > 0 && playTrack(tracks[0], tracks, 0)}
          className="w-14 h-14 rounded-full bg-[#1DB954] hover:bg-[#1ED760] text-black flex items-center justify-center shadow-xl hover:scale-105 transition-transform"
        >
          <Play className="w-6 h-6 fill-black ml-0.5" />
        </button>
      </div>

      {tracks.length > 0 && (
        <section className="px-4 mb-8">
          <h2 className="text-xl font-bold px-2 mb-3">Popular</h2>
          <TrackTable
            tracks={tracks.slice(0, 10)}
            playlists={playlists}
            onNavigate={onNavigate}
            onAddToPlaylist={onAddToPlaylist}
          />
        </section>
      )}

      {albums.length > 0 && (
        <section className="px-6">
          <h2 className="text-xl font-bold mb-4">Discography</h2>
          <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 gap-5">
            {albums.map((al) => (
              <div
                key={al.id}
                onClick={() => onNavigate({ page: 'album', id: al.id })}
                className="group bg-[#181818] hover:bg-[#282828] p-4 rounded-lg cursor-pointer transition-colors"
              >
                <div className="aspect-square mb-3">
                  <Artwork artworkId={al.artworkId} alt={al.title} className="w-full h-full shadow-lg" />
                </div>
                <div className="font-bold text-sm truncate">{al.title}</div>
                <div className="text-xs text-[#B3B3B3] mt-1">{al.year || 'Album'}</div>
              </div>
            ))}
          </div>
        </section>
      )}
    </div>
  );
};

export const LikesView: React.FC<CommonProps> = ({ playlists, onNavigate, onAddToPlaylist }) => {
  const { playTrack } = usePlayer();
  const [tracks, setTracks] = useState<Track[]>([]);

  const load = () => {
    api.likes().then((r) => setTracks(r.tracks || []));
  };

  useEffect(() => {
    load();
    window.addEventListener('sonora:like-changed', load);
    return () => window.removeEventListener('sonora:like-changed', load);
  }, []);

  return (
    <div className="min-h-full pb-12">
      <div
        className="px-6 pt-10 pb-7 flex items-end gap-6"
        style={{ background: 'linear-gradient(180deg, #5038A0 0%, #2B1F54 75%, #121212 100%)' }}
      >
        <div className="w-48 h-48 rounded-md bg-gradient-to-br from-[#450af5] via-[#6b46e5] to-[#c4efd9] flex items-center justify-center shadow-2xl shrink-0">
          <Heart className="w-20 h-20 text-white fill-white" />
        </div>
        <div>
          <div className="text-xs font-bold uppercase tracking-wider">Playlist</div>
          <h1 className="text-4xl sm:text-6xl font-black tracking-tight mt-2 mb-3">Liked Songs</h1>
          <div className="text-sm text-white/80">{tracks.length} songs</div>
        </div>
      </div>

      <div className="px-6 py-4">
        <button
          onClick={() => tracks.length > 0 && playTrack(tracks[0], tracks, 0)}
          disabled={tracks.length === 0}
          className="w-14 h-14 rounded-full bg-[#1DB954] hover:bg-[#1ED760] text-black flex items-center justify-center shadow-xl hover:scale-105 transition-transform disabled:opacity-40"
        >
          <Play className="w-6 h-6 fill-black ml-0.5" />
        </button>
      </div>

      <div className="px-4">
        <TrackTable tracks={tracks} playlists={playlists} onNavigate={onNavigate} onAddToPlaylist={onAddToPlaylist} />
      </div>
    </div>
  );
};

export const PlaylistView: React.FC<CommonProps & { playlistId: string }> = ({
  playlistId,
  playlists,
  onNavigate,
  onAddToPlaylist,
  onRefreshPlaylists,
}) => {
  const { playTrack } = usePlayer();
  const [playlist, setPlaylist] = useState<Playlist | null>(null);
  const [tracks, setTracks] = useState<Track[]>([]);

  const load = () => {
    api.playlist(playlistId).then((r) => {
      setPlaylist(r.playlist);
      setTracks(r.tracks || []);
    });
  };

  useEffect(() => {
    load();
  }, [playlistId]);

  if (!playlist) return <div className="p-8 text-sm text-[#B3B3B3]">Loading playlist...</div>;

  const handleDelete = async () => {
    if (!confirm(`Delete playlist "${playlist.name}"?`)) return;
    await api.deletePlaylist(playlist.id);
    onRefreshPlaylists();
    onNavigate({ page: 'home' });
  };

  const handleRemoveTrack = async (trackId: string) => {
    await api.removePlaylistTrack(playlist.id, trackId);
    load();
    onRefreshPlaylists();
  };

  return (
    <div className="min-h-full pb-12">
      <div
        className="px-6 pt-10 pb-7 flex flex-col sm:flex-row items-start sm:items-end gap-6"
        style={{ background: 'linear-gradient(180deg, #1E3A5F 0%, #162436 75%, #121212 100%)' }}
      >
        <div className="w-48 h-48 shadow-2xl shrink-0">
          <PlaylistMosaic artIds={playlist.coverArtIds || []} />
        </div>
        <div>
          <div className="text-xs font-bold uppercase tracking-wider">Playlist</div>
          <h1 className="text-4xl sm:text-5xl font-black tracking-tight mt-2 mb-3">{playlist.name}</h1>
          {playlist.description && <p className="text-sm text-white/75 mb-2">{playlist.description}</p>}
          <div className="text-sm text-white/80">
            {tracks.length} songs • {formatTotalTime(playlist.totalDuration)}
          </div>
        </div>
      </div>

      <div className="px-6 py-4 flex items-center gap-4">
        <button
          onClick={() => tracks.length > 0 && playTrack(tracks[0], tracks, 0)}
          disabled={tracks.length === 0}
          className="w-14 h-14 rounded-full bg-[#1DB954] hover:bg-[#1ED760] text-black flex items-center justify-center shadow-xl hover:scale-105 transition-transform disabled:opacity-40"
        >
          <Play className="w-6 h-6 fill-black ml-0.5" />
        </button>
        <button
          onClick={handleDelete}
          className="text-[#B3B3B3] hover:text-red-400 p-2 rounded-full hover:bg-white/10 transition-colors"
          title="Delete playlist"
        >
          <Trash2 className="w-5 h-5" />
        </button>
      </div>

      <div className="px-4">
        <TrackTable
          tracks={tracks}
          playlists={playlists}
          onNavigate={onNavigate}
          onAddToPlaylist={onAddToPlaylist}
          onRemoveFromPlaylist={handleRemoveTrack}
        />
      </div>
    </div>
  );
};

export const GenreView: React.FC<{ genre: string; onNavigate: (r: Route) => void }> = ({ genre, onNavigate }) => {
  const [albums, setAlbums] = useState<Album[]>([]);

  useEffect(() => {
    api.albums('title', genre).then((r) => setAlbums(r.albums || []));
  }, [genre]);

  return (
    <div className="px-6 py-8 pb-12">
      <div className="text-xs font-bold uppercase tracking-wider text-[#1DB954] mb-1">Genre</div>
      <h1 className="text-4xl font-black mb-6">{genre}</h1>
      <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 gap-5">
        {albums.map((al) => (
          <div
            key={al.id}
            onClick={() => onNavigate({ page: 'album', id: al.id })}
            className="bg-[#181818] hover:bg-[#282828] p-4 rounded-lg cursor-pointer transition-colors"
          >
            <div className="aspect-square mb-3">
              <Artwork artworkId={al.artworkId} alt={al.title} className="w-full h-full" />
            </div>
            <div className="font-bold text-sm truncate">{al.title}</div>
            <div className="text-xs text-[#B3B3B3] truncate mt-1">{al.artistName}</div>
          </div>
        ))}
      </div>
    </div>
  );
};
