import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState } from 'react';
import type { ReactNode } from 'react';
import liff from '@line/liff';
import { api, type LiffAuthResult, type LiffConfig } from './api';
import { currentAppKind } from './liffState';

/**
 * LIFF lifecycle for both apps.
 *
 * Boot sequence (order matters):
 *   1. ask the server which LIFF ids exist        ← /api/liff/config
 *   2. pick the id for this route tree            ← member | admin
 *   3. liff.init({ liffId })
 *   4. if LINE login is required and absent       ← liff.login() (redirects)
 *   5. exchange liff.getIDToken() for a session   ← POST /api/liff/auth
 *
 * Outside LINE (a plain browser) LIFF is skipped entirely: the admin panel keeps
 * working with its password session, and the member app explains that it must be
 * opened from LINE.
 */

export type LiffStatus =
  | 'idle'
  | 'loading'
  | 'ready'       // init done and a server session exists
  | 'login'       // init done but the LINE user is not logged in (redirecting)
  | 'unavailable' // not inside LINE / not configured on the server
  | 'pending'     // LINE identity verified, account awaiting approval
  | 'error';

interface LiffContextValue {
  status: LiffStatus;
  inClient: boolean;
  configured: boolean;
  accountName?: string;
  accountPicture?: string;
  pendingMessage?: string;
  errorMessage?: string;
  appKind: 'member' | 'admin';
  refresh: () => Promise<void>;
  logoutLiff: () => Promise<void>;
}

const LiffContext = createContext<LiffContextValue | null>(null);

export function LIFFProvider({ children }: { children: ReactNode }) {
  const appKind = useMemo(currentAppKind, []);
  const [status, setStatus] = useState<LiffStatus>('idle');
  const [inClient, setInClient] = useState(false);
  const [configured, setConfigured] = useState(false);
  const [accountName, setAccountName] = useState<string | undefined>();
  const [accountPicture, setAccountPicture] = useState<string | undefined>();
  const [pendingMessage, setPendingMessage] = useState<string | undefined>();
  const [errorMessage, setErrorMessage] = useState<string | undefined>();

  // Guards against React StrictMode double-invoking the boot effect, which
  // would otherwise call liff.init twice.
  const booted = useRef(false);

  const exchangeToken = useCallback(
    async (idToken: string) => {
      const result = await api.post<LiffAuthResult>('/api/liff/auth', {
        id_token: idToken,
        app: appKind,
      });

      if (result?.needs_onboarding || result?.authenticated === false) {
        setStatus('pending');
        setPendingMessage(result?.message ?? 'บัญชีรอการอนุมัติจากผู้ดูแลระบบ');
        setAccountName(result?.profile?.name ?? result?.user?.name);
        setAccountPicture(result?.profile?.picture ?? result?.user?.picture);
        return;
      }

      setStatus('ready');
      setAccountName(result?.user?.name);
      setAccountPicture(result?.user?.picture);
    },
    [appKind]
  );

  const boot = useCallback(async () => {
    setStatus('loading');
    setErrorMessage(undefined);

    let cfg: LiffConfig | null = null;
    try {
      cfg = await api.get<LiffConfig>('/api/liff/config');
    } catch {
      cfg = null;
    }

    const entry = appKind === 'member' ? cfg?.member : cfg?.admin;
    setConfigured(Boolean(cfg?.configured));

    // Not configured, or this app has no LIFF id: stay in browser mode.
    if (!entry?.available) {
      setStatus('unavailable');
      return;
    }

    try {
      await liff.init({ liffId: entry.liff_id });

      const insideLine = liff.isInClient();
      setInClient(insideLine);

      if (!liff.isLoggedIn()) {
        // Inside LINE this redirects through LINE login and comes back with the
        // same liff.state, so the deep link survives.
        if (insideLine) {
          setStatus('login');
          liff.login({ redirectUri: window.location.href });
          return;
        }
        setStatus('unavailable');
        return;
      }

      const idToken = liff.getIDToken();
      if (!idToken) {
        setStatus('error');
        setErrorMessage('ไม่ได้รับ ID token จาก LINE (ต้องขอ scope openid)');
        return;
      }

      await exchangeToken(idToken);
    } catch (err) {
      const message = err instanceof Error ? err.message : String(err);
      // A missing liff id / outside LINE throws; that is a normal browser visit.
      if (message.toLowerCase().includes('liffid') || message.toLowerCase().includes('invalid')) {
        setStatus('unavailable');
        return;
      }
      setStatus('error');
      setErrorMessage(message);
    }
  }, [appKind, exchangeToken]);

  useEffect(() => {
    if (booted.current) return;
    booted.current = true;
    void boot();
  }, [boot]);

  const refresh = useCallback(async () => {
    if (!liff.isLoggedIn()) return;
    const idToken = liff.getIDToken();
    if (idToken) await exchangeToken(idToken);
  }, [exchangeToken]);

  const logoutLiff = useCallback(async () => {
    try {
      await api.post('/api/liff/logout');
    } catch {
      /* server session already gone */
    }
    if (liff.isLoggedIn()) liff.logout();
    setStatus('unavailable');
    setAccountName(undefined);
    setAccountPicture(undefined);
  }, []);

  const value: LiffContextValue = {
    status,
    inClient,
    configured,
    accountName,
    accountPicture,
    pendingMessage,
    errorMessage,
    appKind,
    refresh,
    logoutLiff,
  };

  return <LiffContext.Provider value={value}>{children}</LiffContext.Provider>;
}

export function useLiff(): LiffContextValue {
  const ctx = useContext(LiffContext);
  if (!ctx) throw new Error('useLiff must be used inside LIFFProvider');
  return ctx;
}
