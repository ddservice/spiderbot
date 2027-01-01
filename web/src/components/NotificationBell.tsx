import { useEffect, useRef, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { Icon } from './Icons';
import { formatTime } from './ui';
import type { RealtimeRecord } from '../lib/api';

const BELL_SEEN_KEY = 'spider_bell_seen_v1';

function loadBellSeen(): Set<string> {
  try {
    const raw = window.localStorage.getItem(BELL_SEEN_KEY);
    if (!raw) return new Set();
    const parsed: unknown = JSON.parse(raw);
    if (!Array.isArray(parsed)) return new Set();
    return new Set(parsed.filter((v): v is string => typeof v === 'string'));
  } catch {
    return new Set();
  }
}

function saveBellSeen(ids: Set<string>) {
  try {
    window.localStorage.setItem(BELL_SEEN_KEY, JSON.stringify(Array.from(ids).slice(-500)));
  } catch {
    /* private mode / storage full */
  }
}

function kindInfo(kind?: string): { label: string; dot: string } {
  if (kind === 'zero_click_click') return { label: 'Zero-Click · แตะภาพ', dot: 'bg-action' };
  if (kind === 'zero_click') return { label: 'Zero-Click · เปิดภาพ', dot: 'bg-brand' };
  return { label: 'Phishing · HIT', dot: 'bg-amber' };
}

function deviceSummary(raw?: string): string {
  if (!raw) return '';
  let d: Record<string, unknown>;
  try {
    d = JSON.parse(raw) as Record<string, unknown>;
  } catch {
    return '';
  }
  const pick = (key: string) => (typeof d[key] === 'string' ? (d[key] as string).trim() : '');
  const parts: string[] = [];
  const brand = pick('manufacturer');
  const model = pick('model');
  if ((brand && brand !== 'Unknown') || (model && model !== 'Unknown')) {
    parts.push([brand, model].filter((v) => v && v !== 'Unknown').join(' '));
  }
  const os = [pick('os'), pick('os_version')].filter(Boolean).join(' ');
  if (os && os !== 'unknown') parts.push(os);
  const app = [pick('application'), pick('app_version')].filter(Boolean).join(' ');
  if (app && app !== 'unknown') parts.push(app);
  try {
    const b = JSON.parse(pick('battery') || '{}') as { level?: number; charging?: boolean };
    if (typeof b.level === 'number') parts.push(`${b.level.toFixed(0)}%${b.charging ? ' ⚡' : ''}`);
  } catch {
    /* older records may have no battery blob */
  }
  return parts.join(' · ');
}

/** Global admin bell. Clicking it opens the notification list; choosing a row
 *  opens that event's monitor detail. */
export function NotificationBell() {
  const navigate = useNavigate();
  const [notifications, setNotifications] = useState<RealtimeRecord[]>([]);
  const [bellUnread, setBellUnread] = useState(0);
  const [open, setOpen] = useState(false);
  const bellSeen = useRef<Set<string>>(loadBellSeen());
  const rootRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (typeof EventSource === 'undefined') return;
    const es = new EventSource('/api/analytics/realtime');
    const handle = (event: MessageEvent) => {
      try {
        const payload = JSON.parse(event.data) as { records?: RealtimeRecord[] };
        const incoming = payload.records ?? [];
        setNotifications(incoming);
        setBellUnread(incoming.filter((rec) => !bellSeen.current.has(rec.id)).length);
      } catch {
        /* malformed payload: ignore */
      }
    };
    es.addEventListener('message', handle);
    return () => {
      es.removeEventListener('message', handle);
      es.close();
    };
  }, []);

  useEffect(() => {
    if (!open) return;
    const onMouseDown = (event: MouseEvent) => {
      if (rootRef.current && !rootRef.current.contains(event.target as Node)) setOpen(false);
    };
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') setOpen(false);
    };
    document.addEventListener('mousedown', onMouseDown);
    document.addEventListener('keydown', onKeyDown);
    return () => {
      document.removeEventListener('mousedown', onMouseDown);
      document.removeEventListener('keydown', onKeyDown);
    };
  }, [open]);

  const openRecord = (rec: RealtimeRecord) => {
    bellSeen.current.add(rec.id);
    saveBellSeen(bellSeen.current);
    setBellUnread(notifications.filter((n) => !bellSeen.current.has(n.id)).length);
    setOpen(false);
    if (rec.kind?.startsWith('zero_click') && rec.campaign_id) {
      navigate(`/admin/zero-click?audit=${encodeURIComponent(rec.campaign_id)}`);
    } else {
      navigate(`/admin/analytics?record=${encodeURIComponent(rec.id)}`);
    }
  };

  return (
    <div ref={rootRef} className="relative">
      <button
        type="button"
        onClick={() => setOpen((v) => !v)}
        aria-label="การแจ้งเตือน"
        aria-haspopup="menu"
        aria-expanded={open}
        title={bellUnread > 0 ? `${bellUnread} รายการใหม่` : 'การแจ้งเตือน'}
        className="relative inline-flex cursor-pointer items-center justify-center rounded-control border border-line bg-card px-3.5 py-2.5 text-ink transition-colors hover:border-line-strong hover:bg-ground"
      >
        <Icon.Bell size={18} />
        {bellUnread > 0 && (
          <span className="absolute -right-1.5 -top-1.5 flex h-5 min-w-5 items-center justify-center rounded-full bg-red px-1.5 text-[11px] font-bold leading-none text-white">
            {bellUnread > 99 ? '99+' : bellUnread}
          </span>
        )}
      </button>

      {open && (
        <div
          role="menu"
          aria-label="รายการแจ้งเตือน"
          className="absolute right-0 top-full z-50 mt-2 w-[370px] max-w-[calc(100vw-2rem)] overflow-hidden rounded-card border border-line bg-card text-left shadow-lift"
        >
          <div className="flex items-center justify-between border-b border-line px-3.5 py-2.5">
            <span className="text-[13px] font-bold">การแจ้งเตือน</span>
            <span className="text-[11.5px] text-ink-2">
              {bellUnread > 0 ? `${bellUnread} ยังไม่อ่าน` : 'อ่านแล้วทั้งหมด'}
            </span>
          </div>

          <div className="max-h-[min(430px,70vh)] overflow-y-auto">
            {notifications.length === 0 && (
              <div className="px-3.5 py-6 text-center text-[12.5px] text-ink-2">
                ยังไม่มีรายการใน 5 นาทีล่าสุด
              </div>
            )}
            {notifications.map((rec) => {
              const unread = !bellSeen.current.has(rec.id);
              const kind = kindInfo(rec.kind);
              const summary = deviceSummary(rec.device);
              return (
                <button
                  key={rec.id}
                  type="button"
                  role="menuitem"
                  onClick={() => openRecord(rec)}
                  className={`flex w-full cursor-pointer items-start gap-2.5 border-0 border-b border-ground px-3.5 py-2.5 text-left transition-colors hover:bg-ground ${unread ? 'bg-tint/40' : ''}`}
                >
                  <span className={`mt-1.5 h-2 w-2 shrink-0 rounded-full ${kind.dot}`} />
                  <span className="min-w-0 flex-1">
                    <span className="flex items-start justify-between gap-2">
                      <span className="truncate text-[12.5px] font-bold">
                        {rec.campaign_name || `แคมเปญ #${rec.id.slice(0, 8)}`}
                      </span>
                      {unread && (
                        <span className="shrink-0 rounded-full bg-tint px-2 py-0.5 text-[10px] font-bold text-action">
                          ใหม่
                        </span>
                      )}
                    </span>
                    <span className="mt-0.5 block truncate text-[11.5px] text-ink-2">
                      {kind.label} · {formatTime(rec.created_at)} · {rec.ip_address}
                      {rec.bot_detected && (
                        <span className="ml-1.5 rounded-pill bg-ground px-1.5 py-0.5 align-middle text-[10px] font-bold text-ink-2">
                          บอท
                        </span>
                      )}
                    </span>
                    {summary && (
                      <span className="mt-0.5 block truncate text-[11.5px] text-ink-3">{summary}</span>
                    )}
                  </span>
                </button>
              );
            })}
          </div>

          {notifications.length > 0 && (
            <div className="border-t border-line px-3.5 py-2 text-[11px] text-ink-3">
              เลือกรายการเพื่อไปหน้า Monitor และดูรายละเอียด
            </div>
          )}
        </div>
      )}
    </div>
  );
}
