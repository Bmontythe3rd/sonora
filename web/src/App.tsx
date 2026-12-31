import React, { useCallback, useEffect, useState } from 'react';
import { ChevronLeft, ChevronRight, Home, LogOut, Search, Settings, Shield, Heart } from 'lucide-react';
import { api, getToken, setToken } from './api';
import { CreatePlaylistModal } from './components/CreatePlaylistModal';
import { PlayerBar } from './components/PlayerBar';
import { RightDrawer } from './components/RightDrawer';
import { Sidebar } from './components/Sidebar';
import { PlayerProvider, usePlayer } from './context/PlayerContext';
import type { Album, Artist, HomeData, Playlist, Route, User } from './types';
import { AdminView } from './views/AdminView';
import { AuthView } from './views/AuthView';
import { AlbumView, ArtistView, GenreView, LikesView, PlaylistView } from './views/DetailViews';
import { HomeView } from './views/HomeView';
import { SearchView } from './views/SearchView';
import { SettingsView } from './views/SettingsView';

const Shell: React.FC<{ user: User; onUserUpdated: (u: User) => void; onLogout: () => void }> = ({
  user,
  onUserUpdated,
  onLogout,
}) => {
  const { playTrack } = usePlayer();
  const [history, setHistory] = useState<Route[]>([{ page: 'home' }]);
  const [historyIdx, setHistoryIdx] = useState(0);
  const route = history[historyIdx];

  const [homeData, setHomeData] = useState<HomeData | null>(null);
  const [playlists, setPlaylists] = useState<Playlist[]>([]);
  const [albums, setAlbums] = useState<Album[]>([]);
  const [artists, setArtists] = useState<Artist[]>([]);
  const [likedCount, setLikedCount] = useState(0);
  const [toast, setToast] = useState<string | null>(null);
  const [showCreatePlaylistModal, setShowCreatePlaylistModal] = useState(false);

  const showToast = useCallback((msg: string) => {
    setToast(msg);
    setTimeout(() => setToast(null), 2600);
  }, []);

  const loadLibrary = useCallback(async () => {
    try {
      const [h, pl, al, ar, lk] = await Promise.all([
        api.home(),
        api.playlists(),
        api.albums('recent'),
        api.artists('name'),
        api.likes(),
      ]);
      setHomeData(h);
      setPlaylists(pl.playlists || []);
      setAlbums(al.albums || []);
      setArtists(ar.artists || []);
      setLikedCount((lk.tracks || []).length);
    } catch {
      // handled by unauthorized listener
    }
  }, []);

  useEffect(() => {
    loadLibrary();
    const onLike = () => {
      api.likes().then((r) => setLikedCount((r.tracks || []).length)).catch(() => {});
    };
    window.addEventListener('sonora:like-changed', onLike);
    return () => window.removeEventListener('sonora:like-changed', onLike);
  }, [loadLibrary]);

  const navigate = useCallback(
    (nextRoute: Route) => {
      setHistory((prev) => {
        const sliced = prev.slice(0, historyIdx + 1);
        return [...sliced, nextRoute];
      });
      setHistoryIdx((idx) => idx + 1);
    },
    [historyIdx]
  );

  const goBack = () => setHistoryIdx((i) => Math.max(0, i - 1));
  const goForward = () => setHistoryIdx((i) => Math.min(history.length - 1, i + 1));

  const handleCreatePlaylist = async (name: string, description: string) => {
    const pl = await api.createPlaylist(name, description);
    setPlaylists((prev) => [pl, ...prev]);
    navigate({ page: 'playlist', id: pl.id });
    showToast(`Created "${pl.name}"`);
  };

  const handleAddToPlaylist = async (playlistId: string, trackId: string) => {
    await api.addPlaylistTrack(playlistId, trackId);
    const r = await api.playlists();
    setPlaylists(r.playlists || []);
    showToast('Added to playlist');
  };

  const handlePlayAlbum = async (albumId: string) => {
    const r = await api.album(albumId);
    if (r.tracks.length > 0) playTrack(r.tracks[0], r.tracks, 0);
  };

  const handlePlayPlaylist = async (playlistId: string) => {
    const r = await api.playlist(playlistId);
    if (r.tracks.length > 0) playTrack(r.tracks[0], r.tracks, 0);
  };

  const handlePlayLiked = async () => {
    const r = await api.likes();
    if (r.tracks.length > 0) playTrack(r.tracks[0], r.tracks, 0);
  };

  return (
    <div className="h-screen w-screen bg-black text-white flex flex-col overflow-hidden">
      {/* Main 3-Column Workspace */}
      <div className="flex-1 flex gap-2 p-2 pb-0 min-h-0 overflow-hidden">
        <Sidebar
          route={route}
          isAdmin={user.isAdmin}
          onNavigate={navigate}
          playlists={playlists}
          albums={albums}
          artists={artists}
          likedCount={likedCount}
          onCreatePlaylist={() => setShowCreatePlaylistModal(true)}
        />

        {/* Center Main Viewport */}
        <main className="flex-1 bg-[#121212] rounded-lg flex flex-col min-w-0 overflow-hidden relative">
          {/* Top Sticky Navigation Bar */}
          <header className="h-16 px-5 flex items-center justify-between bg-[#121212]/80 backdrop-blur-md sticky top-0 z-20 shrink-0 border-b border-white/[0.04]">
            <div className="flex items-center gap-2">
              <button
                onClick={goBack}
                disabled={historyIdx === 0}
                className="w-8 h-8 rounded-full bg-black/70 flex items-center justify-center text-white disabled:opacity-35 hover:bg-black"
                title="Back"
              >
                <ChevronLeft className="w-5 h-5" />
              </button>
              <button
                onClick={goForward}
                disabled={historyIdx >= history.length - 1}
                className="w-8 h-8 rounded-full bg-black/70 flex items-center justify-center text-white disabled:opacity-35 hover:bg-black"
                title="Forward"
              >
                <ChevronRight className="w-5 h-5" />
              </button>

              {/* Mobile quick nav */}
              <div className="flex md:hidden items-center gap-1 ml-2">
                <button onClick={() => navigate({ page: 'home' })} className="p-2 text-[#B3B3B3] hover:text-white">
                  <Home className="w-5 h-5" />
                </button>
                <button onClick={() => navigate({ page: 'search' })} className="p-2 text-[#B3B3B3] hover:text-white">
                  <Search className="w-5 h-5" />
                </button>
                <button onClick={() => navigate({ page: 'likes' })} className="p-2 text-[#B3B3B3] hover:text-white">
                  <Heart className="w-5 h-5" />
                </button>
                <button onClick={() => navigate({ page: 'settings' })} className="p-2 text-[#B3B3B3] hover:text-white">
                  <Settings className="w-5 h-5" />
                </button>
                {user.isAdmin && (
                  <button onClick={() => navigate({ page: 'admin' })} className="p-2 text-[#B3B3B3] hover:text-white">
                    <Shield className="w-5 h-5" />
                  </button>
                )}
              </div>
            </div>

            <div className="flex items-center gap-3">
              <div className="flex items-center gap-2 bg-black/60 rounded-full pl-1.5 pr-3 py-1 border border-white/10">
                <div className="w-6 h-6 rounded-full bg-[#1DB954] text-black font-bold text-xs flex items-center justify-center uppercase">
                  {user.displayName.charAt(0)}
                </div>
                <span className="text-xs font-semibold hidden sm:inline">{user.displayName}</span>
              </div>
              <button
                onClick={onLogout}
                className="p-2 rounded-full bg-black/60 text-[#B3B3B3] hover:text-white hover:bg-black transition-colors"
                title="Log out"
              >
                <LogOut className="w-4 h-4" />
              </button>
            </div>
          </header>

          {/* Scrollable Route Content */}
          <div className="flex-1 overflow-y-auto">
            {route.page === 'home' && (
              <HomeView
                data={homeData}
                likedCount={likedCount}
                onNavigate={navigate}
                onPlayAlbum={handlePlayAlbum}
                onPlayPlaylist={handlePlayPlaylist}
                onPlayLiked={handlePlayLiked}
              />
            )}
            {route.page === 'search' && (
              <SearchView
                initialQuery={route.initialQuery}
                onNavigate={navigate}
                onPlayAlbum={handlePlayAlbum}
              />
            )}
            {route.page === 'album' && (
              <AlbumView
                albumId={route.id}
                playlists={playlists}
                onNavigate={navigate}
                onAddToPlaylist={handleAddToPlaylist}
                onRefreshPlaylists={loadLibrary}
              />
            )}
            {route.page === 'artist' && (
              <ArtistView
                artistId={route.id}
                playlists={playlists}
                onNavigate={navigate}
                onAddToPlaylist={handleAddToPlaylist}
                onRefreshPlaylists={loadLibrary}
              />
            )}
            {route.page === 'playlist' && (
              <PlaylistView
                playlistId={route.id}
                playlists={playlists}
                onNavigate={navigate}
                onAddToPlaylist={handleAddToPlaylist}
                onRefreshPlaylists={loadLibrary}
              />
            )}
            {route.page === 'likes' && (
              <LikesView
                playlists={playlists}
                onNavigate={navigate}
                onAddToPlaylist={handleAddToPlaylist}
                onRefreshPlaylists={loadLibrary}
              />
            )}
            {route.page === 'genre' && <GenreView genre={route.name} onNavigate={navigate} />}
            {route.page === 'settings' && (
              <SettingsView user={user} onUserUpdated={onUserUpdated} onScanFinished={loadLibrary} />
            )}
            {route.page === 'admin' && user.isAdmin && <AdminView currentUser={user} />}
          </div>

          {/* Toast */}
          {toast && (
            <div className="absolute bottom-5 left-1/2 -translate-x-1/2 z-50 px-5 py-2.5 rounded-full bg-[#1DB954] text-black font-bold text-sm shadow-2xl">
              {toast}
            </div>
          )}
        </main>

        <RightDrawer onNavigate={navigate} />
      </div>

      {/* Bottom Persistent Player */}
      <PlayerBar onNavigate={navigate} />

      {/* Create Playlist Modal */}
      <CreatePlaylistModal
        isOpen={showCreatePlaylistModal}
        onClose={() => setShowCreatePlaylistModal(false)}
        onCreate={handleCreatePlaylist}
      />
    </div>
  );
};

export const App: React.FC = () => {
  const [loading, setLoading] = useState(true);
  const [needsSetup, setNeedsSetup] = useState(false);
  const [user, setUser] = useState<User | null>(null);

  const bootstrap = useCallback(async () => {
    try {
      const status = await api.authStatus();
      setNeedsSetup(status.needsSetup);
      if (!status.needsSetup && getToken()) {
        const me = await api.me();
        setUser(me);
      }
    } catch {
      setUser(null);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    bootstrap();
    const onUnauth = () => setUser(null);
    window.addEventListener('sonora:unauthorized', onUnauth);
    return () => window.removeEventListener('sonora:unauthorized', onUnauth);
  }, [bootstrap]);

  if (loading) {
    return (
      <div className="h-screen w-screen bg-black flex items-center justify-center text-[#1DB954] font-bold">
        Loading Sonora...
      </div>
    );
  }

  if (!user) {
    return <AuthView needsSetup={needsSetup} onAuthenticated={(u) => { setNeedsSetup(false); setUser(u); }} />;
  }

  return (
    <PlayerProvider>
      <Shell
        user={user}
        onUserUpdated={setUser}
        onLogout={() => {
          setToken(null);
          setUser(null);
        }}
      />
    </PlayerProvider>
  );
};

export default App;
