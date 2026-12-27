import React, { useState } from 'react';
import { Heart, Home, Library, Plus, Search, Settings, Shield, Disc3 } from 'lucide-react';
import type { Album, Artist, Playlist, Route } from '../types';
import { Artwork, PlaylistMosaic } from './Artwork';

interface SidebarProps {
  route: Route;
  isAdmin: boolean;
  onNavigate: (r: Route) => void;
  playlists: Playlist[];
  albums: Album[];
  artists: Artist[];
  likedCount: number;
  onCreatePlaylist: () => void;
}

export const Sidebar: React.FC<SidebarProps> = ({
  route,
  isAdmin,
  onNavigate,
  playlists,
  albums,
  artists,
  likedCount,
  onCreatePlaylist,
}) => {
  const [filter, setFilter] = useState<'all' | 'playlists' | 'artists' | 'albums'>('all');

  return (
    <aside className="hidden md:flex flex-col w-[280px] lg:w-[300px] gap-2 shrink-0 h-full overflow-hidden">
      {/* Primary Nav Card */}
      <div className="bg-[#121212] rounded-lg px-3 py-3 space-y-1">
        <div className="flex items-center gap-2.5 px-3 py-2 mb-1">
          <div className="w-7 h-7 rounded-full bg-[#1DB954] flex items-center justify-center shadow-lg shadow-[#1DB954]/20">
            <Disc3 className="w-4 h-4 text-black stroke-[2.5]" />
          </div>
          <span className="font-bold text-lg tracking-tight text-white">Sonora</span>
        </div>

        <button
          onClick={() => onNavigate({ page: 'home' })}
          className={`w-full flex items-center gap-4 px-3 py-2.5 rounded-md font-semibold text-sm transition-colors ${
            route.page === 'home' ? 'text-white bg-white/10' : 'text-[#B3B3B3] hover:text-white'
          }`}
        >
          <Home className="w-5 h-5" />
          Home
        </button>

        <button
          onClick={() => onNavigate({ page: 'search' })}
          className={`w-full flex items-center gap-4 px-3 py-2.5 rounded-md font-semibold text-sm transition-colors ${
            route.page === 'search' ? 'text-white bg-white/10' : 'text-[#B3B3B3] hover:text-white'
          }`}
        >
          <Search className="w-5 h-5" />
          Search
        </button>

        <button
          onClick={() => onNavigate({ page: 'settings' })}
          className={`w-full flex items-center gap-4 px-3 py-2.5 rounded-md font-semibold text-sm transition-colors ${
            route.page === 'settings' ? 'text-white bg-white/10' : 'text-[#B3B3B3] hover:text-white'
          }`}
        >
          <Settings className="w-5 h-5" />
          Account & Quality
        </button>

        {isAdmin && (
          <button
            onClick={() => onNavigate({ page: 'admin' })}
            className={`w-full flex items-center gap-4 px-3 py-2.5 rounded-md font-semibold text-sm transition-colors ${
              route.page === 'admin' ? 'text-white bg-white/10' : 'text-[#B3B3B3] hover:text-white'
            }`}
          >
            <Shield className="w-5 h-5" />
            Admin & Users
          </button>
        )}
      </div>

      {/* Your Library Card */}
      <div className="bg-[#121212] rounded-lg flex-1 flex flex-col min-h-0 overflow-hidden">
        <div className="flex items-center justify-between px-4 pt-3 pb-2">
          <div className="flex items-center gap-2.5 text-[#B3B3B3] font-semibold text-sm">
            <Library className="w-5 h-5" />
            <span>Your Library</span>
          </div>
          <button
            onClick={onCreatePlaylist}
            className="p-1.5 rounded-full text-[#B3B3B3] hover:text-white hover:bg-white/10 transition-colors"
            title="Create playlist"
          >
            <Plus className="w-5 h-5" />
          </button>
        </div>

        {/* Filter Pills */}
        <div className="flex items-center gap-1.5 px-3 pb-2.5 overflow-x-auto no-scrollbar">
          {(['all', 'playlists', 'artists', 'albums'] as const).map((tab) => (
            <button
              key={tab}
              onClick={() => setFilter(tab)}
              className={`px-3 py-1 rounded-full text-xs font-medium capitalize transition-colors shrink-0 ${
                filter === tab
                  ? 'bg-white text-black'
                  : 'bg-[#232323] text-white hover:bg-[#2E2E2E]'
              }`}
            >
              {tab}
            </button>
          ))}
        </div>

        {/* Library Scroll List */}
        <div className="flex-1 overflow-y-auto px-2 pb-3 space-y-0.5">
          {/* Liked Songs pinned item */}
          {(filter === 'all' || filter === 'playlists') && (
            <button
              onClick={() => onNavigate({ page: 'likes' })}
              className={`w-full flex items-center gap-3 p-2 rounded-md text-left transition-colors ${
                route.page === 'likes' ? 'bg-white/15' : 'hover:bg-white/[0.07]'
              }`}
            >
              <div className="w-12 h-12 rounded-md bg-gradient-to-br from-[#450af5] via-[#6b46e5] to-[#c4efd9] flex items-center justify-center shrink-0 shadow">
                <Heart className="w-5 h-5 text-white fill-white" />
              </div>
              <div className="min-w-0">
                <div className="text-sm font-semibold text-white truncate">Liked Songs</div>
                <div className="text-xs text-[#B3B3B3] truncate">Playlist • {likedCount} songs</div>
              </div>
            </button>
          )}

          {/* User Playlists */}
          {(filter === 'all' || filter === 'playlists') &&
            playlists.map((pl) => (
              <button
                key={pl.id}
                onClick={() => onNavigate({ page: 'playlist', id: pl.id })}
                className={`w-full flex items-center gap-3 p-2 rounded-md text-left transition-colors ${
                  route.page === 'playlist' && route.id === pl.id ? 'bg-white/15' : 'hover:bg-white/[0.07]'
                }`}
              >
                <div className="w-12 h-12 shrink-0">
                  <PlaylistMosaic artIds={pl.coverArtIds || []} />
                </div>
                <div className="min-w-0">
                  <div className="text-sm font-medium text-white truncate">{pl.name}</div>
                  <div className="text-xs text-[#B3B3B3] truncate">Playlist • {pl.trackCount} songs</div>
                </div>
              </button>
            ))}

          {/* Artists */}
          {(filter === 'all' || filter === 'artists') &&
            artists.slice(0, filter === 'artists' ? 100 : 12).map((ar) => (
              <button
                key={ar.id}
                onClick={() => onNavigate({ page: 'artist', id: ar.id })}
                className={`w-full flex items-center gap-3 p-2 rounded-md text-left transition-colors ${
                  route.page === 'artist' && route.id === ar.id ? 'bg-white/15' : 'hover:bg-white/[0.07]'
                }`}
              >
                <Artwork artworkId={ar.artworkId} alt={ar.name} className="w-12 h-12" rounded="full" kind="artist" />
                <div className="min-w-0">
                  <div className="text-sm font-medium text-white truncate">{ar.name}</div>
                  <div className="text-xs text-[#B3B3B3] truncate">Artist • {ar.albumCount} albums</div>
                </div>
              </button>
            ))}

          {/* Albums */}
          {(filter === 'all' || filter === 'albums') &&
            albums.slice(0, filter === 'albums' ? 100 : 16).map((al) => (
              <button
                key={al.id}
                onClick={() => onNavigate({ page: 'album', id: al.id })}
                className={`w-full flex items-center gap-3 p-2 rounded-md text-left transition-colors ${
                  route.page === 'album' && route.id === al.id ? 'bg-white/15' : 'hover:bg-white/[0.07]'
                }`}
              >
                <Artwork artworkId={al.artworkId} alt={al.title} className="w-12 h-12" rounded="md" />
                <div className="min-w-0">
                  <div className="text-sm font-medium text-white truncate">{al.title}</div>
                  <div className="text-xs text-[#B3B3B3] truncate">Album • {al.artistName}</div>
                </div>
              </button>
            ))}
        </div>
      </div>
    </aside>
  );
};
