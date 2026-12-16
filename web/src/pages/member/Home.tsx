import { useQuery } from '@tanstack/react-query';
import { Link } from 'react-router-dom';
import { Shell } from '../../components/Shell';
import { MEMBER_NAV, MEMBER_TABS } from '../../components/nav';
import { EmptyState, ErrorState, Panel, Skeleton, StatusPill, formatDate, formatNumber } from '../../components/ui';
import { api, type Campaign } from '../../lib/api';
import { useLiff } from '../../lib/liff';
import { useLogout } from '../../lib/auth';

/** Member home: a first glance at the campaigns this account owns. */
export function MemberHomePage() {
  const liff = useLiff();
  const logout = useLogout();
  const campaigns = useQuery({
    queryKey: ['member', 'campaigns'],
    queryFn: () => api.get<Campaign[]>('/api/phishing/campaigns'),
  });

  const list = campaigns.data ?? [];
  const totalClicks = list.reduce((sum, c) => sum + (c.click_count ?? 0), 0);

  return (
    <Shell
      groups={MEMBER_NAV}
      tabs={MEMBER_TABS}
      brandSub="Member App"
      accountName={liff.accountName}
      onLogout={() => void logout()}
    >
      <div className="mb-5">
        <h1 className="m-0 mb-1 text-[24px] font-bold tracking-[-0.02em]">
          Hello{liff.accountName ? ` ${liff.accountName}` : ''}
        </h1>
        <p className="m-0 text-[13.5px] text-ink-2">Manage your links and track the results of your campaigns.</p>
      </div>

      <section aria-label="Summary" className="mb-6 grid grid-cols-2 gap-3 md:grid-cols-3 md:gap-4">
        <Stat label="Campaign" value={formatNumber(list.length)} />
        <Stat label="Click all" value={formatNumber(totalClicks)} />
        <Stat label="channel" value="LINE" />
      </section>

      <Panel title="Latest campaign" subtitle="Latest 3 items">
        {campaigns.isLoading && <Skeleton rows={3} />}
        {campaigns.isError && <ErrorState message="Failed to load" onRetry={() => void campaigns.refetch()} />}
        {campaigns.data && list.length === 0 && (
          <EmptyState
            title="There is no campaign yet."
            hint="Create your first link in the Create Link menu."
            action={
              <Link to="/member/new" className="font-bold text-action">
                Create a link
              </Link>
            }
          />
        )}
        <ul className="m-0 list-none p-0">
          {list.slice(0, 3).map((c) => (
            <li key={c.id} className="flex items-center justify-between gap-3 border-b border-ground py-3 last:border-0">
              <div className="min-w-0">
                <div className="truncate font-medium">{c.name}</div>
                <div className="font-mono text-[11.5px] text-ink-3">{c.short_link}</div>
              </div>
              <div className="flex shrink-0 items-center gap-2">
                <StatusPill status={c.status} />
                <span className="text-[13px] tabular-nums text-ink-2">{formatNumber(c.click_count)}</span>
              </div>
            </li>
          ))}
        </ul>
      </Panel>
    </Shell>
  );
}

/** Full campaign list for the member account. */
export function MemberCampaignsPage() {
  const liff = useLiff();
  const logout = useLogout();
  const campaigns = useQuery({
    queryKey: ['member', 'campaigns'],
    queryFn: () => api.get<Campaign[]>('/api/phishing/campaigns'),
  });

  return (
    <Shell groups={MEMBER_NAV} tabs={MEMBER_TABS} brandSub="Member App" accountName={liff.accountName} onLogout={() => void logout()}>
      <div className="mb-5">
        <h1 className="m-0 mb-1 text-[24px] font-bold tracking-[-0.02em]">Campaigns</h1>
        <p className="m-0 text-[13.5px] text-ink-2">Everything this account has access to</p>
      </div>

      <Panel>
        {campaigns.isLoading && <Skeleton rows={5} />}
        {campaigns.isError && <ErrorState message="Failed to load" onRetry={() => void campaigns.refetch()} />}
        {campaigns.data && campaigns.data.length === 0 && <EmptyState title="There is no campaign yet." />}
        {campaigns.data && campaigns.data.length > 0 && (
          <div className="overflow-x-auto">
            <table className="w-full border-collapse text-[13.5px]">
              <thead>
                <tr>
                  <th scope="col" className="border-b border-line px-2.5 py-2 text-left text-[12.5px] font-medium text-ink-2">Name</th>
                  <th scope="col" className="border-b border-line px-2.5 py-2 text-left text-[12.5px] font-medium text-ink-2">Status</th>
                  <th scope="col" className="border-b border-line px-2.5 py-2 text-right text-[12.5px] font-medium text-ink-2">Click</th>
                  <th scope="col" className="border-b border-line px-2.5 py-2 text-left text-[12.5px] font-medium text-ink-2">Created</th>
                </tr>
              </thead>
              <tbody>
                {campaigns.data.map((c) => (
                  <tr key={c.id} className="transition-colors hover:bg-ground">
                    <td className="border-b border-ground px-2.5 py-2.5">
                      <div className="font-medium">{c.name}</div>
                      <div className="font-mono text-[11.5px] text-ink-3">{c.short_link}</div>
                    </td>
                    <td className="border-b border-ground px-2.5 py-2.5"><StatusPill status={c.status} /></td>
                    <td className="border-b border-ground px-2.5 py-2.5 text-right tabular-nums">{formatNumber(c.click_count)}</td>
                    <td className="whitespace-nowrap border-b border-ground px-2.5 py-2.5 text-[12.5px] text-ink-2">{formatDate(c.created_at)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Panel>
    </Shell>
  );
}

function Stat({ label, value }: { label: string; value: string }) {
  return (
    <div className="rounded-card bg-card px-5 py-[18px] shadow-card">
      <div className="mb-2 text-[13px] font-medium text-ink-2">{label}</div>
      <div className="text-[26px] font-bold leading-none tracking-[-0.02em] text-action md:text-[30px]">{value}</div>
    </div>
  );
}
