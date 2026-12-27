import React, { useCallback, useEffect, useState } from 'react';
import {
  Edit3,
  KeyRound,
  LogOut,
  Network,
  Plus,
  Shield,
  ShieldCheck,
  ShieldOff,
  Trash2,
  UserCheck,
  Users,
  X,
} from 'lucide-react';
import { api } from '../api';
import { MusicSourcesPanel } from '../components/MusicSourcesPanel';
import type { User, UserRole } from '../types';

function formatRelativeTime(unixSec: number): string {
  if (!unixSec) return 'Never';
  const diff = Math.max(0, Math.floor(Date.now() / 1000) - unixSec);
  if (diff < 60) return 'Just now';
  if (diff < 3600) return `${Math.floor(diff / 60)}m ago`;
  if (diff < 86400) return `${Math.floor(diff / 3600)}h ago`;
  return new Date(unixSec * 1000).toLocaleDateString();
}

export const AdminView: React.FC<{ currentUser: User }> = ({ currentUser }) => {
  const [activeTab, setActiveTab] = useState<'users' | 'sources'>('users');
  const [users, setUsers] = useState<User[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);

  // Create/Edit Modal State
  const [modalMode, setModalMode] = useState<'create' | 'edit' | null>(null);
  const [editingUser, setEditingUser] = useState<User | null>(null);
  const [username, setUsername] = useState('');
  const [displayName, setDisplayName] = useState('');
  const [password, setPassword] = useState('');
  const [role, setRole] = useState<UserRole>('listener');
  const [isActive, setIsActive] = useState(true);
  const [canStream, setCanStream] = useState(true);
  const [canManagePlaylists, setCanManagePlaylists] = useState(true);
  const [canDownload, setCanDownload] = useState(true);
  const [saving, setSaving] = useState(false);

  const loadUsers = useCallback(async () => {
    setLoading(true);
    try {
      const res = await api.adminUsers();
      setUsers(res.users || []);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Failed to load users');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    loadUsers();
  }, [loadUsers]);

  const openCreateModal = () => {
    setModalMode('create');
    setEditingUser(null);
    setUsername('');
    setDisplayName('');
    setPassword('');
    setRole('listener');
    setIsActive(true);
    setCanStream(true);
    setCanManagePlaylists(true);
    setCanDownload(true);
    setError(null);
  };

  const openEditModal = (u: User) => {
    setModalMode('edit');
    setEditingUser(u);
    setUsername(u.username);
    setDisplayName(u.displayName);
    setPassword('');
    setRole(u.role);
    setIsActive(u.isActive);
    setCanStream(u.canStream);
    setCanManagePlaylists(u.canManagePlaylists);
    setCanDownload(u.canDownload);
    setError(null);
  };

  const submitModal = async (e: React.FormEvent) => {
    e.preventDefault();
    setSaving(true);
    setError(null);
    setNotice(null);
    try {
      if (modalMode === 'create') {
        await api.adminCreateUser({
          username,
          displayName: displayName || username,
          password,
          role,
          isActive,
          canStream,
          canManagePlaylists,
          canDownload,
        });
        setNotice(`Created user "${username}".`);
      } else if (modalMode === 'edit' && editingUser) {
        await api.adminUpdateUser(editingUser.id, {
          displayName,
          role,
          isActive,
          canStream,
          canManagePlaylists,
          canDownload,
          newPassword: password || undefined,
        });
        setNotice(`Updated access settings for "${editingUser.username}".`);
      }
      setModalMode(null);
      await loadUsers();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Operation failed');
    } finally {
      setSaving(false);
    }
  };

  const quickTogglePermission = async (
    u: User,
    field: 'isActive' | 'canStream' | 'canManagePlaylists' | 'canDownload'
  ) => {
    setError(null);
    setNotice(null);
    try {
      await api.adminUpdateUser(u.id, {
        displayName: u.displayName,
        role: u.role,
        isActive: field === 'isActive' ? !u.isActive : u.isActive,
        canStream: field === 'canStream' ? !u.canStream : u.canStream,
        canManagePlaylists: field === 'canManagePlaylists' ? !u.canManagePlaylists : u.canManagePlaylists,
        canDownload: field === 'canDownload' ? !u.canDownload : u.canDownload,
      });
      await loadUsers();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Could not update permission');
    }
  };

  const handleReset2FA = async (u: User) => {
    if (!confirm(`Reset Two-Factor Authentication for "${u.username}" and sign them out?`)) return;
    setError(null);
    try {
      await api.adminResetUser2FA(u.id);
      setNotice(`Reset 2FA and revoked active sessions for "${u.username}".`);
      await loadUsers();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to reset 2FA');
    }
  };

  const handleRevokeSessions = async (u: User) => {
    setError(null);
    try {
      await api.adminRevokeUserSessions(u.id);
      setNotice(`Revoked all active sessions for "${u.username}".`);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to revoke sessions');
    }
  };

  const handleDelete = async (u: User) => {
    if (!confirm(`Permanently delete user "${u.username}" and their playlists?`)) return;
    setError(null);
    try {
      await api.adminDeleteUser(u.id);
      setNotice(`Deleted user "${u.username}".`);
      await loadUsers();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to delete user');
    }
  };

  const activeCount = users.filter((u) => u.isActive).length;
  const totpCount = users.filter((u) => u.totpEnabled).length;
  const adminCount = users.filter((u) => u.isAdmin).length;

  return (
    <div className="px-6 py-8 max-w-6xl space-y-7 pb-16">
      {/* Header */}
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <div className="flex items-center gap-2 text-xs font-bold uppercase tracking-wider text-[#1DB954]">
            <Shield className="w-4 h-4" />
            Admin Console
          </div>
          <h1 className="text-3xl font-black tracking-tight mt-1">
            {activeTab === 'users' ? 'Users & Access Control' : 'Music Sources (NAS & Folders)'}
          </h1>
          <p className="text-sm text-[#B3B3B3] mt-1">
            {activeTab === 'users'
              ? 'Manage family & personal accounts, role-based access permissions, active sessions, and 2FA protection.'
              : 'Pull and stream music directly from SMB/CIFS NAS shares or OS-mounted NFS/local directories.'}
          </p>
        </div>

        {activeTab === 'users' && (
          <button
            onClick={openCreateModal}
            className="px-5 py-2.5 rounded-full bg-[#1DB954] hover:bg-[#1ED760] text-black font-bold text-sm flex items-center gap-2 shadow-lg hover:scale-[1.02] transition-transform"
          >
            <Plus className="w-4 h-4 stroke-[2.8]" />
            Add User
          </button>
        )}
      </div>

      {/* Admin Section Tabs */}
      <div className="flex items-center gap-2 border-b border-white/10 pb-3">
        <button
          onClick={() => setActiveTab('users')}
          className={`px-4 py-2 rounded-full text-sm font-bold flex items-center gap-2 transition-colors ${
            activeTab === 'users' ? 'bg-white text-black' : 'bg-[#181818] text-[#B3B3B3] hover:text-white'
          }`}
        >
          <Users className="w-4 h-4" />
          Users &amp; Access Control
        </button>
        <button
          onClick={() => setActiveTab('sources')}
          className={`px-4 py-2 rounded-full text-sm font-bold flex items-center gap-2 transition-colors ${
            activeTab === 'sources' ? 'bg-white text-black' : 'bg-[#181818] text-[#B3B3B3] hover:text-white'
          }`}
        >
          <Network className="w-4 h-4" />
          Music Sources (NAS)
        </button>
      </div>

      {activeTab === 'sources' ? (
        <MusicSourcesPanel />
      ) : (
        <>

      {notice && (
        <div className="px-4 py-3 rounded-lg bg-[#1DB954]/15 border border-[#1DB954]/40 text-sm text-[#1ED760]">
          {notice}
        </div>
      )}
      {error && (
        <div className="px-4 py-3 rounded-lg bg-red-500/15 border border-red-500/40 text-sm text-red-300">
          {error}
        </div>
      )}

      {/* KPI Summary Cards */}
      <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
        <div className="bg-[#181818] border border-white/[0.06] rounded-xl p-4 flex items-center gap-3.5">
          <div className="w-10 h-10 rounded-lg bg-white/10 flex items-center justify-center text-white">
            <Users className="w-5 h-5" />
          </div>
          <div>
            <div className="text-2xl font-black">{users.length}</div>
            <div className="text-xs text-[#B3B3B3]">Total Users</div>
          </div>
        </div>
        <div className="bg-[#181818] border border-white/[0.06] rounded-xl p-4 flex items-center gap-3.5">
          <div className="w-10 h-10 rounded-lg bg-[#1DB954]/15 flex items-center justify-center text-[#1DB954]">
            <UserCheck className="w-5 h-5" />
          </div>
          <div>
            <div className="text-2xl font-black">{activeCount}</div>
            <div className="text-xs text-[#B3B3B3]">Active Accounts</div>
          </div>
        </div>
        <div className="bg-[#181818] border border-white/[0.06] rounded-xl p-4 flex items-center gap-3.5">
          <div className="w-10 h-10 rounded-lg bg-sky-500/15 flex items-center justify-center text-sky-400">
            <ShieldCheck className="w-5 h-5" />
          </div>
          <div>
            <div className="text-2xl font-black">
              {totpCount}/{users.length || 1}
            </div>
            <div className="text-xs text-[#B3B3B3]">2FA (TOTP) Enabled</div>
          </div>
        </div>
        <div className="bg-[#181818] border border-white/[0.06] rounded-xl p-4 flex items-center gap-3.5">
          <div className="w-10 h-10 rounded-lg bg-purple-500/15 flex items-center justify-center text-purple-300">
            <Shield className="w-5 h-5" />
          </div>
          <div>
            <div className="text-2xl font-black">{adminCount}</div>
            <div className="text-xs text-[#B3B3B3]">Administrators</div>
          </div>
        </div>
      </div>

      {/* Users & Permissions Table */}
      <div className="bg-[#181818] border border-white/[0.06] rounded-xl overflow-hidden">
        <div className="overflow-x-auto">
          <table className="w-full text-left border-collapse">
            <thead>
              <tr className="border-b border-white/10 text-[11px] uppercase tracking-wider text-[#B3B3B3]">
                <th className="py-3.5 px-5">User</th>
                <th className="py-3.5 px-4">Role & Status</th>
                <th className="py-3.5 px-4">2FA (TOTP)</th>
                <th className="py-3.5 px-4">Access Controls</th>
                <th className="py-3.5 px-4">Last Login</th>
                <th className="py-3.5 px-5 text-right">Actions</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-white/[0.06] text-sm">
              {loading ? (
                <tr>
                  <td colSpan={6} className="py-10 text-center text-[#B3B3B3]">
                    Loading users...
                  </td>
                </tr>
              ) : (
                users.map((u) => {
                  const isSelf = u.id === currentUser.id;
                  return (
                    <tr key={u.id} className="hover:bg-white/[0.04] transition-colors">
                      {/* User */}
                      <td className="py-3.5 px-5">
                        <div className="flex items-center gap-3">
                          <div
                            className={`w-9 h-9 rounded-full flex items-center justify-center font-bold text-sm uppercase shrink-0 ${
                              u.isAdmin ? 'bg-[#1DB954] text-black' : 'bg-white/15 text-white'
                            }`}
                          >
                            {u.displayName.charAt(0)}
                          </div>
                          <div>
                            <div className="font-semibold text-white flex items-center gap-1.5">
                              {u.displayName}
                              {isSelf && (
                                <span className="text-[10px] px-1.5 py-0.5 rounded bg-white/10 text-[#B3B3B3]">
                                  You
                                </span>
                              )}
                            </div>
                            <div className="text-xs text-[#B3B3B3]">@{u.username}</div>
                          </div>
                        </div>
                      </td>

                      {/* Role & Active Status */}
                      <td className="py-3.5 px-4">
                        <div className="flex flex-wrap items-center gap-1.5">
                          <span
                            className={`text-[11px] font-bold px-2.5 py-0.5 rounded-full capitalize ${
                              u.role === 'admin'
                                ? 'bg-[#1DB954]/20 text-[#1ED760]'
                                : u.role === 'curator'
                                  ? 'bg-sky-500/20 text-sky-300'
                                  : 'bg-white/10 text-[#D4D4D4]'
                            }`}
                          >
                            {u.role}
                          </span>
                          <button
                            onClick={() => quickTogglePermission(u, 'isActive')}
                            title="Toggle account active / suspended"
                            className={`text-[11px] font-semibold px-2.5 py-0.5 rounded-full transition-colors ${
                              u.isActive
                                ? 'bg-emerald-500/15 text-emerald-300 hover:bg-emerald-500/25'
                                : 'bg-red-500/20 text-red-300 hover:bg-red-500/30'
                            }`}
                          >
                            {u.isActive ? 'Active' : 'Suspended'}
                          </button>
                        </div>
                      </td>

                      {/* 2FA Badge */}
                      <td className="py-3.5 px-4">
                        {u.totpEnabled ? (
                          <span className="inline-flex items-center gap-1.5 text-xs font-semibold text-[#1ED760]">
                            <ShieldCheck className="w-4 h-4" />
                            Enabled
                          </span>
                        ) : (
                          <span className="inline-flex items-center gap-1.5 text-xs text-[#888]">
                            <ShieldOff className="w-4 h-4" />
                            Off
                          </span>
                        )}
                      </td>

                      {/* Granular Access Controls */}
                      <td className="py-3.5 px-4">
                        <div className="flex flex-wrap gap-1.5">
                          <button
                            onClick={() => quickTogglePermission(u, 'canStream')}
                            className={`text-[11px] px-2 py-0.5 rounded border transition-colors ${
                              u.canStream
                                ? 'bg-[#1DB954]/15 border-[#1DB954]/40 text-[#1ED760]'
                                : 'bg-black/40 border-white/10 text-[#666] line-through'
                            }`}
                            title="Allow audio streaming"
                          >
                            Stream
                          </button>
                          <button
                            onClick={() => quickTogglePermission(u, 'canManagePlaylists')}
                            className={`text-[11px] px-2 py-0.5 rounded border transition-colors ${
                              u.canManagePlaylists
                                ? 'bg-[#1DB954]/15 border-[#1DB954]/40 text-[#1ED760]'
                                : 'bg-black/40 border-white/10 text-[#666] line-through'
                            }`}
                            title="Allow creating & editing playlists"
                          >
                            Playlists
                          </button>
                          <button
                            onClick={() => quickTogglePermission(u, 'canDownload')}
                            className={`text-[11px] px-2 py-0.5 rounded border transition-colors ${
                              u.canDownload
                                ? 'bg-[#1DB954]/15 border-[#1DB954]/40 text-[#1ED760]'
                                : 'bg-black/40 border-white/10 text-[#666] line-through'
                            }`}
                            title="Allow lossless / original high-bitrate streaming (off caps at 192k)"
                          >
                            Lossless
                          </button>
                        </div>
                      </td>

                      {/* Last Login */}
                      <td className="py-3.5 px-4 text-xs text-[#B3B3B3] whitespace-nowrap">
                        {formatRelativeTime(u.lastLoginAt)}
                      </td>

                      {/* Actions */}
                      <td className="py-3.5 px-5">
                        <div className="flex items-center justify-end gap-1">
                          <button
                            onClick={() => openEditModal(u)}
                            className="p-2 rounded-md text-[#B3B3B3] hover:text-white hover:bg-white/10"
                            title="Edit user, permissions & password"
                          >
                            <Edit3 className="w-4 h-4" />
                          </button>
                          {u.totpEnabled && (
                            <button
                              onClick={() => handleReset2FA(u)}
                              className="p-2 rounded-md text-[#B3B3B3] hover:text-amber-300 hover:bg-white/10"
                              title="Reset 2FA (emergency recovery)"
                            >
                              <KeyRound className="w-4 h-4" />
                            </button>
                          )}
                          <button
                            onClick={() => handleRevokeSessions(u)}
                            className="p-2 rounded-md text-[#B3B3B3] hover:text-sky-300 hover:bg-white/10"
                            title="Force sign out all sessions"
                          >
                            <LogOut className="w-4 h-4" />
                          </button>
                          {!isSelf && (
                            <button
                              onClick={() => handleDelete(u)}
                              className="p-2 rounded-md text-[#B3B3B3] hover:text-red-400 hover:bg-white/10"
                              title="Delete user"
                            >
                              <Trash2 className="w-4 h-4" />
                            </button>
                          )}
                        </div>
                      </td>
                    </tr>
                  );
                })
              )}
            </tbody>
          </table>
        </div>
      </div>

      {/* Add / Edit User Modal */}
      {modalMode && (
        <div className="fixed inset-0 z-50 bg-black/75 backdrop-blur-sm flex items-center justify-center p-4">
          <div className="w-full max-w-lg bg-[#181818] border border-white/15 rounded-2xl p-6 shadow-2xl">
            <div className="flex items-center justify-between mb-5">
              <h2 className="text-xl font-black">
                {modalMode === 'create' ? 'Add New User' : `Edit ${editingUser?.username}`}
              </h2>
              <button
                onClick={() => setModalMode(null)}
                className="p-1.5 rounded-full text-[#B3B3B3] hover:text-white hover:bg-white/10"
              >
                <X className="w-5 h-5" />
              </button>
            </div>

            <form onSubmit={submitModal} className="space-y-4">
              {modalMode === 'create' && (
                <div>
                  <label className="block text-xs font-semibold text-[#B3B3B3] mb-1">Username</label>
                  <input
                    type="text"
                    required
                    minLength={2}
                    value={username}
                    onChange={(e) => setUsername(e.target.value)}
                    placeholder="e.g. sarah"
                    className="w-full bg-[#121212] border border-white/15 rounded-lg px-3.5 py-2.5 text-sm text-white focus:outline-none focus:border-[#1DB954]"
                  />
                </div>
              )}

              <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
                <div>
                  <label className="block text-xs font-semibold text-[#B3B3B3] mb-1">Display Name</label>
                  <input
                    type="text"
                    value={displayName}
                    onChange={(e) => setDisplayName(e.target.value)}
                    placeholder="Display name"
                    className="w-full bg-[#121212] border border-white/15 rounded-lg px-3.5 py-2.5 text-sm text-white focus:outline-none focus:border-[#1DB954]"
                  />
                </div>

                <div>
                  <label className="block text-xs font-semibold text-[#B3B3B3] mb-1">Role</label>
                  <select
                    value={role}
                    onChange={(e) => setRole(e.target.value as UserRole)}
                    className="w-full bg-[#121212] border border-white/15 rounded-lg px-3.5 py-2.5 text-sm text-white focus:outline-none focus:border-[#1DB954]"
                  >
                    <option value="listener">Listener (Standard)</option>
                    <option value="curator">Curator (Library & Playlists)</option>
                    <option value="admin">Admin (Full Control)</option>
                  </select>
                </div>
              </div>

              <div>
                <label className="block text-xs font-semibold text-[#B3B3B3] mb-1">
                  {modalMode === 'create' ? 'Initial Password' : 'Reset Password (leave blank to keep current)'}
                </label>
                <input
                  type="password"
                  required={modalMode === 'create'}
                  minLength={modalMode === 'create' ? 6 : undefined}
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  placeholder={modalMode === 'create' ? 'At least 6 characters' : 'Optional new password'}
                  className="w-full bg-[#121212] border border-white/15 rounded-lg px-3.5 py-2.5 text-sm text-white focus:outline-none focus:border-[#1DB954]"
                />
              </div>

              <div className="bg-[#121212] border border-white/10 rounded-xl p-4 space-y-2.5">
                <div className="text-xs font-bold uppercase tracking-wider text-[#B3B3B3]">
                  Access Control Permissions
                </div>
                <label className="flex items-center justify-between text-sm cursor-pointer">
                  <span>Account Active (allow login)</span>
                  <input
                    type="checkbox"
                    checked={isActive}
                    onChange={(e) => setIsActive(e.target.checked)}
                    className="accent-[#1DB954] w-4 h-4"
                  />
                </label>
                <label className="flex items-center justify-between text-sm cursor-pointer">
                  <span>Allow Audio Streaming</span>
                  <input
                    type="checkbox"
                    checked={canStream}
                    onChange={(e) => setCanStream(e.target.checked)}
                    className="accent-[#1DB954] w-4 h-4"
                  />
                </label>
                <label className="flex items-center justify-between text-sm cursor-pointer">
                  <span>Allow Playlist Creation & Editing</span>
                  <input
                    type="checkbox"
                    checked={canManagePlaylists}
                    onChange={(e) => setCanManagePlaylists(e.target.checked)}
                    className="accent-[#1DB954] w-4 h-4"
                  />
                </label>
                <label className="flex items-center justify-between text-sm cursor-pointer">
                  <span>Allow Lossless / Original Quality (otherwise capped at 192k)</span>
                  <input
                    type="checkbox"
                    checked={canDownload}
                    onChange={(e) => setCanDownload(e.target.checked)}
                    className="accent-[#1DB954] w-4 h-4"
                  />
                </label>
              </div>

              <div className="flex justify-end gap-2.5 pt-2">
                <button
                  type="button"
                  onClick={() => setModalMode(null)}
                  className="px-4 py-2 rounded-full bg-white/10 hover:bg-white/15 text-sm font-semibold text-[#B3B3B3]"
                >
                  Cancel
                </button>
                <button
                  type="submit"
                  disabled={saving}
                  className="px-6 py-2 rounded-full bg-[#1DB954] hover:bg-[#1ED760] text-black font-bold text-sm disabled:opacity-50"
                >
                  {saving ? 'Saving...' : modalMode === 'create' ? 'Create User' : 'Save Changes'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
        </>
      )}
    </div>
  );
};
