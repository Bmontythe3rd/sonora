import React from 'react';
import {
  Heart,
  ListMusic,
  Mic2,
  Pause,
  Play,
  Repeat,
  Repeat1,
  Shuffle,
  SkipBack,
  SkipForward,
  Volume1,
  Volume2,
  VolumeX,
} from 'lucide-react';
import { formatDuration } from '../api';
import { usePlayer } from '../context/PlayerContext';
import type { Route } from '../types';
import { Artwork } from './Artwork';

export const PlayerBar: React.FC<{ onNavigate: (r: Route) => void }> = ({ onNavigate }) => {
  const {
    currentTrack,
    isPlaying,
    currentTime,
    duration,
    volume,
    muted,
    shuffle,
    repeat,
    quality,
    rightPanel,
    togglePlay,
    next,
    prev,
    seek,
    setVolume,
    toggleMute,
    toggleShuffle,
    cycleRepeat,
    setRightPanel,
    toggleLikeTrack,
  } = usePlayer();

  const progressPct = duration > 0 ? Math.min(100, (currentTime / duration) * 100) : 0;
  const volPct = (muted ? 0 : volume) * 100;

  return (
    <footer className="h-[84px] bg-black px-4 flex items-center justify-between gap-4 border-t border-white/[0.06] shrink-0">
      {/* Left: Active Track */}
      <div className="flex items-center gap-3.5 w-[30%] min-w-[180px]">
        {currentTrack ? (
          <>
            <button
              onClick={() => setRightPanel(rightPanel === 'nowPlaying' ? 'closed' : 'nowPlaying')}
              className="shrink-0 hover:scale-[1.03] transition-transform"
              title="Toggle Now Playing view"
            >
              <Artwork artworkId={currentTrack.artworkId} alt={currentTrack.title} className="w-14 h-14 shadow-lg" />
            </button>
            <div className="min-w-0">
              <button
                onClick={() => onNavigate({ page: 'album', id: currentTrack.albumId })}
                className="text-sm font-medium text-white hover:underline truncate block max-w-full text-left"
              >
                {currentTrack.title}
              </button>
              <button
                onClick={() => onNavigate({ page: 'artist', id: currentTrack.artistId })}
                className="text-xs text-[#B3B3B3] hover:text-white hover:underline truncate block max-w-full text-left"
              >
                {currentTrack.artistName}
              </button>
            </div>
            <button
              onClick={() => toggleLikeTrack(currentTrack.id)}
              className={`ml-1 transition-colors shrink-0 ${
                currentTrack.liked ? 'text-[#1DB954]' : 'text-[#B3B3B3] hover:text-white'
              }`}
              title={currentTrack.liked ? 'Unlike' : 'Like'}
            >
              <Heart className={`w-4 h-4 ${currentTrack.liked ? 'fill-[#1DB954]' : ''}`} />
            </button>
          </>
        ) : (
          <div className="text-xs text-[#727272] pl-1">Select a track to start listening</div>
        )}
      </div>

      {/* Center: Transport + Seekbar */}
      <div className="flex flex-col items-center max-w-[600px] w-[42%] gap-1.5">
        <div className="flex items-center gap-5">
          <button
            onClick={toggleShuffle}
            className={`transition-colors relative ${
              shuffle ? 'text-[#1DB954]' : 'text-[#B3B3B3] hover:text-white'
            }`}
            title="Shuffle"
          >
            <Shuffle className="w-4 h-4" />
            {shuffle && <span className="w-1 h-1 rounded-full bg-[#1DB954] absolute -bottom-1.5 left-1/2 -translate-x-1/2" />}
          </button>

          <button onClick={prev} className="text-[#B3B3B3] hover:text-white transition-colors" title="Previous">
            <SkipBack className="w-5 h-5 fill-current" />
          </button>

          <button
            onClick={togglePlay}
            disabled={!currentTrack}
            className="w-9 h-9 rounded-full bg-white text-black flex items-center justify-center hover:scale-105 active:scale-95 transition-transform disabled:opacity-40"
            title={isPlaying ? 'Pause' : 'Play'}
          >
            {isPlaying ? <Pause className="w-4 h-4 fill-black" /> : <Play className="w-4 h-4 fill-black ml-0.5" />}
          </button>

          <button onClick={next} className="text-[#B3B3B3] hover:text-white transition-colors" title="Next">
            <SkipForward className="w-5 h-5 fill-current" />
          </button>

          <button
            onClick={cycleRepeat}
            className={`transition-colors relative ${
              repeat !== 'off' ? 'text-[#1DB954]' : 'text-[#B3B3B3] hover:text-white'
            }`}
            title={`Repeat: ${repeat}`}
          >
            {repeat === 'one' ? <Repeat1 className="w-4 h-4" /> : <Repeat className="w-4 h-4" />}
            {repeat !== 'off' && (
              <span className="w-1 h-1 rounded-full bg-[#1DB954] absolute -bottom-1.5 left-1/2 -translate-x-1/2" />
            )}
          </button>
        </div>

        {/* Scrubber */}
        <div className="w-full flex items-center gap-2.5 group">
          <span className="text-[11px] text-[#B3B3B3] tabular-nums w-9 text-right">
            {formatDuration(currentTime)}
          </span>
          <div className="relative flex-1 h-3 flex items-center">
            <div className="w-full h-1 rounded-full bg-white/20 overflow-hidden">
              <div
                className="h-full bg-white group-hover:bg-[#1DB954] transition-colors rounded-full"
                style={{ width: `${progressPct}%` }}
              />
            </div>
            <input
              type="range"
              min={0}
              max={duration || 1}
              step={0.5}
              value={currentTime}
              disabled={!currentTrack}
              onChange={(e) => seek(parseFloat(e.target.value))}
              className="sonora-range absolute inset-0 w-full h-full"
              aria-label="Seek"
            />
          </div>
          <span className="text-[11px] text-[#B3B3B3] tabular-nums w-9">{formatDuration(duration)}</span>
        </div>
      </div>

      {/* Right: Quality, Lyrics/Now Playing, Queue, Volume */}
      <div className="hidden sm:flex items-center justify-end gap-3 w-[28%] min-w-[180px]">
        {currentTrack && (
          <button
            onClick={() => onNavigate({ page: 'settings' })}
            className="hidden lg:inline-flex items-center text-[10px] font-semibold uppercase tracking-wider px-2 py-0.5 rounded bg-white/10 text-[#B3B3B3] hover:text-white transition-colors"
            title="Streaming quality settings"
          >
            {quality === 'original' ? currentTrack.format.toUpperCase() : `${quality}K`}
          </button>
        )}

        <button
          onClick={() => setRightPanel(rightPanel === 'nowPlaying' ? 'closed' : 'nowPlaying')}
          className={`p-1.5 transition-colors ${
            rightPanel === 'nowPlaying' ? 'text-[#1DB954]' : 'text-[#B3B3B3] hover:text-white'
          }`}
          title="Now Playing & Lyrics"
        >
          <Mic2 className="w-4 h-4" />
        </button>

        <button
          onClick={() => setRightPanel(rightPanel === 'queue' ? 'closed' : 'queue')}
          className={`p-1.5 transition-colors ${
            rightPanel === 'queue' ? 'text-[#1DB954]' : 'text-[#B3B3B3] hover:text-white'
          }`}
          title="Queue"
        >
          <ListMusic className="w-4 h-4" />
        </button>

        <div className="flex items-center gap-2 group w-28">
          <button onClick={toggleMute} className="text-[#B3B3B3] hover:text-white" title={muted ? 'Unmute' : 'Mute'}>
            {muted || volume === 0 ? (
              <VolumeX className="w-4 h-4" />
            ) : volume < 0.5 ? (
              <Volume1 className="w-4 h-4" />
            ) : (
              <Volume2 className="w-4 h-4" />
            )}
          </button>
          <div className="relative flex-1 h-3 flex items-center">
            <div className="w-full h-1 rounded-full bg-white/20 overflow-hidden">
              <div
                className="h-full bg-white group-hover:bg-[#1DB954] transition-colors rounded-full"
                style={{ width: `${volPct}%` }}
              />
            </div>
            <input
              type="range"
              min={0}
              max={1}
              step={0.01}
              value={muted ? 0 : volume}
              onChange={(e) => setVolume(parseFloat(e.target.value))}
              className="sonora-range absolute inset-0 w-full h-full"
              aria-label="Volume"
            />
          </div>
        </div>
      </div>
    </footer>
  );
};
