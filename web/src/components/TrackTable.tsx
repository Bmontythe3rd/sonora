import React, { useState } from 'react';
import { Clock, Heart, ListPlus, MoreHorizontal, Play, Pause, Plus, Trash2 } from 'lucide-react';
import { formatDuration } from '../api';
import { usePlayer } from '../context/PlayerContext';
import type { Playlist, Route, Track } from '../types';
import { Artwork, EqualizerBars } from './Artwork';

interface TrackTableProps {
  tracks: Track[];
  playlists: Playlist[];
  showAlbum?: boolean;
  showCover?: boolean;
  onNavigate: (r: Route) => void;
  onAddToPlaylist: (playlistId: string, trackId: string) => void;
  onRemoveFromPlaylist?: (trackId: string) => void;
}

export const TrackTable: React.FC<TrackTableProps> = ({
  tracks,
  playlists,
  showAlbum = true,
  showCover = true,
  onNavigate,
  onAddToPlaylist,
  onRemoveFromPlaylist,
}) => {
  const { currentTrack, isPlaying, playTrack, togglePlay, addToQueue, playNext, toggleLikeTrack } = usePlayer();
  const [menuTrackId, setMenuTrackId] = useState<string | null>(null);
  const [likedOverrides, setLikedOverrides] = useState<Record<string, boolean>>({});

  const handleLike = async (e: React.MouseEvent, track: Track) => {
    e.stopPropagation();
    const newLiked = await toggleLikeTrack(track.id);
    setLikedOverrides((prev) => ({ ...prev, [track.id]: newLiked }));
  };

  if (tracks.length === 0) {
    return <p className="text-sm text-[#B3B3B3] py-8 text-center">No tracks here yet.</p>;
  }

  return (
    <div className="w-full">
      {/* Header Row */}
      <div
        className={`grid items-center gap-4 px-4 py-2 text-xs font-medium uppercase tracking-wider text-[#B3B3B3] border-b border-white/10 mb-2 ${
          showAlbum
            ? 'grid-cols-[32px_minmax(0,4fr)_minmax(0,2.5fr)_84px_40px_56px_32px]'
            : 'grid-cols-[32px_minmax(0,5fr)_92px_40px_56px_32px]'
        }`}
      >
        <span className="text-right">#</span>
        <span>Title</span>
        {showAlbum && <span className="hidden md:block">Album</span>}
        <span className="hidden sm:block text-center">Format</span>
        <span />
        <span className="flex justify-end">
          <Clock className="w-4 h-4" />
        </span>
        <span />
      </div>

      {/* Rows */}
      <div className="space-y-0.5">
        {tracks.map((track, idx) => {
          const isCurrent = currentTrack?.id === track.id;
          const isLiked = likedOverrides[track.id] !== undefined ? likedOverrides[track.id] : track.liked;
          const badge = track.format ? track.format.toUpperCase() : 'AUDIO';
          const isHiRes = track.format === 'flac' || track.format === 'alac' || track.format === 'wav' || track.format === 'dsf';

          return (
            <div
              key={`${track.id}-${idx}`}
              onDoubleClick={() => playTrack(track, tracks, idx)}
              onClick={() => {
                if (menuTrackId) setMenuTrackId(null);
              }}
              className={`group relative grid items-center gap-4 px-4 py-2 rounded-md transition-colors hover:bg-white/10 cursor-default ${
                isCurrent ? 'bg-white/[0.06]' : ''
              } ${
                showAlbum
                  ? 'grid-cols-[32px_minmax(0,4fr)_minmax(0,2.5fr)_84px_40px_56px_32px]'
                  : 'grid-cols-[32px_minmax(0,5fr)_92px_40px_56px_32px]'
              }`}
            >
              {/* Index / Play button */}
              <div className="flex items-center justify-end w-8">
                <button
                  onClick={(e) => {
                    e.stopPropagation();
                    if (isCurrent) togglePlay();
                    else playTrack(track, tracks, idx);
                  }}
                  className="hidden group-hover:flex items-center justify-center text-white"
                  title={isCurrent && isPlaying ? 'Pause' : 'Play'}
                >
                  {isCurrent && isPlaying ? (
                    <Pause className="w-4 h-4 fill-white" />
                  ) : (
                    <Play className="w-4 h-4 fill-white" />
                  )}
                </button>
                <div className="flex group-hover:hidden items-center justify-end text-sm tabular-nums">
                  {isCurrent && isPlaying ? (
                    <EqualizerBars />
                  ) : (
                    <span className={isCurrent ? 'text-[#1DB954] font-semibold' : 'text-[#B3B3B3]'}>
                      {showAlbum ? idx + 1 : track.trackNumber || idx + 1}
                    </span>
                  )}
                </div>
              </div>

              {/* Cover + Title + Artist */}
              <div className="flex items-center gap-3 min-w-0">
                {showCover && <Artwork artworkId={track.artworkId} alt={track.title} className="w-10 h-10" rounded="sm" />}
                <div className="min-w-0">
                  <div
                    onClick={(e) => {
                      e.stopPropagation();
                      playTrack(track, tracks, idx);
                    }}
                    className={`text-[15px] font-medium truncate cursor-pointer hover:underline ${
                      isCurrent ? 'text-[#1DB954]' : 'text-white'
                    }`}
                  >
                    {track.title}
                  </div>
                  <button
                    onClick={(e) => {
                      e.stopPropagation();
                      onNavigate({ page: 'artist', id: track.artistId });
                    }}
                    className="text-xs text-[#B3B3B3] hover:text-white hover:underline truncate block max-w-full text-left"
                  >
                    {track.artistName}
                  </button>
                </div>
              </div>

              {/* Album */}
              {showAlbum && (
                <button
                  onClick={(e) => {
                    e.stopPropagation();
                    onNavigate({ page: 'album', id: track.albumId });
                  }}
                  className="hidden md:block text-sm text-[#B3B3B3] hover:text-white hover:underline truncate text-left"
                >
                  {track.albumTitle}
                </button>
              )}

              {/* Audio format pill */}
              <div className="hidden sm:flex justify-center">
                <span
                  className={`text-[10px] font-semibold px-2 py-0.5 rounded-full tracking-wide ${
                    isHiRes
                      ? 'bg-[#1DB954]/15 text-[#1ED760] border border-[#1DB954]/30'
                      : 'bg-white/10 text-[#B3B3B3]'
                  }`}
                >
                  {badge}
                  {track.bitDepth >= 24 ? ` ${track.bitDepth}b` : track.bitrate > 0 && !isHiRes ? ` ${track.bitrate}k` : ''}
                </span>
              </div>

              {/* Like */}
              <div className="flex justify-center">
                <button
                  onClick={(e) => handleLike(e, track)}
                  className={`transition-all ${
                    isLiked
                      ? 'text-[#1DB954] opacity-100'
                      : 'text-[#B3B3B3] opacity-0 group-hover:opacity-100 hover:text-white'
                  }`}
                  title={isLiked ? 'Remove from Liked Songs' : 'Save to Liked Songs'}
                >
                  <Heart className={`w-4 h-4 ${isLiked ? 'fill-[#1DB954]' : ''}`} />
                </button>
              </div>

              {/* Duration */}
              <span className="text-sm text-[#B3B3B3] text-right tabular-nums">{formatDuration(track.duration)}</span>

              {/* More menu */}
              <div className="relative flex justify-end">
                <button
                  onClick={(e) => {
                    e.stopPropagation();
                    setMenuTrackId(menuTrackId === track.id ? null : track.id);
                  }}
                  className="text-[#B3B3B3] hover:text-white opacity-0 group-hover:opacity-100 focus:opacity-100 p-1"
                  title="More options"
                >
                  <MoreHorizontal className="w-4 h-4" />
                </button>

                {menuTrackId === track.id && (
                  <div
                    onClick={(e) => e.stopPropagation()}
                    className="absolute right-0 top-8 z-50 w-52 bg-[#282828] border border-white/10 rounded-md shadow-2xl py-1 text-sm text-white"
                  >
                    <button
                      onClick={() => {
                        playNext(track);
                        setMenuTrackId(null);
                      }}
                      className="w-full px-3 py-2 text-left hover:bg-white/10 flex items-center gap-2.5"
                    >
                      <Play className="w-4 h-4 text-[#B3B3B3]" />
                      Play next
                    </button>
                    <button
                      onClick={() => {
                        addToQueue(track);
                        setMenuTrackId(null);
                      }}
                      className="w-full px-3 py-2 text-left hover:bg-white/10 flex items-center gap-2.5"
                    >
                      <ListPlus className="w-4 h-4 text-[#B3B3B3]" />
                      Add to queue
                    </button>
                    {playlists.length > 0 && (
                      <>
                        <div className="my-1 border-t border-white/10" />
                        <div className="px-3 py-1 text-[11px] uppercase tracking-wider text-[#B3B3B3]">
                          Add to playlist
                        </div>
                        <div className="max-h-40 overflow-y-auto">
                          {playlists.map((pl) => (
                            <button
                              key={pl.id}
                              onClick={() => {
                                onAddToPlaylist(pl.id, track.id);
                                setMenuTrackId(null);
                              }}
                              className="w-full px-3 py-1.5 text-left hover:bg-white/10 flex items-center gap-2 truncate"
                            >
                              <Plus className="w-3.5 h-3.5 text-[#1DB954] shrink-0" />
                              <span className="truncate">{pl.name}</span>
                            </button>
                          ))}
                        </div>
                      </>
                    )}
                    {onRemoveFromPlaylist && (
                      <>
                        <div className="my-1 border-t border-white/10" />
                        <button
                          onClick={() => {
                            onRemoveFromPlaylist(track.id);
                            setMenuTrackId(null);
                          }}
                          className="w-full px-3 py-2 text-left hover:bg-white/10 text-red-400 flex items-center gap-2.5"
                        >
                          <Trash2 className="w-4 h-4" />
                          Remove from playlist
                        </button>
                      </>
                    )}
                  </div>
                )}
              </div>
            </div>
          );
        })}
      </div>
    </div>
  );
};
