import React, { useState } from 'react';
import { ArrowLeft, Disc3, ShieldCheck } from 'lucide-react';
import { api, setToken } from '../api';
import type { User } from '../types';

interface AuthViewProps {
  needsSetup: boolean;
  onAuthenticated: (user: User) => void;
}

export const AuthView: React.FC<AuthViewProps> = ({ needsSetup, onAuthenticated }) => {
  const [username, setUsername] = useState('');
  const [displayName, setDisplayName] = useState('');
  const [password, setPassword] = useState('');
  const [challengeToken, setChallengeToken] = useState<string | null>(null);
  const [totpCode, setTotpCode] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const submitCredentials = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    setBusy(true);
    try {
      if (needsSetup) {
        const resp = await api.setup(username, displayName || username, password);
        setToken(resp.token);
        onAuthenticated(resp.user);
      } else {
        const resp = await api.login(username, password);
        if (resp.requires2FA && resp.challengeToken) {
          setChallengeToken(resp.challengeToken);
          setTotpCode('');
        } else if (resp.token && resp.user) {
          setToken(resp.token);
          onAuthenticated(resp.user);
        }
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Authentication failed');
    } finally {
      setBusy(false);
    }
  };

  const submit2FA = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!challengeToken) return;
    setError(null);
    setBusy(true);
    try {
      const resp = await api.login2FA(challengeToken, totpCode);
      setToken(resp.token);
      onAuthenticated(resp.user);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Invalid verification code');
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="min-h-screen bg-gradient-to-b from-[#1f1f1f] to-black flex items-center justify-center p-4">
      <div className="w-full max-w-md bg-[#121212] border border-white/10 rounded-2xl p-8 shadow-2xl">
        <div className="flex flex-col items-center mb-7">
          <div className="w-14 h-14 rounded-full bg-[#1DB954] flex items-center justify-center mb-3 shadow-lg shadow-[#1DB954]/25">
            {challengeToken ? (
              <ShieldCheck className="w-8 h-8 text-black stroke-[2.2]" />
            ) : (
              <Disc3 className="w-8 h-8 text-black stroke-[2.2]" />
            )}
          </div>
          <h1 className="text-2xl font-black tracking-tight text-center">
            {challengeToken
              ? 'Two-Factor Verification'
              : needsSetup
                ? 'Set up your Sonora server'
                : 'Log in to Sonora'}
          </h1>
          <p className="text-xs text-[#B3B3B3] mt-1 text-center">
            {challengeToken
              ? 'Enter the 6-digit code from your authenticator app or a recovery backup code.'
              : needsSetup
                ? 'Create your admin account to stream your personal music library anywhere.'
                : 'Your self-hosted open-source music player.'}
          </p>
        </div>

        {error && (
          <div className="mb-4 px-3.5 py-2.5 rounded-lg bg-red-500/15 border border-red-500/40 text-xs text-red-300">
            {error}
          </div>
        )}

        {challengeToken ? (
          <form onSubmit={submit2FA} className="space-y-4">
            <div>
              <label className="block text-xs font-semibold text-[#B3B3B3] mb-1.5">
                Authenticator or Recovery Code
              </label>
              <input
                type="text"
                required
                autoFocus
                autoComplete="one-time-code"
                value={totpCode}
                onChange={(e) => setTotpCode(e.target.value)}
                placeholder="123456 or XXXX-XXXX"
                className="w-full bg-[#181818] border border-white/15 rounded-lg px-4 py-3 text-center font-mono text-lg tracking-[0.25em] text-white focus:outline-none focus:border-[#1DB954]"
              />
            </div>

            <button
              type="submit"
              disabled={busy || totpCode.trim().length < 6}
              className="w-full py-3 rounded-full bg-[#1DB954] hover:bg-[#1ED760] text-black font-bold text-sm transition-transform hover:scale-[1.01] disabled:opacity-50"
            >
              {busy ? 'Verifying...' : 'Verify & Sign In'}
            </button>

            <button
              type="button"
              onClick={() => {
                setChallengeToken(null);
                setError(null);
                setTotpCode('');
              }}
              className="w-full py-2 text-xs text-[#B3B3B3] hover:text-white flex items-center justify-center gap-1.5"
            >
              <ArrowLeft className="w-3.5 h-3.5" />
              Back to password login
            </button>
          </form>
        ) : (
          <form onSubmit={submitCredentials} className="space-y-4">
            <div>
              <label className="block text-xs font-semibold text-[#B3B3B3] mb-1.5">Username</label>
              <input
                type="text"
                required
                minLength={2}
                value={username}
                onChange={(e) => setUsername(e.target.value)}
                placeholder="e.g. admin"
                className="w-full bg-[#181818] border border-white/15 rounded-lg px-3.5 py-2.5 text-sm text-white focus:outline-none focus:border-[#1DB954]"
              />
            </div>

            {needsSetup && (
              <div>
                <label className="block text-xs font-semibold text-[#B3B3B3] mb-1.5">Display Name</label>
                <input
                  type="text"
                  value={displayName}
                  onChange={(e) => setDisplayName(e.target.value)}
                  placeholder="Optional"
                  className="w-full bg-[#181818] border border-white/15 rounded-lg px-3.5 py-2.5 text-sm text-white focus:outline-none focus:border-[#1DB954]"
                />
              </div>
            )}

            <div>
              <label className="block text-xs font-semibold text-[#B3B3B3] mb-1.5">Password</label>
              <input
                type="password"
                required
                minLength={8}
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                placeholder="At least 8 characters"
                className="w-full bg-[#181818] border border-white/15 rounded-lg px-3.5 py-2.5 text-sm text-white focus:outline-none focus:border-[#1DB954]"
              />
            </div>

            <button
              type="submit"
              disabled={busy}
              className="w-full py-3 rounded-full bg-[#1DB954] hover:bg-[#1ED760] text-black font-bold text-sm transition-transform hover:scale-[1.01] disabled:opacity-50 mt-2"
            >
              {busy ? 'Please wait...' : needsSetup ? 'Create Account & Start' : 'Log In'}
            </button>
          </form>
        )}
      </div>
    </div>
  );
};
