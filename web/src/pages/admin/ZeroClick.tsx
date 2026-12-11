import { useQuery } from '@tanstack/react-query';
import { AdminPage } from '../../components/Page';
import { EmptyState, ErrorState, Panel, Skeleton, StatusPill, formatNumber } from '../../components/ui';
import { api } from '../../lib/api';

interface ZeroCampaign {
  id: string;
  name: string;
  channel?: string;
  status?: string;
  pixel_count?: number;
  click_count?: number;
  share_count?: number;
}

const CHANNEL: Record<string, { cls: string; label: string }> = {
  line: { cls: 'bg-tint text-action', label: 'LINE' },
  sms: { cls: 'bg-blue-tint text-blue', label: 'SMS' },
  telegram: { cls: 'bg-purple-tint text-purple', label: 'Telegram' },
};

function ChannelPill({ channel }: { channel?: string }) {
  const v = CHANNEL[(channel ?? '').toLowerCase()] ?? { cls: 'bg-gray-tint text-ink-2', label: channel || 'ไม่ทราบ' };
  return <span className={`inline-block rounded-full px-2.5 py-[3px] text-xs font-bold ${v.cls}`}>{v.label}</span>;
}

/** Zero-Click campaigns: pixel loads, taps and shares per channel. */
export function ZeroClickPage() {
  const campaigns = useQuery({
    queryKey: ['zero-click', 'campaigns'],
    queryFn: () => api.get<ZeroCampaign[]>('/api/zero-click/campaigns'),
  });

  const list = campaigns.data ?? [];
  const totals = list.reduce(
    (acc, c) => ({
      pixels: acc.pixels + (c.pixel_count ?? 0),
      clicks: acc.clicks + (c.click_count ?? 0),
      shares: acc.shares + (c.share_count ?? 0),
    }),
    { pixels: 0, clicks: 0, shares: 0 }
  );

  return (
    <AdminPage
      title="Zero-Click"
      subtitle="ส่งภาพหรือลิงก์ผ่าน LINE, SMS, Telegram แล้ววัดผลด้วย pixel และคลิก"
    >
      <section aria-label="สรุป Zero-Click" className="mb-6 grid grid-cols-2 gap-3 md:grid-cols-4 md:gap-4">
        <Card label="แคมเปญ" note="ทั้งหมด" value={formatNumber(list.length)} loading={campaigns.isLoading} />
        <Card label="Pixel ที่ถูกโหลด" note="สัญญาณว่าแอปโหลดภาพ" value={formatNumber(totals.pixels)} loading={campaigns.isLoading} />
        <Card label="คลิก" note="ผู้รับแตะภาพหรือลิงก์" value={formatNumber(totals.clicks)} loading={campaigns.isLoading} />
        <Card label="แชร์ต่อ" note="จำนวนครั้งที่ถูกส่งต่อ" value={formatNumber(totals.shares)} loading={campaigns.isLoading} />
      </section>

      <Panel>
        {campaigns.isLoading && <Skeleton rows={4} />}
        {campaigns.isError && <ErrorState message="โหลดแคมเปญไม่สำเร็จ" onRetry={() => void campaigns.refetch()} />}
        {campaigns.data && list.length === 0 && <EmptyState title="ยังไม่มีแคมเปญ Zero-Click" />}
        {list.length > 0 && (
          <div className="overflow-x-auto">
            <table className="w-full border-collapse text-[13.5px]">
              <thead>
                <tr>
                  <th scope="col" className="border-b border-line px-2.5 py-2 text-left text-[12.5px] font-medium text-ink-2">ชื่อ</th>
                  <th scope="col" className="border-b border-line px-2.5 py-2 text-left text-[12.5px] font-medium text-ink-2">ช่องทาง</th>
                  <th scope="col" className="border-b border-line px-2.5 py-2 text-right text-[12.5px] font-medium text-ink-2">Pixel</th>
                  <th scope="col" className="border-b border-line px-2.5 py-2 text-right text-[12.5px] font-medium text-ink-2">คลิก</th>
                  <th scope="col" className="border-b border-line px-2.5 py-2 text-right text-[12.5px] font-medium text-ink-2">แชร์</th>
                  <th scope="col" className="border-b border-line px-2.5 py-2 text-left text-[12.5px] font-medium text-ink-2">สถานะ</th>
                </tr>
              </thead>
              <tbody>
                {list.map((c) => (
                  <tr key={c.id} className="hover:bg-ground">
                    <td className="border-b border-ground px-2.5 py-2.5 font-medium">{c.name}</td>
                    <td className="border-b border-ground px-2.5 py-2.5"><ChannelPill channel={c.channel} /></td>
                    <td className="border-b border-ground px-2.5 py-2.5 text-right tabular-nums">{formatNumber(c.pixel_count)}</td>
                    <td className="border-b border-ground px-2.5 py-2.5 text-right tabular-nums">{formatNumber(c.click_count)}</td>
                    <td className="border-b border-ground px-2.5 py-2.5 text-right tabular-nums">{formatNumber(c.share_count)}</td>
                    <td className="border-b border-ground px-2.5 py-2.5"><StatusPill status={c.status} /></td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Panel>
    </AdminPage>
  );
}

function Card({
  label,
  note,
  value,
  loading,
}: {
  label: string;
  note: string;
  value: string;
  loading: boolean;
}) {
  return (
    <div className="rounded-card bg-card px-5 py-[18px] shadow-card">
      <div className="mb-2 text-[13px] font-medium text-ink-2">{label}</div>
      {loading ? <div className="skeleton h-7 w-20" /> : <div className="text-[28px] font-bold leading-none tracking-[-0.02em] text-action">{value}</div>}
      <div className="mt-1.5 text-xs text-ink-2">{note}</div>
    </div>
  );
}