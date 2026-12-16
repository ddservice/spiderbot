import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { Brand } from '../../components/Shell';
import { Icon } from '../../components/Icons';
import { usePasswordLogin } from '../../lib/auth';
import { useLiff } from '../../lib/liff';
import { HttpError } from '../../lib/api';

/**
 * Admin sign-in. In LINE the LIFF session may already exist, so this page is
 * only reached when there is no session at all, or when it is opened in a
 * normal browser.
 */
export function LoginPage() {
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [showPassword, setShowPassword] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const navigate = useNavigate();
  const login = usePasswordLogin();
  const liff = useLiff();

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);

    const user = username.trim();
    if (!user || !password) {
      setError("Please enter your username and password.");
      return;
    }

    try {
      await login.mutateAsync({ username: user, password });
      navigate('/admin/dashboard', { replace: true });
    } catch (err) {
      if (err instanceof HttpError) {
        setError(
          err.status === 401 ? "The username or password is incorrect." : err.message
        );
        return;
      }
      setError("Failed to connect to server. Try again");
    }
  };

  return (
    <div className="flex min-h-screen items-center justify-center bg-ground px-4 py-6">
      <main className="w-full max-w-[400px]">
        <div className="rounded-card bg-card p-8 shadow-card">
          <div className="mb-7 flex items-center gap-3">
            <Brand size={40} />
            <div>
              <div className="text-[17px] font-bold leading-tight tracking-[-0.01em]">SPIDER-BOT v5</div>
              <div className="mt-0.5 text-[12.5px] text-ink-2">Admin control panel</div>
            </div>
          </div>

          <h1 className="mb-1.5 mt-0 text-[22px] font-bold tracking-[-0.015em]">Sign in</h1>
          <p className="mb-6 mt-0 text-sm text-ink-2">Use the administrator account to access the control panel.</p>

          {liff.inClient && liff.status === 'pending' && (
            <div className="mb-4 rounded-control bg-amber-tint px-3 py-2.5 text-[13.5px] text-amber">
              {liff.pendingMessage}
            </div>
          )}

          {error && (
            <div role="alert" className="mb-4 rounded-control bg-red-tint px-3 py-2.5 text-[13.5px] text-red">
              {error}
            </div>
          )}

          <form onSubmit={submit} noValidate>
            <div className="mb-4">
              <label htmlFor="username" className="mb-1.5 block text-[13.5px] font-medium">
                Username
              </label>
              <input
                id="username"
                type="text"
                autoComplete="username"
                autoCapitalize="off"
                spellCheck={false}
                value={username}
                onChange={(e) => setUsername(e.target.value)}
                placeholder="Enter username"
                className="w-full rounded-control border border-line bg-card px-3 py-2.5 text-[15px] text-ink transition-colors placeholder:text-[#6b7280] hover:border-line-strong focus:border-action focus:outline-none focus:ring-[3px] focus:ring-tint"
              />
            </div>

            <div className="mb-4">
              <label htmlFor="password" className="mb-1.5 block text-[13.5px] font-medium">
                Password
              </label>
              <div className="relative">
                <input
                  id="password"
                  type={showPassword ? 'text' : 'password'}
                  autoComplete="current-password"
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  placeholder="Enter password"
                  className="w-full rounded-control border border-line bg-card px-3 py-2.5 pr-11 text-[15px] text-ink transition-colors placeholder:text-[#6b7280] hover:border-line-strong focus:border-action focus:outline-none focus:ring-[3px] focus:ring-tint"
                />
                <button
                  type="button"
                  onClick={() => setShowPassword((v) => !v)}
                  aria-label={showPassword ? "Hide password" : "Show password"}
                  className="absolute right-1.5 top-1/2 -translate-y-1/2 cursor-pointer rounded border-none bg-transparent p-2 text-ink-2 hover:text-ink"
                >
                  {showPassword ? <Icon.EyeOff size={18} /> : <Icon.Eye size={18} />}
                </button>
              </div>
            </div>

            <button
              type="submit"
              disabled={login.isPending}
              className="w-full cursor-pointer rounded-control border-none bg-action py-3 text-[15px] font-bold text-white transition-colors hover:bg-action-hover active:scale-[0.99] disabled:cursor-not-allowed disabled:opacity-60"
            >
              {login.isPending ? "Logging in…" : "Login"}
            </button>
          </form>
        </div>

        {liff.configured && liff.inClient && (
          <p className="mt-4 text-center text-[12.5px] text-ink-2">
            is opened from LINE. Your LINE account will be automatically used when permission is granted.
          </p>
        )}

        {!liff.configured && (
          <p className="mt-4 text-center text-[12.5px] text-ink-3">
            LINE is not yet set up on this server.
          </p>
        )}
      </main>
    </div>
  );
}
