import React, { createContext, useCallback, useContext, useEffect, useRef, useState } from 'react';
import { api, artworkUrl, ensureStreamToken, streamUrl } from '../api';
import type { RepeatMode, StreamFormat, StreamQuality, Track } from '../types';

interface PlayerContextValue {
  currentTrack: Track | null;
  queue: Track[];
  queueIndex: number;
  isPlaying: boolean;
  currentTime: number;
  duration: number;
  volume: number;
  muted: boolean;
  shuffle: boolean;
  repeat: RepeatMode;
  quality: StreamQuality;
  streamFormat: StreamFormat;
  rightPanel: 'closed' | 'queue' | 'nowPlaying';
  playTrack: (track: Track, list?: Track[], index?: number) => void;
  togglePlay: () => void;
  next: () => void;
  prev: () => void;
  seek: (seconds: number) => void;
  setVolume: (v: number) => void;
  toggleMute: () => void;
  toggleShuffle: () => void;
  cycleRepeat: () => void;
  addToQueue: (track: Track) => void;
  playNext: (track: Track) => void;
  jumpToQueueIndex: (idx: number) => void;
  removeFromQueue: (idx: number) => void;
  setQuality: (q: StreamQuality) => void;
  setStreamFormat: (f: StreamFormat) => void;
  setRightPanel: (p: 'closed' | 'queue' | 'nowPlaying') => void;
  toggleLikeTrack: (trackId: string) => Promise<boolean>;
}

const PlayerContext = createContext<PlayerContextValue | null>(null);

export const PlayerProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const audioRef = useRef<HTMLAudioElement | null>(null);
  const [queue, setQueue] = useState<Track[]>([]);
  const [queueIndex, setQueueIndex] = useState(-1);
  const [isPlaying, setIsPlaying] = useState(false);
  const [currentTime, setCurrentTime] = useState(0);
  const [duration, setDuration] = useState(0);
  const [volume, setVolumeState] = useState<number>(() => {
    const saved = localStorage.getItem('sonora_volume');
    return saved ? Math.min(1, Math.max(0, parseFloat(saved))) : 0.85;
  });
  const [muted, setMuted] = useState(false);
  const [shuffle, setShuffle] = useState(false);
  const [repeat, setRepeat] = useState<RepeatMode>('off');
  const [quality, setQualityState] = useState<StreamQuality>(
    () => (localStorage.getItem('sonora_quality') as StreamQuality) || 'original'
  );
  const [streamFormat, setStreamFormatState] = useState<StreamFormat>(
    () => (localStorage.getItem('sonora_format') as StreamFormat) || 'mp3'
  );
  const [rightPanel, setRightPanel] = useState<'closed' | 'queue' | 'nowPlaying'>('closed');

  // Tracks offset when seeking inside a live-transcoded stream
  const seekOffsetRef = useRef(0);
  const scrobbledTrackIdRef = useRef<string | null>(null);

  const currentTrack = queueIndex >= 0 && queueIndex < queue.length ? queue[queueIndex] : null;

  const isTranscodedStream = useCallback(
    (track: Track | null) => {
      if (!track) return false;
      if (quality !== 'original') return true;
      const nativeFormats = new Set(['mp3', 'flac', 'ogg', 'oga', 'opus', 'wav', 'weba', 'aac']);
      if (track.format === 'm4a' || track.format === 'm4b') {
        return track.codec !== 'aac' && track.codec !== 'mp3' && track.codec !== '';
      }
      return !nativeFormats.has(track.format);
    },
    [quality]
  );

  // Initialize hidden Audio element
  useEffect(() => {
    const audio = new Audio();
    audio.preload = 'auto';
    audio.volume = volume;
    audioRef.current = audio;

    return () => {
      audio.pause();
      audio.src = '';
    };
  }, []);

  const loadAndPlay = useCallback(
    (track: Track, offset = 0, autoPlay = true) => {
      const audio = audioRef.current;
      if (!audio) return;
      seekOffsetRef.current = offset;
      scrobbledTrackIdRef.current = null;
      setDuration(track.duration || 0);
      setCurrentTime(offset);
      ensureStreamToken()
        .then((st) => {
          if (audioRef.current !== audio) return;
          audio.src = streamUrl(track.id, quality, streamFormat, offset, st);
          audio.load();
          if (autoPlay) {
            audio
              .play()
              .then(() => setIsPlaying(true))
              .catch(() => setIsPlaying(false));
          }
        })
        .catch(() => setIsPlaying(false));
    },
    [quality, streamFormat]
  );

  const next = useCallback(() => {
    if (queue.length === 0) return;
    if (repeat === 'one' && currentTrack) {
      loadAndPlay(currentTrack, 0, true);
      return;
    }
    let nextIdx = queueIndex + 1;
    if (shuffle && queue.length > 1) {
      do {
        nextIdx = Math.floor(Math.random() * queue.length);
      } while (nextIdx === queueIndex);
    } else if (nextIdx >= queue.length) {
      if (repeat === 'all') {
        nextIdx = 0;
      } else {
        setIsPlaying(false);
        return;
      }
    }
    setQueueIndex(nextIdx);
    loadAndPlay(queue[nextIdx], 0, true);
  }, [queue, queueIndex, repeat, shuffle, currentTrack, loadAndPlay]);

  const prev = useCallback(() => {
    const audio = audioRef.current;
    if (!currentTrack || !audio) return;
    if (currentTime > 3) {
      if (isTranscodedStream(currentTrack)) {
        loadAndPlay(currentTrack, 0, isPlaying);
      } else {
        audio.currentTime = 0;
        setCurrentTime(0);
      }
      return;
    }
    const prevIdx = queueIndex > 0 ? queueIndex - 1 : repeat === 'all' ? queue.length - 1 : 0;
    setQueueIndex(prevIdx);
    loadAndPlay(queue[prevIdx], 0, true);
  }, [currentTrack, currentTime, isPlaying, isTranscodedStream, loadAndPlay, queue, queueIndex, repeat]);

  // Wire audio DOM events
  useEffect(() => {
    const audio = audioRef.current;
    if (!audio) return;

    const onTimeUpdate = () => {
      const t = seekOffsetRef.current + (audio.currentTime || 0);
      setCurrentTime(t);
      if (currentTrack && scrobbledTrackIdRef.current !== currentTrack.id) {
        const threshold = Math.min(30, (currentTrack.duration || 60) * 0.4);
        if (t >= threshold) {
          scrobbledTrackIdRef.current = currentTrack.id;
          api.recordPlay(currentTrack.id).catch(() => {});
        }
      }
    };
    const onLoadedMetadata = () => {
      if (isFinite(audio.duration) && audio.duration > 0 && seekOffsetRef.current === 0) {
        setDuration(audio.duration);
      }
    };
    const onPlay = () => setIsPlaying(true);
    const onPause = () => setIsPlaying(false);
    const onEnded = () => next();

    audio.addEventListener('timeupdate', onTimeUpdate);
    audio.addEventListener('loadedmetadata', onLoadedMetadata);
    audio.addEventListener('play', onPlay);
    audio.addEventListener('pause', onPause);
    audio.addEventListener('ended', onEnded);

    return () => {
      audio.removeEventListener('timeupdate', onTimeUpdate);
      audio.removeEventListener('loadedmetadata', onLoadedMetadata);
      audio.removeEventListener('play', onPlay);
      audio.removeEventListener('pause', onPause);
      audio.removeEventListener('ended', onEnded);
    };
  }, [currentTrack, next]);

  // Browser MediaSession integration (OS media keys + lockscreen artwork)
  useEffect(() => {
    if (!('mediaSession' in navigator) || !currentTrack) return;
    const art = artworkUrl(currentTrack.artworkId);
    navigator.mediaSession.metadata = new MediaMetadata({
      title: currentTrack.title,
      artist: currentTrack.artistName,
      album: currentTrack.albumTitle,
      artwork: art ? [{ src: art, sizes: '512x512', type: 'image/jpeg' }] : [],
    });
    navigator.mediaSession.setActionHandler('play', () => audioRef.current?.play());
    navigator.mediaSession.setActionHandler('pause', () => audioRef.current?.pause());
    navigator.mediaSession.setActionHandler('nexttrack', next);
    navigator.mediaSession.setActionHandler('previoustrack', prev);
  }, [currentTrack, next, prev]);

  // Keyboard shortcuts (Space to play/pause, M to mute)
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const tag = (e.target as HTMLElement)?.tagName;
      if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT') return;
      if (e.code === 'Space') {
        e.preventDefault();
        const audio = audioRef.current;
        if (!audio || !currentTrack) return;
        if (audio.paused) audio.play().catch(() => {});
        else audio.pause();
      } else if (e.key === 'm' || e.key === 'M') {
        setMuted((prevM) => {
          const nextM = !prevM;
          if (audioRef.current) audioRef.current.muted = nextM;
          return nextM;
        });
      }
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [currentTrack]);

  const playTrack = useCallback(
    (track: Track, list?: Track[], index?: number) => {
      if (list && list.length > 0) {
        const idx = index !== undefined ? index : Math.max(0, list.findIndex((t) => t.id === track.id));
        setQueue(list);
        setQueueIndex(idx);
        loadAndPlay(list[idx] || track, 0, true);
      } else {
        setQueue([track]);
        setQueueIndex(0);
        loadAndPlay(track, 0, true);
      }
    },
    [loadAndPlay]
  );

  const togglePlay = useCallback(() => {
    const audio = audioRef.current;
    if (!audio || !currentTrack) return;
    if (audio.paused) {
      audio.play().catch(() => {});
    } else {
      audio.pause();
    }
  }, [currentTrack]);

  const seek = useCallback(
    (seconds: number) => {
      const audio = audioRef.current;
      if (!audio || !currentTrack) return;
      const clamped = Math.max(0, Math.min(seconds, duration || currentTrack.duration || 0));
      if (isTranscodedStream(currentTrack)) {
        loadAndPlay(currentTrack, clamped, isPlaying);
      } else {
        audio.currentTime = clamped;
        setCurrentTime(clamped);
      }
    },
    [currentTrack, duration, isPlaying, isTranscodedStream, loadAndPlay]
  );

  const setVolume = useCallback((v: number) => {
    const clamped = Math.min(1, Math.max(0, v));
    setVolumeState(clamped);
    localStorage.setItem('sonora_volume', String(clamped));
    if (audioRef.current) {
      audioRef.current.volume = clamped;
      if (clamped > 0 && audioRef.current.muted) {
        audioRef.current.muted = false;
        setMuted(false);
      }
    }
  }, []);

  const toggleMute = useCallback(() => {
    setMuted((m) => {
      const nextM = !m;
      if (audioRef.current) audioRef.current.muted = nextM;
      return nextM;
    });
  }, []);

  const toggleShuffle = useCallback(() => setShuffle((s) => !s), []);

  const cycleRepeat = useCallback(() => {
    setRepeat((r) => (r === 'off' ? 'all' : r === 'all' ? 'one' : 'off'));
  }, []);

  const addToQueue = useCallback((track: Track) => {
    setQueue((prevQ) => {
      if (prevQ.length === 0) {
        setQueueIndex(0);
        loadAndPlay(track, 0, true);
        return [track];
      }
      return [...prevQ, track];
    });
  }, [loadAndPlay]);

  const playNext = useCallback((track: Track) => {
    setQueue((prevQ) => {
      if (prevQ.length === 0) {
        setQueueIndex(0);
        loadAndPlay(track, 0, true);
        return [track];
      }
      const copy = [...prevQ];
      copy.splice(queueIndex + 1, 0, track);
      return copy;
    });
  }, [queueIndex, loadAndPlay]);

  const jumpToQueueIndex = useCallback(
    (idx: number) => {
      if (idx < 0 || idx >= queue.length) return;
      setQueueIndex(idx);
      loadAndPlay(queue[idx], 0, true);
    },
    [queue, loadAndPlay]
  );

  const removeFromQueue = useCallback((idx: number) => {
    setQueue((prevQ) => {
      if (idx < 0 || idx >= prevQ.length || idx === queueIndex) return prevQ;
      const copy = [...prevQ];
      copy.splice(idx, 1);
      if (idx < queueIndex) {
        setQueueIndex((qi) => qi - 1);
      }
      return copy;
    });
  }, [queueIndex]);

  const setQuality = useCallback((q: StreamQuality) => {
    setQualityState(q);
    localStorage.setItem('sonora_quality', q);
  }, []);

  const setStreamFormat = useCallback((f: StreamFormat) => {
    setStreamFormatState(f);
    localStorage.setItem('sonora_format', f);
  }, []);

  const toggleLikeTrack = useCallback(async (trackId: string) => {
    const res = await api.toggleLike(trackId);
    setQueue((prevQ) => prevQ.map((t) => (t.id === trackId ? { ...t, liked: res.liked } : t)));
    window.dispatchEvent(new CustomEvent('sonora:like-changed', { detail: { trackId, liked: res.liked } }));
    return res.liked;
  }, []);

  return (
    <PlayerContext.Provider
      value={{
        currentTrack,
        queue,
        queueIndex,
        isPlaying,
        currentTime,
        duration,
        volume,
        muted,
        shuffle,
        repeat,
        quality,
        streamFormat,
        rightPanel,
        playTrack,
        togglePlay,
        next,
        prev,
        seek,
        setVolume,
        toggleMute,
        toggleShuffle,
        cycleRepeat,
        addToQueue,
        playNext,
        jumpToQueueIndex,
        removeFromQueue,
        setQuality,
        setStreamFormat,
        setRightPanel,
        toggleLikeTrack,
      }}
    >
      {children}
    </PlayerContext.Provider>
  );
};

export function usePlayer(): PlayerContextValue {
  const ctx = useContext(PlayerContext);
  if (!ctx) throw new Error('usePlayer must be used within PlayerProvider');
  return ctx;
}
