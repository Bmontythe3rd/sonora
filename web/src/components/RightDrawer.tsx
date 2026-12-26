import React from 'react';
import { X, Disc3, Trash2 } from 'lucide-react';
import { usePlayer } from '../context/PlayerContext';
import type { Route } from '../types';
import { Artwork, EqualizerBars } from './Artwork';

export const RightDrawer: React.FC<{ onNavigate: (r: Route) => void }> = ({ onNavigate }) => {
  const {
    currentTrack,
    queue,
    queueIndex,
    isPlaying,
    rightPanel,
    setRightPanel,
    jumpToQueueIndex,
    removeFromQueue,
    quality,
    streamFormat,
  } = usePlayer();

  if (rightPanel === 'closed') return null;

  const upcoming = queue.slice(queueIndex + 1);

  return (
    <aside className="hidden xl:flex flex-col w-[320px] bg-[#121212] rounded-lg shrink-0 overflow-hidden">
      <div className="flex items-center justify-between px-4 py-3.5 border-b border-white/[0.07]">
        <div className="flex items-center gap-3 text-sm font-bold">
          <button
            onClick={() => setRightPanel('nowPlaying')}
            className={rightPanel === 'nowPlaying' ? 'text-white' : 'text-[#B3B3B3] hover:text-white'}
          >
            Now Playing
          </button>
          <button
            onClick={() => setRightPanel('queue')}
            className={rightPanel === 'queue' ? 'text-white' : 'text-[#B3B3B3] hover:text-white'}
          >
            Queue
          </button>
        </div>
        <button
          onClick={() => setRightPanel('closed')}
          className="text-[#B3B3B3] hover:text-white p-1 rounded-full hover:bg-white/10"
        >
          <X className="w-4 h-4" />
        </button>
      </div>

      <div className="flex-1 overflow-y-auto p-4">
        {rightPanel === 'nowPlaying' ? (
          currentTrack ? (
            <div className="space-y-4">
              <Artwork
                artworkId={currentTrack.artworkId}
                alt={currentTrack.title}
                className="w-full aspect-square shadow-2xl"
                rounded="lg"
              />
              <div>
                <button
                  onClick={() => onNavigate({ page: 'album', id: currentTrack.albumId })}
                  className="text-xl font-bold text-white hover:underline text-left block"
                >
                  {currentTrack.title}
                </button>
                <button
                  onClick={() => onNavigate({ page: 'artist', id: currentTrack.artistId })}
                  className="text-sm text-[#B3B3B3] hover:text-white hover:underline text-left block mt-0.5"
                >
                  {currentTrack.artistName}
                </button>
              </div>

              {/* Technical Audio Info Card */}
              <div className="bg-[#1c1c1c] rounded-lg p-3.5 space-y-1.5 text-xs">
                <div className="font-semibold text-white flex items-center gap-2">
                  <Disc3 className="w-3.5 h-3.5 text-[#1DB954]" />
                  Audio Stream Info
                </div>
                <div className="text-[#B3B3B3] flex justify-between">
                  <span>Source</span>
                  <span className="text-white uppercase font-medium">
                    {currentTrack.format}
                    {currentTrack.bitDepth ? ` • ${currentTrack.bitDepth}-bit` : ''}
                    {currentTrack.sampleRate ? ` • ${(currentTrack.sampleRate / 1000).toFixed(1)} kHz` : ''}
                  </span>
                </div>
                <div className="text-[#B3B3B3] flex justify-between">
                  <span>Playback</span>
                  <span className="text-[#1ED760] font-medium">
                    {quality === 'original' ? 'Direct / Lossless' : `Transcoded ${quality}k ${streamFormat.toUpperCase()}`}
                  </span>
                </div>
                {currentTrack.bitrate > 0 && (
                  <div className="text-[#B3B3B3] flex justify-between">
                    <span>Source Bitrate</span>
                    <span className="text-white">{currentTrack.bitrate} kbps</span>
                  </div>
                )}
              </div>

              {/* Lyrics Card if available */}
              {currentTrack.lyrics && (
                <div
                  className="rounded-lg p-4 text-sm leading-relaxed whitespace-pre-line text-white/90 font-medium"
                  style={{
                    background: `linear-gradient(160deg, ${currentTrack.dominantColor || '#1DB954'}66, #181818)`,
                  }}
                >
                  <div className="text-xs uppercase tracking-wider text-white/60 mb-2 font-bold">Lyrics</div>
                  {currentTrack.lyrics.replace(/\[\d+:\d+(?:\.\d+)?\]/g, '').trim()}
                </div>
              )}
            </div>
          ) : (
            <p className="text-sm text-[#B3B3B3] text-center py-12">Nothing playing yet.</p>
          )
        ) : (
          <div className="space-y-4">
            {currentTrack && (
              <div>
                <div className="text-xs font-bold uppercase tracking-wider text-[#B3B3B3] mb-2">Now Playing</div>
                <div className="flex items-center gap-3 p-2 rounded-md bg-white/[0.06]">
                  <Artwork artworkId={currentTrack.artworkId} alt={currentTrack.title} className="w-10 h-10" rounded="sm" />
                  <div className="min-w-0 flex-1">
                    <div className="text-sm font-medium text-[#1DB954] truncate">{currentTrack.title}</div>
                    <div className="text-xs text-[#B3B3B3] truncate">{currentTrack.artistName}</div>
                  </div>
                  {isPlaying && <EqualizerBars />}
                </div>
              </div>
            )}

            <div>
              <div className="text-xs font-bold uppercase tracking-wider text-[#B3B3B3] mb-2">
                Next Up ({upcoming.length})
              </div>
              {upcoming.length === 0 ? (
                <p className="text-xs text-[#727272] py-4">Queue is empty.</p>
              ) : (
                <div className="space-y-1">
                  {upcoming.map((t, i) => {
                    const actualIdx = queueIndex + 1 + i;
                    return (
                      <div
                        key={`${t.id}-${actualIdx}`}
                        onClick={() => jumpToQueueIndex(actualIdx)}
                        className="group flex items-center gap-3 p-2 rounded-md hover:bg-white/10 cursor-pointer"
                      >
                        <Artwork artworkId={t.artworkId} alt={t.title} className="w-10 h-10" rounded="sm" />
                        <div className="min-w-0 flex-1">
                          <div className="text-sm text-white truncate">{t.title}</div>
                          <div className="text-xs text-[#B3B3B3] truncate">{t.artistName}</div>
                        </div>
                        <button
                          onClick={(e) => {
                            e.stopPropagation();
                            removeFromQueue(actualIdx);
                          }}
                          className="opacity-0 group-hover:opacity-100 text-[#B3B3B3] hover:text-red-400 p-1"
                        >
                          <Trash2 className="w-3.5 h-3.5" />
                        </button>
                      </div>
                    );
                  })}
                </div>
              )}
            </div>
          </div>
        )}
      </div>
    </aside>
  );
};
