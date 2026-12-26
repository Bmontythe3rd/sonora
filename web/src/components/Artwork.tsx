import React, { useState } from 'react';
import { Disc3, Music, User as UserIcon } from 'lucide-react';
import { artworkUrl } from '../api';

interface ArtworkProps {
  artworkId?: string;
  alt: string;
  className?: string;
  rounded?: 'sm' | 'md' | 'lg' | 'full';
  kind?: 'album' | 'artist' | 'track';
}

export const Artwork: React.FC<ArtworkProps> = ({
  artworkId,
  alt,
  className = 'w-full h-full',
  rounded = 'md',
  kind = 'album',
}) => {
  const [failed, setFailed] = useState(false);
  const url = artworkUrl(artworkId);
  const radius =
    rounded === 'full'
      ? 'rounded-full'
      : rounded === 'lg'
        ? 'rounded-lg'
        : rounded === 'sm'
          ? 'rounded'
          : 'rounded-md';

  if (!url || failed) {
    return (
      <div
        className={`${className} ${radius} bg-gradient-to-br from-[#2a2a2a] to-[#161616] flex items-center justify-center text-[#727272] shrink-0 overflow-hidden`}
      >
        {kind === 'artist' ? (
          <UserIcon className="w-1/2 h-1/2 opacity-60" />
        ) : kind === 'album' ? (
          <Disc3 className="w-1/2 h-1/2 opacity-55" />
        ) : (
          <Music className="w-1/2 h-1/2 opacity-55" />
        )}
      </div>
    );
  }

  return (
    <img
      src={url}
      alt={alt}
      loading="lazy"
      onError={() => setFailed(true)}
      className={`${className} ${radius} object-cover shrink-0 bg-[#282828]`}
    />
  );
};

export const PlaylistMosaic: React.FC<{ artIds: string[]; className?: string }> = ({
  artIds,
  className = 'w-full h-full',
}) => {
  const unique = artIds.filter(Boolean).slice(0, 4);
  if (unique.length === 0) {
    return (
      <div
        className={`${className} rounded-md bg-gradient-to-br from-[#2a2a2a] to-[#1a1a1a] flex items-center justify-center text-[#727272]`}
      >
        <Music className="w-1/2 h-1/2 opacity-60" />
      </div>
    );
  }
  if (unique.length < 4) {
    return <Artwork artworkId={unique[0]} alt="Playlist cover" className={className} />;
  }
  return (
    <div className={`${className} rounded-md overflow-hidden grid grid-cols-2 grid-rows-2 bg-[#181818]`}>
      {unique.map((id, i) => (
        <img
          key={`${id}-${i}`}
          src={artworkUrl(id) || ''}
          alt=""
          loading="lazy"
          className="w-full h-full object-cover"
        />
      ))}
    </div>
  );
};

export const EqualizerBars: React.FC = () => (
  <div className="flex items-end gap-[2px] h-3.5 w-3.5 justify-center">
    <span className="w-[3px] bg-[#1DB954] rounded-full eq-bar-1" />
    <span className="w-[3px] bg-[#1DB954] rounded-full eq-bar-2" />
    <span className="w-[3px] bg-[#1DB954] rounded-full eq-bar-3" />
  </div>
);
