import React, { useEffect, useRef, useState } from 'react';
import { ListMusic, X } from 'lucide-react';

interface CreatePlaylistModalProps {
  isOpen: boolean;
  onClose: () => void;
  onCreate: (name: string, description: string) => Promise<void>;
}

export const CreatePlaylistModal: React.FC<CreatePlaylistModalProps> = ({
  isOpen,
  onClose,
  onCreate,
}) => {
  const [name, setName] = useState('');
  const [description, setDescription] = useState('');
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const inputRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    if (!isOpen) return;
    setName('');
    setDescription('');
    setError(null);
    setSaving(false);
    // Focus input after modal mounts
    const id = window.setTimeout(() => inputRef.current?.focus(), 0);
    return () => window.clearTimeout(id);
  }, [isOpen]);

  useEffect(() => {
    if (!isOpen) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && !saving) {
        onClose();
      }
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [isOpen, saving, onClose]);

  if (!isOpen) return null;

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    const trimmedName = name.trim();
    if (!trimmedName) {
      setError('Please enter a playlist name.');
      return;
    }
    setSaving(true);
    setError(null);
    try {
      await onCreate(trimmedName, description.trim());
      onClose();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to create playlist');
    } finally {
      setSaving(false);
    }
  };

  return (
    <div
      className="fixed inset-0 z-50 bg-black/75 backdrop-blur-sm flex items-center justify-center p-4"
      onClick={() => {
        if (!saving) onClose();
      }}
      role="dialog"
      aria-modal="true"
      aria-labelledby="create-playlist-title"
    >
      <div
        className="w-full max-w-md bg-[#181818] border border-white/15 rounded-2xl p-6 shadow-2xl"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-center justify-between mb-5">
          <div className="flex items-center gap-2.5">
            <div className="w-9 h-9 rounded-lg bg-[#1DB954]/15 border border-[#1DB954]/30 flex items-center justify-center text-[#1DB954]">
              <ListMusic className="w-5 h-5" />
            </div>
            <h2 id="create-playlist-title" className="text-xl font-black text-white">
              Create Playlist
            </h2>
          </div>
          <button
            type="button"
            onClick={onClose}
            disabled={saving}
            className="p-1.5 rounded-full text-[#B3B3B3] hover:text-white hover:bg-white/10 disabled:opacity-50"
            aria-label="Close modal"
          >
            <X className="w-5 h-5" />
          </button>
        </div>

        {error && (
          <div className="mb-4 px-3.5 py-2.5 rounded-lg bg-red-500/15 border border-red-500/40 text-xs text-red-300">
            {error}
          </div>
        )}

        <form onSubmit={handleSubmit} className="space-y-4">
          <div>
            <label
              htmlFor="playlist-name-input"
              className="block text-xs font-semibold text-[#B3B3B3] mb-1.5"
            >
              Playlist Name
            </label>
            <input
              ref={inputRef}
              id="playlist-name-input"
              type="text"
              required
              maxLength={120}
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="e.g. Late Night Chill"
              className="w-full bg-[#121212] border border-white/15 rounded-lg px-3.5 py-2.5 text-sm text-white placeholder-[#727272] focus:outline-none focus:border-[#1DB954]"
            />
          </div>

          <div>
            <label
              htmlFor="playlist-desc-input"
              className="block text-xs font-semibold text-[#B3B3B3] mb-1.5"
            >
              Description <span className="text-[#727272] font-normal">(optional)</span>
            </label>
            <textarea
              id="playlist-desc-input"
              rows={3}
              maxLength={400}
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              placeholder="Add an optional description..."
              className="w-full bg-[#121212] border border-white/15 rounded-lg px-3.5 py-2.5 text-sm text-white placeholder-[#727272] focus:outline-none focus:border-[#1DB954] resize-none"
            />
          </div>

          <div className="flex justify-end gap-2.5 pt-2">
            <button
              type="button"
              onClick={onClose}
              disabled={saving}
              className="px-4 py-2 rounded-full bg-white/10 hover:bg-white/15 text-sm font-semibold text-[#B3B3B3] disabled:opacity-50"
            >
              Cancel
            </button>
            <button
              type="submit"
              disabled={saving || !name.trim()}
              className="px-6 py-2 rounded-full bg-[#1DB954] hover:bg-[#1ED760] text-black font-bold text-sm disabled:opacity-50"
            >
              {saving ? 'Creating...' : 'Create Playlist'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
};
