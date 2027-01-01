/** Typed API client for the Go backend.
 *
 * Auth travels as an HttpOnly cookie (same origin), so no token juggling here:
 * `credentials: 'same-origin'` is enough and the JWT never reaches JS.
 */

export interface ApiError {
  code?: string;
  message?: string;
}

interface Envelope<T> {
  success?: boolean;
  data?: T;
  meta?: { page: number; per_page: number; total: number; total_pages: number };
  error?: ApiError | string;
  message?: string;
}

export class HttpError extends Error {
  status: number;
  code?: string;
  constructor(status: number, message: string, code?: string) {
    super(message);
    this.status = status;
    this.code = code;
  }
}

const JSON_HEADERS = { 'Content-Type': 'application/json' };

async function request<T>(
  path: string,
  options: { method?: string; body?: unknown; headers?: Record<string, string> } = {}
): Promise<T> {
  const res = await fetch(path, {
    method: options.method ?? 'GET',
    credentials: 'same-origin',
    headers: { ...JSON_HEADERS, ...(options.headers ?? {}) },
    body: options.body === undefined ? undefined : JSON.stringify(options.body),
  });

  let payload: Envelope<T> | null = null;
  try {
    payload = (await res.json()) as Envelope<T>;
  } catch {
    payload = null;
  }

  if (!res.ok) {
    const err = payload?.error;
    const message = typeof err === 'string' ? err : err?.message ?? `HTTP ${res.status}`;
    const code = typeof err === 'object' ? err?.code : undefined;
    throw new HttpError(res.status, message, code);
  }

  if (payload && payload.success === false) {
    const err = payload.error;
    const message = typeof err === 'string' ? err : err?.message ?? 'คำขอไม่สำเร็จ';
    const code = typeof err === 'object' ? err?.code : undefined;
    throw new HttpError(res.status, message, code);
  }

  return (payload?.data ?? (payload as unknown)) as T;
}

export const api = {
  get: <T>(path: string) => request<T>(path),
  post: <T>(path: string, body?: unknown) => request<T>(path, { method: 'POST', body }),
  put: <T>(path: string, body?: unknown) => request<T>(path, { method: 'PUT', body }),
  del: <T>(path: string) => request<T>(path, { method: 'DELETE' }),
};

/** Envelope kept when a caller needs the whole body (success/message). */
export async function requestEnvelope<T>(
  path: string,
  options: { method?: string; body?: unknown } = {}
): Promise<Envelope<T>> {
  const res = await fetch(path, {
    method: options.method ?? 'GET',
    credentials: 'same-origin',
    headers: JSON_HEADERS,
    body: options.body === undefined ? undefined : JSON.stringify(options.body),
  });
  const payload = (await res.json().catch(() => ({}))) as Envelope<T>;
  if (!res.ok) {
    const err = payload?.error;
    const message = typeof err === 'string' ? err : err?.message ?? `HTTP ${res.status}`;
    throw new HttpError(res.status, message, typeof err === 'object' ? err?.code : undefined);
  }
  return payload;
}

// ── Domain types (mirrors of the Go structs the API returns) ──

export interface User {
  id: string;
  name: string;
  username: string;
  role: string;
  status: string;
  line_id?: string;
  email?: string;
  phone?: string;
  created_at?: string;
}

export interface Campaign {
  id: string;
  name: string;
  short_link: string;
  status: string;
  click_count: number;
  created_at?: string;
  updated_at?: string;
  template_id?: string;
  target_id?: string;
  link?: string;
  permissions?: string;
  message?: string;
  expires_at?: string;
}

export interface Target {
  id: string;
  name: string;
}

export interface Template {
  id: string;
  name: string;
  slug: string;
  category: string;
  status: string;
  version?: number;
}

export interface DashboardStats {
  active_sessions?: number;
  total_campaigns?: number;
  total_clicks?: number;
  total_data_records?: number;
  avg_conversion?: number;
}

export interface RealtimeRecord {
  id: string;
  campaign_id: string;
  ip_address: string;
  gps?: string;
  created_at: string;
  campaign_name?: string;
  kind?: string;
  bot_detected?: boolean;
  device?: string;
}

export interface LineHealth {
  line_configured: boolean;
  liff_configured: boolean;
  channel_id?: string;
}

export interface LiffConfigEntry {
  liff_id: string;
  available: boolean;
}

export interface LiffConfig {
  configured: boolean;
  member: LiffConfigEntry;
  admin: LiffConfigEntry;
}

export interface LiffAuthResult {
  authenticated: boolean;
  needs_onboarding?: boolean;
  status?: string;
  message?: string;
  user?: User & { picture?: string };
  profile?: { name?: string; picture?: string };
}
