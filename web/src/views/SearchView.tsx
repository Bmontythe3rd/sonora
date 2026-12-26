import React, { useEffect, useState } from 'react';
import { Play, Search as SearchIcon, X } from 'lucide-react';
import { api, formatDuration } from '../api';
import { Artwork } from '../components/Artwork';
import { usePlayer } from '../context/PlayerContext';
import type { GenreSummary, Route, SearchResults } from '../types';

const GENRE_COLORS = [
  '#E13300', '#1E3264', '#E8115B', '#148A08',
  '#BC5900', '#8D67AB', '#0D73EC', '#B02897',
  '#477D95', '#503750', '#AF2896', '#777777',
];

export const SearchView: React.FC<{
  initialQuery?: string;
  onNavigate: (r: Route) => void;
  onPlayAlbum: (albumId: string) => void;
}> = ({ initialQuery = '', onNavigate, onPlayAlbum }) => {
  const { playTrack } = usePlayer();
  const [query, setQuery] = useState(initialQuery);
  const [results, setResults] = useState<SearchResults | null>(null);
  const [genres, setGenres] = useState<GenreSummary[]>([]);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    api.genres().then((r) => setGenres(r.genres || [])).catch(() => {});
  }, []);

  useEffect(() => {
    const q = query.trim();
    if (!q) {
      setResults(null);
      return;
    }
    const timer = setTimeout(() => {
      setLoading(true);
      api
        .search(q)
        .then(setResults)
        .catch(() => {})
        .finally(() => setLoading(false));
    }, 180);
    return () => clearTimeout(timer);
  }, [query]);

  const topTrack = results?.tracks[0];
  const topArtist = results?.artists[0];

  return (
    <div className="px-6 py-6 space-y-8 pb-12">
      {/* Search Box */}
      <div className="relative max-w-lg">
        <SearchIcon className="w-5 h-5 text-[#121212] absolute left-4 top-1/2 -translate-y-1/2 pointer-events-none" />
        <input
          type="text"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          placeholder="What do you want to play?"
          autoFocus
          className="w-full h-12 pl-12 pr-11 rounded-full bg-white text-black placeholder-[#555] text-sm font-medium focus:outline-none focus:ring-2 focus:ring-[#1DB954]"
        />
        {query && (
          <button
            onClick={() => setQuery('')}
            className="absolute right-3.5 top-1/2 -translate-y-1/2 text-[#444] hover:text-black p-1"
          >
            <X className="w-4 h-4" />
          </button>
        )}
      </div>

      {!query.trim() ? (
        <section>
          <h2 className="text-2xl font-bold mb-4">Browse all genres</h2>
          {genres.length === 0 ? (
            <p className="text-sm text-[#B3B3B3]">
              Start typing to search your tracks, albums, artists, and playlists.
            </p>
          ) : (
            <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 gap-4">
              {genres.map((g, i) => (
                <div
                  key={g.name}
                  onClick={() => onNavigate({ page: 'genre', name: g.name })}
                  style={{ backgroundColor: GENRE_COLORS[i % GENRE_COLORS.length] }}
                  className="relative h-40 rounded-lg p-4 overflow-hidden cursor-pointer hover:brightness-110 transition-all"
                >
                  <div className="text-xl font-extrabold text-white drop-shadow pr-8">{g.name}</div>
                  <div className="text-xs text-white/80 mt-1">{g.trackCount} songs</div>
                  {g.artworkId && (
                    <div className="w-24 h-24 absolute -bottom-2 -right-3 rotate-[25deg] shadow-2xl">
                      <Artwork artworkId={g.artworkId} alt={g.name} className="w-full h-full" />
                    </div>
                  )}
                </div>
              ))}
            </div>
          )}
        </section>
      ) : loading && !results ? (
        <div className="text-sm text-[#B3B3B3]">Searching...</div>
      ) : results &&
        results.tracks.length === 0 &&
        results.albums.length === 0 &&
        results.artists.length === 0 ? (
        <div className="py-16 text-center">
          <p className="text-lg font-bold">No results found for &ldquo;{query}&rdquo;</p>
          <p className="text-sm text-[#B3B3B3] mt-1">Try searching by song title, artist, album, or genre.</p>
        </div>
      ) : (
        results && (
          <div className="space-y-9">
            {/* Top Result + Songs Split */}
            <div className="grid grid-cols-1 lg:grid-cols-5 gap-6">
              {(topArtist || topTrack) && (
                <div className="lg:col-span-2">
                  <h2 className="text-xl font-bold mb-3">Top result</h2>
                  {topArtist && topArtist.name.toLowerCase().includes(query.trim().toLowerCase()) ? (
                    <div
                      onClick={() => onNavigate({ page: 'artist', id: topArtist.id })}
                      className="group relative bg-[#181818] hover:bg-[#282828] rounded-lg p-5 cursor-pointer transition-colors"
                    >
                      <Artwork
                        artworkId={topArtist.artworkId}
                        alt={topArtist.name}
                        className="w-24 h-24 mb-4 shadow-xl"
                        rounded="full"
                        kind="artist"
                      />
                      <div className="text-3xl font-extrabold truncate">{topArtist.name}</div>
                      <div className="text-sm text-[#B3B3B3] mt-1.5">Artist</div>
                    </div>
                  ) : topTrack ? (
                    <div
                      onClick={() => playTrack(topTrack, results.tracks, 0)}
                      className="group relative bg-[#181818] hover:bg-[#282828] rounded-lg p-5 cursor-pointer transition-colors"
                    >
                      <Artwork artworkId={topTrack.artworkId} alt={topTrack.title} className="w-24 h-24 mb-4 shadow-xl" />
                      <div className="text-2xl font-extrabold truncate">{topTrack.title}</div>
                      <div className="text-sm text-[#B3B3B3] mt-1">Song • {topTrack.artistName}</div>
                      <button className="absolute bottom-5 right-5 w-12 h-12 rounded-full bg-[#1DB954] text-black flex items-center justify-center shadow-2xl opacity-0 group-hover:opacity-100 transition-opacity">
                        <Play className="w-5 h-5 fill-black ml-0.5" />
                      </button>
                    </div>
                  ) : null}
                </div>
              )}

              {results.tracks.length > 0 && (
                <div className="lg:col-span-3">
                  <h2 className="text-xl font-bold mb-3">Songs</h2>
                  <div className="space-y-1">
                    {results.tracks.slice(0, 4).map((t, idx) => (
                      <div
                        key={t.id}
                        onClick={() => playTrack(t, results.tracks, idx)}
                        className="flex items-center gap-3 p-2 rounded-md hover:bg-white/10 cursor-pointer"
                      >
                        <Artwork artworkId={t.artworkId} alt={t.title} className="w-10 h-10" rounded="sm" />
                        <div className="min-w-0 flex-1">
                          <div className="text-sm font-medium text-white truncate">{t.title}</div>
                          <div className="text-xs text-[#B3B3B3] truncate">{t.artistName}</div>
                        </div>
                        <span className="text-xs text-[#B3B3B3] tabular-nums">{formatDuration(t.duration)}</span>
                      </div>
                    ))}
                  </div>
                </div>
              )}
            </div>

            {/* Albums */}
            {results.albums.length > 0 && (
              <section>
                <h2 className="text-xl font-bold mb-3">Albums</h2>
                <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6 gap-4">
                  {results.albums.map((al) => (
                    <div
                      key={al.id}
                      onClick={() => onNavigate({ page: 'album', id: al.id })}
                      className="group bg-[#181818] hover:bg-[#282828] p-3.5 rounded-lg cursor-pointer transition-colors"
                    >
                      <div className="relative aspect-square mb-3">
                        <Artwork artworkId={al.artworkId} alt={al.title} className="w-full h-full" />
                        <button
                          onClick={(e) => {
                            e.stopPropagation();
                            onPlayAlbum(al.id);
                          }}
                          className="absolute bottom-2 right-2 w-10 h-10 rounded-full bg-[#1DB954] text-black flex items-center justify-center opacity-0 group-hover:opacity-100 transition-opacity shadow-xl"
                        >
                          <Play className="w-4 h-4 fill-black ml-0.5" />
                        </button>
                      </div>
                      <div className="text-sm font-bold truncate">{al.title}</div>
                      <div className="text-xs text-[#B3B3B3] truncate mt-0.5">{al.artistName}</div>
                    </div>
                  ))}
                </div>
              </section>
            )}

            {/* Artists */}
            {results.artists.length > 0 && (
              <section>
                <h2 className="text-xl font-bold mb-3">Artists</h2>
                <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6 gap-4">
                  {results.artists.map((ar) => (
                    <div
                      key={ar.id}
                      onClick={() => onNavigate({ page: 'artist', id: ar.id })}
                      className="bg-[#181818] hover:bg-[#282828] p-3.5 rounded-lg cursor-pointer transition-colors"
                    >
                      <div className="aspect-square mb-3">
                        <Artwork artworkId={ar.artworkId} alt={ar.name} className="w-full h-full" rounded="full" kind="artist" />
                      </div>
                      <div className="text-sm font-bold truncate">{ar.name}</div>
                      <div className="text-xs text-[#B3B3B3] mt-0.5">Artist</div>
                    </div>
                  ))}
                </div>
              </section>
            )}
          </div>
        )
      )}
    </div>
  );
};
