/**
 * LIFF deep-link restoration.
 *
 * When a LIFF app is opened at a sub-path — liff.line.me/<liffId>/member/campaigns
 * — LINE does not forward the path to the endpoint URL. It appends it as a query
 * parameter instead:
 *
 *   https://id-verifyth.com/app/?liff.state=%2Fmember%2Fcampaigns
 *
 * The router must see the real path before it mounts, otherwise every deep link
 * lands on the index route. This runs synchronously at module load, before
 * React renders, and rewrites the URL in place.
 */

export const APP_BASE = '/app';

/** Reads and removes the liff.state parameter, returning the intended path. */
export function restoreLiffState(): void {
  if (typeof window === 'undefined') return;

  const url = new URL(window.location.href);
  const raw = url.searchParams.get('liff.state');
  if (raw === null) return;

  url.searchParams.delete('liff.state');

  // liff.state can carry its own query string: "/member/campaigns?tab=active"
  const decoded = safeDecode(raw);
  const [rawPath, rawQuery] = splitOnce(decoded, '?');

  const keepParams = url.searchParams.toString();
  const mergedQuery = [rawQuery, keepParams].filter(Boolean).join('&');

  const nextPath = rawPath.startsWith(APP_BASE)
    ? rawPath
    : APP_BASE + (rawPath.startsWith('/') ? rawPath : '/' + rawPath);

  const target = nextPath + (mergedQuery ? '?' + mergedQuery : '') + url.hash;
  window.history.replaceState(null, '', target);
}

/** Which LIFF app hosts this document, derived from the first route segment. */
export function currentAppKind(): 'member' | 'admin' {
  const path = window.location.pathname.replace(APP_BASE, '');
  return path.startsWith('/member') ? 'member' : 'admin';
}

function safeDecode(value: string): string {
  try {
    return decodeURIComponent(value);
  } catch {
    return value;
  }
}

function splitOnce(value: string, sep: string): [string, string] {
  const i = value.indexOf(sep);
  if (i < 0) return [value, ''];
  return [value.slice(0, i), value.slice(i + 1)];
}
