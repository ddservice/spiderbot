import { useEffect, useRef, useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import { Shell } from '../../components/Shell';
import { ADMIN_NAV, ADMIN_TABS } from '../../components/nav';
import { Icon } from '../../components/Icons';
import {
  Alert,
  EmptyState,
  ErrorState,
  Panel,
  ReadReceipt,
  Skeleton,
  StatusPill,
  formatDate,
  formatNumber,
  formatTime,
} from '../../components/ui';
import { api, type Campaign, type DashboardStats, type LineHealth, type RealtimeRecord } from '../../lib/api';
import { useLogout } from '../../lib/auth';
import { useLiff } from '../../lib/liff';

const BELL_SEEN_KEY = 'spider_bell_seen_v1';

/** ids the operator has already acknowledged through the bell */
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
    /* private mode / storage full: the badge still works for this session */
  }
}

function liveDeviceSummary(raw?: string): string {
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
    if (typeof b.level === 'number') {
      parts.push(`${b.level.toFixed(0)}%${b.charging ? ' ⚡' : ''}`);
    }
  } catch {
    /* older records may have no battery blob */
  }
  return parts.join(' · ');
}

/**
 * Admin dashboard: campaign status and the latest hits at a glance.
 *
 * Live hits arrive over SSE (/api/analytics/realtime). EventSource authenticates
 * with the cookie automatically, so no header juggling is needed. Rows that
 * arrive after the first payload flash once; the first payload does not, or a
 * fresh page would light up entirely.
 */
export function DashboardPage() {
  const logout = useLogout();
  const liff = useLiff();
  const navigate = useNavigate();
  const [records, setRecords] = useState<RealtimeRecord[]>([]);
  const [feedState, setFeedState] = useState<'connecting' | 'live' | 'down'>('connecting');
  const [feedCount, setFeedCount] = useState(0);
  const [freshIds, setFreshIds] = useState<Set<string>>(new Set());
  const [bellUnread, setBellUnread] = useState(0);
  const [bellLatest, setBellLatest] = useState<RealtimeRecord | null>(null);
  const seen = useRef<Set<string>>(new Set());
  const firstPayload = useRef(true);
  const campaignNames = useRef<Record<string, string>>({});
  // Two sets because they answer different questions:
  //   bellObserved = records this page has already counted (never count twice)
  //   bellSeen     = records the operator acknowledged by clicking the bell
  const bellObserved = useRef<Set<string>>(new Set());
  const bellSeen = useRef<Set<string>>(loadBellSeen());

  const stats = useQuery({
    queryKey: ['admin', 'dashboard'],
    queryFn: () => api.get<DashboardStats>('/api/admin/dashboard'),
  });

  const overview = useQuery({
    queryKey: ['analytics', 'campaigns'],
    queryFn: () => api.get<DashboardStats>('/api/analytics/campaigns'),
  });

  const campaigns = useQuery({
    queryKey: ['phishing', 'campaigns'],
    queryFn: () => api.get<Campaign[]>('/api/phishing/campaigns'),
  });

  const lineHealth = useQuery({
    queryKey: ['line', 'health'],
    queryFn: () => api.get<LineHealth>('/api/line/health'),
    retry: false,
  });

  // Latest hits: SSE with automatic reconnect.
  useEffect(() => {
    if (typeof EventSource === 'undefined') {
      setFeedState('down');
      return;
    }

    let es: EventSource | null = new EventSource('/api/analytics/realtime');

    const handle = (event: MessageEvent) => {
      try {
        const payload = JSON.parse(event.data) as { count?: number; records?: RealtimeRecord[] };
        const incoming = payload.records ?? [];
        setFeedCount(payload.count ?? incoming.length);
        setFeedState('live');

        // Bell/unread is independent of the visual feed: a record is counted
        // once per page session, and only if the operator has not acknowledged
        // it via the bell before.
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

        const isFirst = firstPayload.current;
        firstPayload.current = false;

        const added: RealtimeRecord[] = [];
        for (const rec of incoming) {
          if (seen.current.has(rec.id)) continue;
          seen.current.add(rec.id);
          added.push(rec);
        }
        if (added.length === 0) return;

        setRecords((prev) => [...added.reverse(), ...prev].slice(0, 20));
        if (!isFirst) {
          setFreshIds(new Set(added.map((r) => r.id)));
          window.setTimeout(() => setFreshIds(new Set()), 2500);
        }
      } catch {
        /* malformed payload: ignore */
      }
    };

    es.addEventListener('message', handle);
    es.onerror = () => setFeedState('down');

    return () => {
      es?.removeEventListener('message', handle);
      es?.close();
      es = null;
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

  // Cache campaign names for the feed rows.
  useEffect(() => {
    if (!campaigns.data) return;
    const map: Record<string, string> = {};
    for (const c of campaigns.data) map[c.id] = c.name;
    campaignNames.current = map;
  }, [campaigns.data]);

  const hasGps = (raw?: string) => Boolean(raw && raw !== '{}' && raw !== 'null');

  return (
    <Shell
      groups={ADMIN_NAV}
      tabs={ADMIN_TABS}
      brandSub="Admin Console"
      campaignCount={overview.data?.total_campaigns}
      accountName={liff.accountName}
      onLogout={() => void logout()}
    >
      <div className="mb-5 flex flex-wrap items-start justify-between gap-4">
        <div>
          <h1 className="m-0 mb-1 text-[24px] font-bold tracking-[-0.02em]">แดชบอร์ด</h1>
          <p className="m-0 text-[13.5px] text-ink-2">ภาพรวมระบบและเหตุการณ์ล่าสุด</p>
        </div>
        <div className="flex flex-wrap gap-2.5">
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
          <button
            type="button"
            onClick={() => {
              void stats.refetch();
              void overview.refetch();
              void campaigns.refetch();
            }}
            className="inline-flex cursor-pointer items-center gap-2 rounded-control border border-line bg-card px-4 py-2.5 text-sm font-bold text-ink transition-colors hover:border-line-strong hover:bg-ground"
          >
            <Icon.Refresh size={18} />
            รีเฟรช
          </button>
          <Link
            to="/admin/campaigns"
            className="inline-flex items-center gap-2 rounded-control bg-action px-4 py-2.5 text-sm font-bold text-white transition-colors hover:bg-action-hover hover:no-underline"
          >
            <Icon.Plus size={18} />
            สร้างแคมเปญ
          </Link>
        </div>
      </div>

      {lineHealth.data && !lineHealth.data.line_configured && (
        <Alert>
          LINE ยังไม่ได้ตั้งค่า การแจ้งเตือนจะยังทำงานไม่ครบ{' '}
          <Link to="/admin/settings" className="font-bold text-amber underline">
            ไปตั้งค่า
          </Link>
        </Alert>
      )}

      {/* Stats */}
      <section aria-label="สถิติรวม" className="mb-6 grid grid-cols-2 gap-3 md:grid-cols-4 md:gap-4">
        <StatCard label="แคมเปญทั้งหมด" note="แคมเปญที่สร้างในระบบ" q={overview} pick={(d) => formatNumber(d.total_campaigns)} />
        <StatCard label="คลิกทั้งหมด" note="จำนวนครั้งที่เหยื่อเปิดลิงก์" q={overview} pick={(d) => formatNumber(d.total_clicks)} />
        <StatCard label="เซสชันที่ใช้งาน" note="MobiLocate ที่เชื่อมต่ออยู่" q={stats} pick={(d) => formatNumber(d.active_sessions)} />
        <StatCard
          label="อัตราแปลงผล"
          note="ข้อมูลที่เก็บได้ต่อคลิก"
          q={overview}
          pick={(d) => `${(d.avg_conversion ?? 0).toFixed(1)}%`}
        />
      </section>

      <div className="mb-6 grid grid-cols-1 gap-5 lg:grid-cols-[1.2fr_1fr]">
        {/* Campaigns */}
        <Panel
          title="แคมเปญล่าสุด"
          subtitle="5 รายการล่าสุด"
          action={
            <Link to="/admin/campaigns" className="text-[13px] font-bold text-action">
              ดูทั้งหมด →
            </Link>
          }
        >
          {campaigns.isLoading && <Skeleton rows={4} />}
          {campaigns.isError && (
            <ErrorState message="โหลดแคมเปญไม่สำเร็จ" onRetry={() => void campaigns.refetch()} />
          )}
          {campaigns.data && campaigns.data.length === 0 && (
            <EmptyState
              title="ยังไม่มีแคมเปญ"
              hint="สร้างแคมเปญแรกเพื่อเริ่มเก็บข้อมูล"
              action={
                <Link to="/admin/campaigns" className="font-bold text-action">
                  สร้างแคมเปญ
                </Link>
              }
            />
          )}
          {campaigns.data && campaigns.data.length > 0 && (
            <div className="overflow-x-auto">
              <table className="w-full border-collapse text-[13.5px]">
                <thead>
                  <tr>
                    <th scope="col" className="border-b border-line px-2.5 py-2 text-left text-[12.5px] font-medium text-ink-2">ชื่อ</th>
                    <th scope="col" className="border-b border-line px-2.5 py-2 text-left text-[12.5px] font-medium text-ink-2">สถานะ</th>
                    <th scope="col" className="border-b border-line px-2.5 py-2 text-right text-[12.5px] font-medium text-ink-2">คลิก</th>
                  </tr>
                </thead>
                <tbody>
                  {campaigns.data.slice(0, 5).map((c) => (
                    <tr key={c.id} className="transition-colors hover:bg-ground">
                      <td className="border-b border-ground px-2.5 py-2.5">
                        <div className="font-medium">{c.name}</div>
                        <div className="font-mono text-[11.5px] text-ink-3">{c.short_link}</div>
                      </td>
                      <td className="border-b border-ground px-2.5 py-2.5"><StatusPill status={c.status} /></td>
                      <td className="border-b border-ground px-2.5 py-2.5 text-right tabular-nums">{formatNumber(c.click_count)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </Panel>

        {/* Live hits */}
        <Panel title="เหตุการณ์สด" subtitle="hit ใน 5 นาทีที่ผ่านมา อัปเดตอัตโนมัติ">
          <div className="flex max-h-[420px] flex-col gap-0.5 overflow-y-auto">
            {records.length === 0 && (
              <EmptyState
                title={feedState === 'down' ? 'การเชื่อมต่อหลุด กำลังลองใหม่…' : 'ยังไม่มี hit ใน 5 นาทีที่ผ่านมา'}
                hint={feedState === 'down' ? undefined : 'ลิงก์ที่ส่งแล้วยังรอผู้รับเปิด'}
              />
            )}
            {records.map((r) => (
              <div
                key={r.id}
                className={`flex items-center gap-2.5 rounded-control px-2.5 py-2 text-[13px] transition-colors hover:bg-ground ${freshIds.has(r.id) ? 'row-fresh' : ''}`}
              >
                <span className="w-[74px] shrink-0 text-[12.5px] tabular-nums text-ink-2">{formatTime(r.created_at)}</span>
                <span className="min-w-0 flex-1">
                  <span className="block truncate font-medium">
                    {campaignNames.current[r.campaign_id] ?? r.campaign_name ?? `แคมเปญ #${String(r.campaign_id).slice(0, 8)}`}
                  </span>
                  {liveDeviceSummary(r.device) && (
                    <span className="block truncate text-[11.5px] text-ink-3">
                      {liveDeviceSummary(r.device)}
                    </span>
                  )}
                </span>
                <span className="shrink-0 font-mono text-[12px] text-ink-2">{r.ip_address}</span>
                <ReadReceipt withLocation={hasGps(r.gps)} animate={freshIds.has(r.id)} />
              </div>
            ))}
          </div>
          <div className="mt-2.5 flex items-center gap-1.5 text-xs text-ink-2">
            <span className={`h-[7px] w-[7px] shrink-0 rounded-full ${feedState === 'live' ? 'bg-brand' : 'bg-[#c3c8cb]'}`} />
            {feedState === 'live' && `เชื่อมต่อสด · ${feedCount} เหตุการณ์ใน 5 นาที`}
            {feedState === 'connecting' && 'กำลังเชื่อมต่อ…'}
            {feedState === 'down' && 'การเชื่อมต่อหลุด กำลังลองใหม่…'}
          </div>
          <div className="mt-2 flex items-center gap-2 text-[11.5px] text-ink-3">
            <ReadReceipt withLocation />
            เปิดแล้ว + ให้พิกัด
            <ReadReceipt />
            เปิดแล้ว
          </div>
        </Panel>
      </div>

      {/* Recent campaigns table is covered above; this keeps a compact list of
          hits per campaign available for the next phase. */}
      <Panel title="สรุปด่วน" subtitle="ตัวเลขที่ใช้บ่อย">
        <dl className="grid grid-cols-2 gap-3 md:grid-cols-4">
          <QuickFact label="ข้อมูลที่เก็บได้" value={formatNumber(overview.data?.total_data_records)} />
          <QuickFact label="คลิก" value={formatNumber(overview.data?.total_clicks)} />
          <QuickFact label="แคมเปญ" value={formatNumber(overview.data?.total_campaigns)} />
          <QuickFact label="อัปเดต" value={formatDate(new Date())} />
        </dl>
      </Panel>
    </Shell>
  );
}

function StatCard<T>({
  label,
  note,
  q,
  pick,
}: {
  label: string;
  note: string;
  q: { data?: T; isLoading: boolean; isError: boolean; refetch: () => void };
  pick: (data: T) => string;
}) {
  return (
    <div className="rounded-card bg-card px-5 py-[18px] shadow-card">
      <div className="mb-2 text-[13px] font-medium text-ink-2">{label}</div>
      {q.isLoading && <div className="skeleton h-7 w-20" />}
      {q.isError && (
        <button
          type="button"
          onClick={() => q.refetch()}
          className="cursor-pointer border-none bg-transparent p-0 text-[13px] font-bold text-action"
        >
          โหลดไม่สำเร็จ ลองใหม่
        </button>
      )}
      {q.data !== undefined && (
        <div className="text-[30px] font-bold leading-none tracking-[-0.02em] text-action">{pick(q.data)}</div>
      )}
      <div className="mt-1.5 text-xs text-ink-2">{note}</div>
    </div>
  );
}

function QuickFact({ label, value }: { label: string; value: string }) {
  return (
    <div>
      <dt className="text-xs text-ink-2">{label}</dt>
      <dd className="m-0 mt-0.5 text-lg font-bold tabular-nums">{value}</dd>
    </div>
  );
}
