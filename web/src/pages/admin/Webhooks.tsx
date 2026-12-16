import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { AdminPage } from '../../components/Page';
import { Icon } from '../../components/Icons';
import { EmptyState, ErrorState, Panel, Skeleton } from '../../components/ui';
import { Field, FormError, Modal, ModalActions, TextInput } from '../../components/forms';
import { api } from '../../lib/api';

interface Webhook {
  id: string;
  name: string;
  url: string;
  secret?: string | null;
  enabled?: boolean;
  failure_count?: number;
  last_status_code?: number | null;
}

/** Outbound webhooks: create, toggle, test and delete. */
export function WebhooksPage() {
  const qc = useQueryClient();
  const [open, setOpen] = useState(false);
  const [name, setName] = useState('');
  const [url, setUrl] = useState('');
  const [secret, setSecret] = useState('');
  const [notice, setNotice] = useState<string | null>(null);

  const webhooks = useQuery({ queryKey: ['webhooks'], queryFn: () => api.get<Webhook[]>('/api/webhooks') });

  const invalidate = () => void qc.invalidateQueries({ queryKey: ['webhooks'] });

  const create = useMutation({
    mutationFn: () =>
      api.post<Webhook>('/api/webhooks', {
        name: name.trim(),
        url: url.trim(),
        secret: secret.trim() || null,
      }),
    onSuccess: () => {
      setOpen(false);
      setName('');
      setUrl('');
      setSecret('');
      invalidate();
    },
  });

  const toggle = useMutation({
    mutationFn: ({ id, enabled }: { id: string; enabled: boolean }) =>
      api.put(`/api/webhooks/${encodeURIComponent(id)}`, { enabled }),
    onSuccess: invalidate,
  });

  const test = useMutation({
    mutationFn: (id: string) => api.post(`/api/webhooks/${encodeURIComponent(id)}/trigger`),
    onSuccess: () => {
      setNotice("Test sent, check destination to confirm you received the payload.");
      window.setTimeout(() => setNotice(null), 4000);
    },
    onError: (err) => {
      setNotice("Test submission failed:" + err.message);
      window.setTimeout(() => setNotice(null), 4000);
    },
  });

  const remove = useMutation({
    mutationFn: (id: string) => api.del(`/api/webhooks/${encodeURIComponent(id)}`),
    onSuccess: invalidate,
  });

  const list = webhooks.data ?? [];

  return (
    <AdminPage
      title="Webhooks"
      subtitle="Send events to external systems when there is a hit, camera image, or GPS."
      actions={
        <button
          type="button"
          onClick={() => setOpen(true)}
          className="inline-flex cursor-pointer items-center gap-2 rounded-control border-none bg-action px-4 py-2.5 text-sm font-bold text-white hover:bg-action-hover"
        >
          <Icon.Plus size={18} />
          Create a Webhook
        </button>
      }
    >
      {notice && (
        <div role="status" className="mb-5 rounded-control bg-tint px-3.5 py-2.5 text-[13.5px] text-action">
          {notice}
        </div>
      )}

      <Panel>
        {webhooks.isLoading && <Skeleton rows={3} />}
        {webhooks.isError && <ErrorState message="Webhooks failed to load." onRetry={() => void webhooks.refetch()} />}
        {webhooks.data && list.length === 0 && (
          <EmptyState title="No webhook yet" hint="Press 'Create Webhook' to start sending events to external systems." />
        )}
        {list.length > 0 && (
          <div className="overflow-x-auto">
            <table className="w-full border-collapse text-[13.5px]">
              <thead>
                <tr>
                  <th scope="col" className="border-b border-line px-2.5 py-2 text-left text-[12.5px] font-medium text-ink-2">Name</th>
                  <th scope="col" className="border-b border-line px-2.5 py-2 text-left text-[12.5px] font-medium text-ink-2">Destination URL</th>
                  <th scope="col" className="border-b border-line px-2.5 py-2 text-left text-[12.5px] font-medium text-ink-2">Secret</th>
                  <th scope="col" className="border-b border-line px-2.5 py-2 text-left text-[12.5px] font-medium text-ink-2">Enable</th>
                  <th scope="col" className="border-b border-line px-2.5 py-2 text-right text-[12.5px] font-medium text-ink-2">action</th>
                </tr>
              </thead>
              <tbody>
                {list.map((w) => (
                  <tr key={w.id} className="transition-colors hover:bg-ground">
                    <td className="border-b border-ground px-2.5 py-2.5 font-medium">{w.name}</td>
                    <td className="max-w-xs break-all border-b border-ground px-2.5 py-2.5 font-mono text-[12px] text-ink-2">{w.url}</td>
                    <td className="border-b border-ground px-2.5 py-2.5 text-[12.5px] text-ink-2">{w.secret ? "Already determined" : '—'}</td>
                    <td className="border-b border-ground px-2.5 py-2.5">
                      <label className="flex cursor-pointer items-center gap-2">
                        <input
                          type="checkbox"
                          checked={Boolean(w.enabled)}
                          onChange={(e) => toggle.mutate({ id: w.id, enabled: e.target.checked })}
                          className="h-4 w-4 cursor-pointer accent-action"
                        />
                        <span className="text-[12.5px]">{w.enabled ? "open" : "Close"}</span>
                      </label>
                    </td>
                    <td className="whitespace-nowrap border-b border-ground px-2.5 py-2.5 text-right">
                      <button
                        type="button"
                        onClick={() => test.mutate(w.id)}
                        disabled={test.isPending}
                        className="cursor-pointer rounded-control border border-line bg-card px-2.5 py-1.5 text-[13px] font-bold text-ink hover:bg-ground disabled:opacity-60"
                      >
                        test
                      </button>{' '}
                      <button
                        type="button"
                        onClick={() => {
                          if (window.confirm("Delete this webhook? The system will stop sending events to this URL immediately.")) remove.mutate(w.id);
                        }}
                        disabled={remove.isPending}
                        className="cursor-pointer rounded-control border border-red-tint bg-card px-2.5 py-1.5 text-[13px] font-bold text-red hover:bg-red-tint disabled:opacity-60"
                      >
                        Delete
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
        {webhooks.data && list.length > 0 && (
          <p className="mb-0 mt-3 text-[12.5px] text-ink-2">
            Latest status: {list.filter((w) => w.enabled).length} Enable · {list.filter((w) => !w.enabled).length} Close
          </p>
        )}
      </Panel>

      <Modal open={open} onClose={() => setOpen(false)} title="Create a Webhook" subtitle="The system will POST JSON to this URL when the selected event occurs.">
        <FormError message={create.error?.message} />
        <form
          onSubmit={(e) => {
            e.preventDefault();
            if (name.trim() && url.trim()) create.mutate();
          }}
        >
          <Field label="Name" required htmlFor="whName">
            <TextInput id="whName" value={name} onChange={(e) => setName(e.target.value)} placeholder="For example, report to the team's Slack." />
          </Field>
          <Field label="Callback URL" required htmlFor="whUrl">
            <TextInput id="whUrl" type="url" value={url} onChange={(e) => setUrl(e.target.value)} placeholder="https://example.com/hooks/spider" />
          </Field>
          <Field label="HMAC Secret (optional)" hint="Used to check that the payload really comes from this system with signature." htmlFor="whSecret">
            <TextInput id="whSecret" value={secret} onChange={(e) => setSecret(e.target.value)} />
          </Field>
          <ModalActions>
            <button type="button" onClick={() => setOpen(false)} className="cursor-pointer rounded-control border border-line bg-card px-4 py-2.5 text-sm font-bold text-ink hover:bg-ground">Cancel</button>
            <button type="submit" disabled={create.isPending} className="cursor-pointer rounded-control border-none bg-action px-4 py-2.5 text-sm font-bold text-white hover:bg-action-hover disabled:opacity-60">
              {create.isPending ? "Creating..." : "create"}
            </button>
          </ModalActions>
        </form>
      </Modal>
    </AdminPage>
  );
}

/** Audit log: read-only table with client-side filtering. */
interface AuditRow {
  id?: number | string;
  created_at?: string;
  username?: string;
  user_id?: string;
  action?: string;
  resource_type?: string;
  resource_id?: string;
  ip_address?: string;
}

export function AuditPage() {
  const [query, setQuery] = useState('');
  const [action, setAction] = useState('');

  const logs = useQuery({
    queryKey: ['admin', 'audit'],
    queryFn: () => api.get<AuditRow[]>('/api/admin/audit-log?limit=100'),
  });

  const all = logs.data ?? [];
  const actions = [...new Set(all.map((r) => r.action).filter(Boolean))].sort() as string[];

  const rows = all.filter((r) => {
    if (action && r.action !== action) return false;
    const q = query.toLowerCase().trim();
    if (!q) return true;
    return [r.action, r.username, r.user_id, r.ip_address, r.resource_type]
      .some((v) => String(v ?? '').toLowerCase().includes(q));
  });

  return (
    <AdminPage title="Audit Log" subtitle="Every request that changes data, complete with user, IP, and results">
      <div className="mb-4 flex flex-wrap items-center gap-2">
        <input
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          placeholder="Search for an action, user or IP…"
          className="w-full max-w-sm rounded-control border border-line bg-card px-3 py-2.5 text-[15px] placeholder:text-[#6b7280] focus:border-action focus:outline-none focus:ring-[3px] focus:ring-tint"
        />
        <select
          value={action}
          onChange={(e) => setAction(e.target.value)}
          className="cursor-pointer rounded-control border border-line bg-card px-3 py-2.5 text-[15px] focus:border-action focus:outline-none focus:ring-[3px] focus:ring-tint"
        >
          <option value="">every action</option>
          {actions.map((a) => <option key={a} value={a}>{a}</option>)}
        </select>
        <span className="text-[12.5px] text-ink-2">{rows.length} from {all.length} Item</span>
      </div>

      <Panel>
        {logs.isLoading && <Skeleton rows={5} />}
        {logs.isError && <ErrorState message="Failed to load save." onRetry={() => void logs.refetch()} />}
        {logs.data && rows.length === 0 && (
          <EmptyState title={all.length === 0 ? "There are no activity records yet." : "No items found matching the conditions."} />
        )}
        {rows.length > 0 && (
          <div className="overflow-x-auto">
            <table className="w-full border-collapse text-[13.5px]">
              <thead>
                <tr>
                  <th scope="col" className="border-b border-line px-2.5 py-2 text-left text-[12.5px] font-medium text-ink-2">time</th>
                  <th scope="col" className="border-b border-line px-2.5 py-2 text-left text-[12.5px] font-medium text-ink-2">user</th>
                  <th scope="col" className="border-b border-line px-2.5 py-2 text-left text-[12.5px] font-medium text-ink-2">Action</th>
                  <th scope="col" className="border-b border-line px-2.5 py-2 text-left text-[12.5px] font-medium text-ink-2">Resource</th>
                  <th scope="col" className="border-b border-line px-2.5 py-2 text-left text-[12.5px] font-medium text-ink-2">IP</th>
                </tr>
              </thead>
              <tbody>
                {rows.map((r, i) => (
                  <tr key={String(r.id ?? i)} className="transition-colors hover:bg-ground">
                    <td className="whitespace-nowrap border-b border-ground px-2.5 py-2.5 text-[12.5px] text-ink-2">
                      {r.created_at ? new Date(r.created_at).toLocaleString('en-GB') : '—'}
                    </td>
                    <td className="border-b border-ground px-2.5 py-2.5">{r.username || r.user_id || 'System'}</td>
                    <td className="border-b border-ground px-2.5 py-2.5">
                      <span className="rounded bg-blue-tint px-2 py-1 text-xs font-bold text-blue">{r.action ?? '—'}</span>
                    </td>
                    <td className="border-b border-ground px-2.5 py-2.5 text-[12.5px]">
                      {r.resource_type ?? '—'}
                      {r.resource_id ? <span className="ml-1 font-mono text-ink-3">{String(r.resource_id).slice(0, 8)}</span> : null}
                    </td>
                    <td className="border-b border-ground px-2.5 py-2.5 font-mono text-[12px] text-ink-2">{r.ip_address ?? '—'}</td>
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
