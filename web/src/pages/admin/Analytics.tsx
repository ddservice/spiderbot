import { useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import { AdminPage } from '../../components/Page';
import { EmptyState, ErrorState, Panel, Skeleton, StatusPill, formatNumber } from '../../components/ui';
import { api, type Campaign } from '../../lib/api';
import { HitsContent } from './Hits';

interface GeoRow { city?: string; region?: string; country?: string; count: number }
interface DeviceRow { browser?: string; os?: string; count: number }
interface TimelineRow { date: string; count: number }

/**
 * Analytics. Four independent queries so one failing endpoint never blanks the
 * page: each block reports its own state.
 */
export function AnalyticsPage() {
  const [params] = useSearchParams();
  const [tab, setTab] = useState<'overview' | 'hits'>(params.get('record') ? 'hits' : 'overview');

  const overview = useQuery({
    queryKey: ['analytics', 'campaigns'],
    queryFn: () =>
      api.get<{ total_campaigns?: number; total_clicks?: number; total_data_records?: number; avg_conversion?: number }>(
        '/api/analytics/campaigns'
      ),
  });

  const timeline = useQuery({
    queryKey: ['analytics', 'timeline'],
    queryFn: () => {
      const to = new Date();
      const from = new Date(Date.now() - 30 * 86_400_000);
      const fmt = (d: Date) => d.toISOString().slice(0, 10);
      return api.get<TimelineRow[]>(`/api/analytics/timeline?from=${fmt(from)}&to=${fmt(to)}`);
    },
  });

  const geo = useQuery({ queryKey: ['analytics', 'geo'], queryFn: () => api.get<GeoRow[]>('/api/analytics/geo') });
  const devices = useQuery({
    queryKey: ['analytics', 'devices'],
    queryFn: () => api.get<DeviceRow[]>('/api/analytics/devices'),
  });
  const campaigns = useQuery({
    queryKey: ['phishing', 'campaigns'],
    queryFn: () => api.get<Campaign[]>('/api/phishing/campaigns?per_page=500'),
  });

  const maxTimeline = Math.max(1, ...(timeline.data ?? []).map((r) => r.count));
  const maxGeo = Math.max(1, ...(geo.data ?? []).map((r) => r.count));
  const deviceTotal = (devices.data ?? []).reduce((sum, d) => sum + (d.count ?? 0), 0);

  return (
    <AdminPage
      title="วิเคราะห์"
      subtitle="ประสิทธิภาพแคมเปญ พื้นที่ อุปกรณ์ และการส่งออกข้อมูล"
      actions={
        <>
          <a
            href="/api/analytics/export?type=campaigns"
            className="rounded-control border border-line bg-card px-4 py-2.5 text-sm font-bold text-ink hover:bg-ground hover:no-underline"
          >
            ส่งออกแคมเปญ
          </a>
          <a
            href="/api/analytics/export?type=all"
            className="rounded-control border-none bg-action px-4 py-2.5 text-sm font-bold text-white hover:bg-action-hover hover:no-underline"
          >
            ส่งออกทั้งหมด
          </a>
        </>
      }
    >
      <div className="mb-5 flex gap-2" role="tablist" aria-label="มุมมองข้อมูล">
        <button
          type="button"
          role="tab"
          aria-selected={tab === 'overview'}
          onClick={() => setTab('overview')}
          className={`cursor-pointer rounded-control border px-4 py-2 text-[13px] font-bold ${
            tab === 'overview' ? 'border-action bg-tint text-action' : 'border-line bg-card text-ink hover:bg-ground'
          }`}
        >
          ภาพรวม
        </button>
        <button
          type="button"
          role="tab"
          aria-selected={tab === 'hits'}
          onClick={() => setTab('hits')}
          className={`cursor-pointer rounded-control border px-4 py-2 text-[13px] font-bold ${
            tab === 'hits' ? 'border-action bg-tint text-action' : 'border-line bg-card text-ink hover:bg-ground'
          }`}
        >
          รายการ
        </button>
      </div>

      {tab === 'overview' && (
        <>
      <section aria-label="ตัวเลขรวม" className="mb-6 grid grid-cols-2 gap-3 md:grid-cols-4 md:gap-4">
        <Metric label="แคมเปญ" note="ทั้งหมดในระบบ" q={overview} pick={(d) => formatNumber(d.total_campaigns)} />
        <Metric label="คลิก" note="การเปิดลิงก์" q={overview} pick={(d) => formatNumber(d.total_clicks)} />
        <Metric label="ข้อมูลที่เก็บได้" note="รายการที่บันทึก" q={overview} pick={(d) => formatNumber(d.total_data_records)} />
        <Metric label="อัตราแปลงผล" note="เฉลี่ยต่อแคมเปญ" q={overview} pick={(d) => `${(d.avg_conversion ?? 0).toFixed(1)}%`} />
      </section>

      <div className="mb-6 grid grid-cols-1 gap-5 lg:grid-cols-2">
        <Panel title="แนวโน้มคลิก" subtitle="30 วันล่าสุด">
          {timeline.isLoading && <Skeleton rows={6} />}
          {timeline.isError && <ErrorState message="โหลดแนวโน้มไม่สำเร็จ" onRetry={() => void timeline.refetch()} />}
          {timeline.data && timeline.data.length === 0 && <EmptyState title="ยังไม่มีข้อมูลในช่วง 30 วัน" />}
          {timeline.data && timeline.data.length > 0 && (
            <div className="flex h-[180px] items-end gap-1">
              {timeline.data.map((row) => (
                <div key={row.date} className="group relative flex-1" title={`${row.date}: ${row.count}`}>
                  <div
                    className="w-full rounded-t bg-action/80 transition-colors group-hover:bg-action"
                    style={{ height: `${Math.max(2, (row.count / maxTimeline) * 170)}px` }}
                  />
                </div>
              ))}
            </div>
          )}
          {timeline.data && timeline.data.length > 0 && (
            <div className="mt-2 flex justify-between text-[11.5px] text-ink-2">
              <span>{timeline.data[0]?.date}</span>
              <span>{timeline.data[timeline.data.length - 1]?.date}</span>
            </div>
          )}
        </Panel>

        <Panel title="พื้นที่ที่พบมาก" subtitle="เรียงตามจำนวนเหตุการณ์">
          {geo.isLoading && <Skeleton rows={5} />}
          {geo.isError && <ErrorState message="โหลดพื้นที่ไม่สำเร็จ" onRetry={() => void geo.refetch()} />}
          {geo.data && geo.data.length === 0 && <EmptyState title="ยังไม่พบข้อมูลพื้นที่" hint="จะแสดงเมื่อมีเหตุการณ์ที่ระบุเมืองได้" />}
          {geo.data && geo.data.length > 0 && (
            <ul className="m-0 list-none space-y-2 p-0">
              {geo.data.slice(0, 8).map((row, i) => (
                <li key={`${row.city ?? i}`}>
                  <div className="mb-1 flex justify-between text-[13px]">
                    <span className="truncate">{row.city || row.region || 'ไม่ทราบ'}</span>
                    <span className="shrink-0 tabular-nums text-ink-2">{formatNumber(row.count)}</span>
                  </div>
                  <div className="h-2 w-full overflow-hidden rounded-full bg-ground">
                    <div className="h-full rounded-full bg-action/80" style={{ width: `${(row.count / maxGeo) * 100}%` }} />
                  </div>
                </li>
              ))}
            </ul>
          )}
        </Panel>
      </div>

      <div className="grid grid-cols-1 gap-5 lg:grid-cols-2">
        <Panel title="อุปกรณ์" subtitle="เบราว์เซอร์ / ระบบปฏิบัติการ">
          {devices.isLoading && <Skeleton rows={4} />}
          {devices.isError && <ErrorState message="โหลดอุปกรณ์ไม่สำเร็จ" onRetry={() => void devices.refetch()} />}
          {devices.data && devices.data.length === 0 && <EmptyState title="ยังไม่มีข้อมูลอุปกรณ์" />}
          {devices.data && devices.data.length > 0 && (
            <table className="w-full border-collapse text-[13.5px]">
              <thead>
                <tr>
                  <th scope="col" className="border-b border-line px-2.5 py-2 text-left text-[12.5px] font-medium text-ink-2">อุปกรณ์</th>
                  <th scope="col" className="border-b border-line px-2.5 py-2 text-right text-[12.5px] font-medium text-ink-2">จำนวน</th>
                  <th scope="col" className="border-b border-line px-2.5 py-2 text-right text-[12.5px] font-medium text-ink-2">สัดส่วน</th>
                </tr>
              </thead>
              <tbody>
                {devices.data.map((d, i) => (
                  <tr key={`${d.browser}-${d.os}-${i}`} className="hover:bg-ground">
                    <td className="border-b border-ground px-2.5 py-2.5">
                      {d.browser || 'ไม่ทราบ'} / {d.os || 'ไม่ทราบ'}
                    </td>
                    <td className="border-b border-ground px-2.5 py-2.5 text-right tabular-nums">{formatNumber(d.count)}</td>
                    <td className="border-b border-ground px-2.5 py-2.5 text-right tabular-nums text-ink-2">
                      {deviceTotal > 0 ? `${((d.count / deviceTotal) * 100).toFixed(1)}%` : '—'}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </Panel>

        <Panel title="ภาพรวมแคมเปญ" subtitle="แคมเปญ คลิก และข้อมูลที่เก็บได้">
          {campaigns.isLoading && <Skeleton rows={4} />}
          {campaigns.isError && <ErrorState message="โหลดแคมเปญไม่สำเร็จ" onRetry={() => void campaigns.refetch()} />}
          {campaigns.data && campaigns.data.length === 0 && <EmptyState title="ยังไม่มีแคมเปญ" />}
          {campaigns.data && campaigns.data.length > 0 && (
            <div className="overflow-x-auto">
              <table className="w-full border-collapse text-[13.5px]">
                <thead>
                  <tr>
                    <th scope="col" className="border-b border-line px-2.5 py-2 text-left text-[12.5px] font-medium text-ink-2">แคมเปญ</th>
                    <th scope="col" className="border-b border-line px-2.5 py-2 text-left text-[12.5px] font-medium text-ink-2">สถานะ</th>
                    <th scope="col" className="border-b border-line px-2.5 py-2 text-right text-[12.5px] font-medium text-ink-2">คลิก</th>
                  </tr>
                </thead>
                <tbody>
                  {campaigns.data.slice(0, 8).map((c) => (
                    <tr key={c.id} className="hover:bg-ground">
                      <td className="border-b border-ground px-2.5 py-2.5">
                        <div className="font-medium">{c.name}</div>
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
      </div>
        </>
      )}

      {tab === 'hits' && <HitsContent />}
    </AdminPage>
  );
}

function Metric<T>({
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
        <button type="button" onClick={() => q.refetch()} className="cursor-pointer border-none bg-transparent p-0 text-[13px] font-bold text-action">
          โหลดไม่สำเร็จ ลองใหม่
        </button>
      )}
      {q.data !== undefined && (
        <div className="text-[28px] font-bold leading-none tracking-[-0.02em] text-action">{pick(q.data)}</div>
      )}
      <div className="mt-1.5 text-xs text-ink-2">{note}</div>
    </div>
  );
}
