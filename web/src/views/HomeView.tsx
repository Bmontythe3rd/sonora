import React, { useState } from 'react';
import { Heart, Play, Sparkles } from 'lucide-react';
import { usePlayer } from '../context/PlayerContext';
import type { Album, HomeData, Route } from '../types';
import { Artwork, PlaylistMosaic } from '../components/Artwork';

interface HomeViewProps {
  data: HomeData | null;
  likedCount: number;
  onNavigate: (r: Route) => void;
  onPlayAlbum: (albumId: string) => void;
  onPlayPlaylist: (playlistId: string) => void;
  onPlayLiked: () => void;
}

function greeting(): string {
  const h = new Date().getHours();
  if (h < 12) return 'Good morning';
  if (h < 18) return 'Good afternoon';
  return 'Good evening';
}

export const HomeView: React.FC<HomeViewProps> = ({
  data,
  likedCount,
  onNavigate,
  onPlayAlbum,
  onPlayPlaylist,
  onPlayLiked,
}) => {
  const { playTrack } = usePlayer();
  const [hoverColor, setHoverColor] = useState<string>('#1DB954');

  if (!data) {
    return (
      <div className="p-8 space-y-6 animate-pulse">
        <div className="h-9 w-56 bg-white/10 rounded" />
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3">
          {Array.from({ length: 6 }).map((_, i) => (
            <div key={i} className="h-16 bg-white/10 rounded-md" />
          ))}
        </div>
      </div>
    );
  }

  const isEmpty = data.stats.tracks === 0;

  // Quick-access 6-card Spotify header grid
  const quickAlbums: Album[] = data.recentAlbums.slice(0, 5);

  return (
    <div
      className="min-h-full pb-12 transition-colors duration-700"
      style={{
        background: `linear-gradient(180deg, ${hoverColor}38 0%, #121212 320px)`,
      }}
    >
      <div className="px-6 pt-6 space-y-9">
        {/* Greeting + Quick Access Grid */}
        <section>
          <h1 className="text-3xl font-extrabold tracking-tight mb-5">{greeting()}</h1>

          {isEmpty ? (
            <div className="bg-[#181818] border border-white/10 rounded-xl p-8 max-w-2xl">
              <div className="flex items-center gap-3 mb-3">
                <Sparkles className="w-6 h-6 text-[#1DB954]" />
                <h2 className="text-xl font-bold">Your music library is ready</h2>
              </div>
              <p className="text-sm text-[#B3B3B3] leading-relaxed mb-5">
                Drop your MP3, FLAC, ALAC, M4A, OGG, Opus, WAV, WMA, APE, or DSD audio files into your
                configured music folder. Sonora automatically scans your files, reads tags, extracts embedded
                covers, and discovers missing album art and artist photos online.
              </p>
              <button
                onClick={() => onNavigate({ page: 'settings' })}
                className="px-5 py-2.5 rounded-full bg-[#1DB954] hover:bg-[#1ED760] text-black font-bold text-sm transition-transform hover:scale-105"
              >
                Open Server & Scan Settings
              </button>
            </div>
          ) : (
            <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3">
              {/* Liked Songs Quick Tile */}
              <div
                onClick={() => onNavigate({ page: 'likes' })}
                onMouseEnter={() => setHoverColor('#450AF5')}
                className="group relative flex items-center gap-4 bg-white/[0.08] hover:bg-white/[0.18] rounded-md overflow-hidden cursor-pointer transition-colors pr-3"
              >
                <div className="w-16 h-16 bg-gradient-to-br from-[#450af5] via-[#6b46e5] to-[#c4efd9] flex items-center justify-center shrink-0">
                  <Heart className="w-7 h-7 text-white fill-white" />
                </div>
                <div className="font-bold text-sm truncate flex-1">Liked Songs ({likedCount})</div>
                <button
                  onClick={(e) => {
                    e.stopPropagation();
                    onPlayLiked();
                  }}
                  className="w-11 h-11 rounded-full bg-[#1DB954] hover:bg-[#1ED760] text-black flex items-center justify-center shadow-xl opacity-0 translate-y-1 group-hover:opacity-100 group-hover:translate-y-0 transition-all hover:scale-105"
                  title="Play Liked Songs"
                >
                  <Play className="w-5 h-5 fill-black ml-0.5" />
                </button>
              </div>

              {/* Playlists or Recent Albums Quick Tiles */}
              {data.playlists.slice(0, 2).map((pl) => (
                <div
                  key={pl.id}
                  onClick={() => onNavigate({ page: 'playlist', id: pl.id })}
                  onMouseEnter={() => setHoverColor('#1DB954')}
                  className="group relative flex items-center gap-4 bg-white/[0.08] hover:bg-white/[0.18] rounded-md overflow-hidden cursor-pointer transition-colors pr-3"
                >
                  <div className="w-16 h-16 shrink-0">
                    <PlaylistMosaic artIds={pl.coverArtIds || []} />
                  </div>
                  <div className="font-bold text-sm truncate flex-1">{pl.name}</div>
                  <button
                    onClick={(e) => {
                      e.stopPropagation();
                      onPlayPlaylist(pl.id);
                    }}
                    className="w-11 h-11 rounded-full bg-[#1DB954] hover:bg-[#1ED760] text-black flex items-center justify-center shadow-xl opacity-0 translate-y-1 group-hover:opacity-100 group-hover:translate-y-0 transition-all hover:scale-105"
                  >
                    <Play className="w-5 h-5 fill-black ml-0.5" />
                  </button>
                </div>
              ))}

              {quickAlbums.slice(0, Math.max(0, 5 - Math.min(2, data.playlists.length))).map((al) => (
                <div
                  key={al.id}
                  onClick={() => onNavigate({ page: 'album', id: al.id })}
                  onMouseEnter={() => setHoverColor(al.dominantColor || '#1DB954')}
                  className="group relative flex items-center gap-4 bg-white/[0.08] hover:bg-white/[0.18] rounded-md overflow-hidden cursor-pointer transition-colors pr-3"
                >
                  <Artwork artworkId={al.artworkId} alt={al.title} className="w-16 h-16" rounded="sm" />
                  <div className="font-bold text-sm truncate flex-1">{al.title}</div>
                  <button
                    onClick={(e) => {
                      e.stopPropagation();
                      onPlayAlbum(al.id);
                    }}
                    className="w-11 h-11 rounded-full bg-[#1DB954] hover:bg-[#1ED760] text-black flex items-center justify-center shadow-xl opacity-0 translate-y-1 group-hover:opacity-100 group-hover:translate-y-0 transition-all hover:scale-105"
                  >
                    <Play className="w-5 h-5 fill-black ml-0.5" />
                  </button>
                </div>
              ))}
            </div>
          )}
        </section>

        {/* Recently Played */}
        {data.recentlyPlayed.length > 0 && (
          <section>
            <h2 className="text-2xl font-bold tracking-tight mb-4">Jump back in</h2>
            <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 gap-5">
              {data.recentlyPlayed.slice(0, 6).map((t, idx) => (
                <div
                  key={t.id}
                  onClick={() => playTrack(t, data.recentlyPlayed, idx)}
                  className="group bg-[#181818] hover:bg-[#282828] p-4 rounded-lg transition-colors cursor-pointer"
                >
                  <div className="relative mb-3.5 aspect-square">
                    <Artwork artworkId={t.artworkId} alt={t.title} className="w-full h-full shadow-lg" />
                    <button
                      className="absolute bottom-2 right-2 w-12 h-12 rounded-full bg-[#1DB954] text-black flex items-center justify-center shadow-2xl opacity-0 translate-y-2 group-hover:opacity-100 group-hover:translate-y-0 transition-all hover:scale-105"
                      title="Play"
                    >
                      <Play className="w-5 h-5 fill-black ml-0.5" />
                    </button>
                  </div>
                  <div className="font-bold text-sm text-white truncate">{t.title}</div>
                  <div className="text-xs text-[#B3B3B3] truncate mt-1">{t.artistName}</div>
                </div>
              ))}
            </div>
          </section>
        )}

        {/* Recently Added Albums */}
        {data.recentAlbums.length > 0 && (
          <section>
            <h2 className="text-2xl font-bold tracking-tight mb-4">Recently added albums</h2>
            <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 gap-5">
              {data.recentAlbums.slice(0, 12).map((al) => (
                <div
                  key={al.id}
                  onClick={() => onNavigate({ page: 'album', id: al.id })}
                  className="group bg-[#181818] hover:bg-[#282828] p-4 rounded-lg transition-colors cursor-pointer"
                >
                  <div className="relative mb-3.5 aspect-square">
                    <Artwork artworkId={al.artworkId} alt={al.title} className="w-full h-full shadow-lg" />
                    <button
                      onClick={(e) => {
                        e.stopPropagation();
                        onPlayAlbum(al.id);
                      }}
                      className="absolute bottom-2 right-2 w-12 h-12 rounded-full bg-[#1DB954] text-black flex items-center justify-center shadow-2xl opacity-0 translate-y-2 group-hover:opacity-100 group-hover:translate-y-0 transition-all hover:scale-105"
                      title="Play album"
                    >
                      <Play className="w-5 h-5 fill-black ml-0.5" />
                    </button>
                  </div>
                  <div className="font-bold text-sm text-white truncate">{al.title}</div>
                  <div className="text-xs text-[#B3B3B3] truncate mt-1">
                    {al.year ? `${al.year} • ` : ''}
                    {al.artistName}
                  </div>
                </div>
              ))}
            </div>
          </section>
        )}

        {/* Artists */}
        {data.artists.length > 0 && (
          <section>
            <h2 className="text-2xl font-bold tracking-tight mb-4">Your artists</h2>
            <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 gap-5">
              {data.artists.slice(0, 6).map((ar) => (
                <div
                  key={ar.id}
                  onClick={() => onNavigate({ page: 'artist', id: ar.id })}
                  className="group bg-[#181818] hover:bg-[#282828] p-4 rounded-lg transition-colors cursor-pointer"
                >
                  <div className="relative mb-3.5 aspect-square">
                    <Artwork
                      artworkId={ar.artworkId}
                      alt={ar.name}
                      className="w-full h-full shadow-xl"
                      rounded="full"
                      kind="artist"
                    />
                  </div>
                  <div className="font-bold text-sm text-white truncate">{ar.name}</div>
                  <div className="text-xs text-[#B3B3B3] mt-1">Artist</div>
                </div>
              ))}
            </div>
          </section>
        )}
      </div>
    </div>
  );
};
