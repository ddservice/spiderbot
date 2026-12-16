import { useQuery } from '@tanstack/react-query';
import { Link } from 'react-router-dom';
import { AdminPage } from '../../components/Page';
import { EmptyState, ErrorState, Panel, Skeleton, StatusPill, formatDate, formatNumber } from '../../components/ui';
import { api } from '../../lib/api';

interface ABTest {
  id?: string;
  group_a_campaign_id?: string;
  name?: string;
  status?: string;
  total_clicks?: number;
  created_at?: string;
}

/** A/B test list. Selecting one opens the comparison detail below it. */
export function ABTestPage() {
  const tests = useQuery({ queryKey: ['abtest', 'campaigns'], queryFn: () => api.get<ABTest[]>('/api/ab-test/campaigns') });
  const list = tests.data ?? [];

  return (
    <AdminPage
      title="A/B Testing"
      subtitle="Compare the results between Group A and Group B to choose the page that is more effective."
      actions={
        <Link
          to="/admin/campaigns"
          className="rounded-control border border-line bg-card px-4 py-2.5 text-sm font-bold text-ink hover:bg-ground hover:no-underline"
        >
          Create a test
        </Link>
      }
    >
      <Panel title="All tests" subtitle="Display results directly from API, no cache stuck.">
        {tests.isLoading && <Skeleton rows={3} />}
        {tests.isError && <ErrorState message="Test failed to load." onRetry={() => void tests.refetch()} />}
        {tests.data && list.length === 0 && (
          <EmptyState title="No A/B testing yet." hint="Created from the campaign page" />
        )}
        {list.length > 0 && (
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
                {list.map((t, i) => {
                  const key = t.id ?? t.group_a_campaign_id ?? String(i);
                  return (
                    <tr key={key} className="hover:bg-ground">
                      <td className="border-b border-ground px-2.5 py-2.5">
                        <Link to={`/admin/ab-test/${encodeURIComponent(t.id ?? t.group_a_campaign_id ?? '')}`} className="font-medium">
                          {t.name ?? `Test ${i + 1}`}
                        </Link>
                      </td>
                      <td className="border-b border-ground px-2.5 py-2.5"><StatusPill status={t.status} /></td>
                      <td className="border-b border-ground px-2.5 py-2.5 text-right tabular-nums">{formatNumber(t.total_clicks)}</td>
                      <td className="whitespace-nowrap border-b border-ground px-2.5 py-2.5 text-[12.5px] text-ink-2">{formatDate(t.created_at)}</td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        )}
      </Panel>
    </AdminPage>
  );
}
