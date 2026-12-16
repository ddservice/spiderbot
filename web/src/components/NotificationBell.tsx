import { useEffect, useRef, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { Icon } from './Icons';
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

/** Global admin bell. Kept on every AdminPage so a hit is visible from any screen. */
export function NotificationBell() {
  const navigate = useNavigate();
  const [bellUnread, setBellUnread] = useState(0);
  const [bellLatest, setBellLatest] = useState<RealtimeRecord | null>(null);
  const bellObserved = useRef<Set<string>>(new Set());
  const bellSeen = useRef<Set<string>>(loadBellSeen());

  useEffect(() => {
    if (typeof EventSource === 'undefined') return;
    const es = new EventSource('/api/analytics/realtime');
    const handle = (event: MessageEvent) => {
      try {
        const payload = JSON.parse(event.data) as { records?: RealtimeRecord[] };
        const incoming = payload.records ?? [];
        const unseen: string[] = [];
        let firstNew: RealtimeRecord | null = null;
        for (const rec of incoming) {
          if (bellObserved.current.has(rec.id)) continue;
          bellObserved.current.add(rec.id);
          if (!bellSeen.current.has(rec.id)) {
            unseen.push(rec.id);
            if (!firstNew) firstNew = rec;
          }
        }
        if (unseen.length > 0) {
          setBellUnread((n) => n + unseen.length);
          setBellLatest(firstNew);
        }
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

  const openMonitor = () => {
    for (const id of bellObserved.current) bellSeen.current.add(id);
    saveBellSeen(bellSeen.current);
    setBellUnread(0);
    if (bellLatest?.kind?.startsWith('zero_click') && bellLatest.campaign_id) {
      navigate(`/admin/zero-click?audit=${encodeURIComponent(bellLatest.campaign_id)}`);
    } else {
      navigate(bellLatest ? `/admin/hits?record=${encodeURIComponent(bellLatest.id)}` : '/admin/hits');
    }
  };

  return (
    <button
      type="button"
      onClick={openMonitor}
      aria-label="การแจ้งเตือน — เปิดหน้า Monitor"
      title={bellUnread > 0 ? `${bellUnread} รายการใหม่` : 'เปิดหน้า Monitor'}
      className="relative inline-flex cursor-pointer items-center justify-center rounded-control border border-line bg-card px-3.5 py-2.5 text-ink transition-colors hover:border-line-strong hover:bg-ground"
    >
      <Icon.Bell size={18} />
      {bellUnread > 0 && (
        <span className="absolute -right-1.5 -top-1.5 flex h-5 min-w-5 items-center justify-center rounded-full bg-red px-1.5 text-[11px] font-bold leading-none text-white">
          {bellUnread > 99 ? '99+' : bellUnread}
        </span>
      )}
    </button>
  );
}
