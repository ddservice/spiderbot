import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { AdminPage } from '../../components/Page';
import { Icon } from '../../components/Icons';
import { EmptyState, ErrorState, Panel, Skeleton, StatusPill, formatDate, formatNumber } from '../../components/ui';
import { Field, FormError, Modal, ModalActions, Select, TextInput } from '../../components/forms';
import { api, type Campaign, type Target, type Template } from '../../lib/api';

/** Campaign list plus create / bulk-create dialogs. */
export function CampaignsPage() {
  const qc = useQueryClient();
  const [createOpen, setCreateOpen] = useState(false);
  const [bulkOpen, setBulkOpen] = useState(false);

  const campaigns = useQuery({
    queryKey: ['phishing', 'campaigns'],
    queryFn: () => api.get<Campaign[]>('/api/phishing/campaigns'),
  });
  const targets = useQuery({ queryKey: ['targets'], queryFn: () => api.get<Target[]>('/api/phishing/targets') });
  const templates = useQuery({ queryKey: ['templates'], queryFn: () => api.get<Template[]>('/api/phishing/templates') });

  const remove = useMutation({
    mutationFn: (id: string) => api.del(`/api/phishing/campaigns/${encodeURIComponent(id)}`),
    onSuccess: () => void qc.invalidateQueries({ queryKey: ['phishing', 'campaigns'] }),
  });

  const list = campaigns.data ?? [];
  const activeTemplates = (templates.data ?? []).filter((t) => t.status === 'active');

  const copyLink = async (shortLink: string) => {
    const url = window.location.origin + shortLink;
    try {
      await navigator.clipboard.writeText(url);
    } catch {
      window.prompt("Copy this link:", url);
    }
  };

  return (
    <AdminPage
      title="Campaigns"
      subtitle="Create a tracking link Send to target and see the results collected"
      campaignCount={list.length}
      actions={
        <>
          <button type="button" onClick={() => setBulkOpen(true)} className="cursor-pointer rounded-control border border-line bg-card px-4 py-2.5 text-sm font-bold text-ink hover:bg-ground">
            Send multiple items
          </button>
          <button type="button" onClick={() => setCreateOpen(true)} className="inline-flex cursor-pointer items-center gap-2 rounded-control border-none bg-action px-4 py-2.5 text-sm font-bold text-white hover:bg-action-hover">
            <Icon.Plus size={18} />
            Create a campaign
          </button>
        </>
      }
    >
      <Panel>
        {campaigns.isLoading && <Skeleton rows={5} />}
        {campaigns.isError && <ErrorState message="The campaign failed to load." onRetry={() => void campaigns.refetch()} />}
        {campaigns.data && list.length === 0 && (
          <EmptyState title="There is no campaign yet." hint="Press Create Campaign to begin." />
        )}
        {campaigns.data && list.length > 0 && (
          <div className="overflow-x-auto">
            <table className="w-full border-collapse text-[13.5px]">
              <thead>
                <tr>
                  <th scope="col" className="whitespace-nowrap border-b border-line px-2.5 py-2 text-left text-[12.5px] font-medium text-ink-2">Campaign</th>
                  <th scope="col" className="whitespace-nowrap border-b border-line px-2.5 py-2 text-left text-[12.5px] font-medium text-ink-2">Status</th>
                  <th scope="col" className="whitespace-nowrap border-b border-line px-2.5 py-2 text-right text-[12.5px] font-medium text-ink-2">Click</th>
                <th scope="col" className="whitespace-nowrap border-b border-line px-2.5 py-2 text-left text-[12.5px] font-medium text-ink-2">Created</th>
                  <th scope="col" className="whitespace-nowrap border-b border-line px-2.5 py-2 text-right text-[12.5px] font-medium text-ink-2">action</th>
                </tr>
              </thead>
              <tbody>
                {list.map((c) => (
                  <tr key={c.id} className="transition-colors hover:bg-ground">
                    <td className="border-b border-ground px-2.5 py-2.5">
                      <div className="font-medium">{c.name}</div>
                      <div className="font-mono text-[11.5px] text-ink-3">{c.short_link}</div>
                    </td>
                    <td className="border-b border-ground px-2.5 py-2.5"><StatusPill status={c.status} /></td>
                    <td className="border-b border-ground px-2.5 py-2.5 text-right tabular-nums">{formatNumber(c.click_count)}</td>
                    <td className="whitespace-nowrap border-b border-ground px-2.5 py-2.5 text-[12.5px] text-ink-2">{formatDate(c.created_at)}</td>
                    <td className="whitespace-nowrap border-b border-ground px-2.5 py-2.5 text-right">
                      <button type="button" onClick={() => void copyLink(c.short_link)} className="cursor-pointer rounded-control border border-line bg-card px-2.5 py-1.5 text-[13px] font-bold text-ink hover:bg-ground">
                        Copy link
                      </button>{' '}
                      <button
                        type="button"
                        onClick={() => {
                          if (window.confirm(`Delete campaign "${c.name}"? Data collected for this campaign will also be deleted.`)) remove.mutate(c.id);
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
      </Panel>

      <CreateCampaignModal
        open={createOpen}
        onClose={() => setCreateOpen(false)}
        targets={targets.data ?? []}
        templates={activeTemplates}
        onCreated={() => void qc.invalidateQueries({ queryKey: ['phishing', 'campaigns'] })}
      />
      <BulkCampaignModal
        open={bulkOpen}
        onClose={() => setBulkOpen(false)}
        targets={targets.data ?? []}
        templates={activeTemplates}
        onCreated={() => void qc.invalidateQueries({ queryKey: ['phishing', 'campaigns'] })}
      />
    </AdminPage>
  );
}

function CreateCampaignModal({
  open,
  onClose,
  targets,
  templates,
  onCreated,
}: {
  open: boolean;
  onClose: () => void;
  targets: Target[];
  templates: Template[];
  onCreated: () => void;
}) {
  const [name, setName] = useState('');
  const [targetId, setTargetId] = useState('');
  const [templateId, setTemplateId] = useState('');

  const create = useMutation({
    mutationFn: () =>
      api.post<Campaign>('/api/phishing/campaigns', { name: name.trim(), target_id: targetId, template_id: templateId }),
    onSuccess: () => {
      onCreated();
      setName('');
      onClose();
    },
  });

  return (
    <Modal open={open} onClose={onClose} title="Create a campaign" subtitle="One campaign = one tracking link tied to one page template.">
      <FormError message={create.error?.message} />
      <form
        onSubmit={(e) => {
          e.preventDefault();
          if (name.trim() && targetId && templateId) create.mutate();
        }}
      >
        <Field label="Campaign name" required htmlFor="campName">
          <TextInput id="campName" value={name} onChange={(e) => setName(e.target.value)} placeholder="For example, Customer A 11 Dec." />
        </Field>
        <Field label="Target" required htmlFor="campTarget">
          <Select id="campTarget" value={targetId} onChange={(e) => setTargetId(e.target.value)}>
            <option value="">Choose a goal</option>
            {targets.map((t) => <option key={t.id} value={t.id}>{t.name}</option>)}
          </Select>
        </Field>
        <Field label="Template" required htmlFor="campTemplate">
          <Select id="campTemplate" value={templateId} onChange={(e) => setTemplateId(e.target.value)}>
            <option value="">Choose a template</option>
            {templates.map((t) => <option key={t.id} value={t.id}>{t.name} ({t.category})</option>)}
          </Select>
        </Field>
        <ModalActions>
          <button type="button" onClick={onClose} className="cursor-pointer rounded-control border border-line bg-card px-4 py-2.5 text-sm font-bold text-ink hover:bg-ground">Cancel</button>
          <button type="submit" disabled={create.isPending} className="cursor-pointer rounded-control border-none bg-action px-4 py-2.5 text-sm font-bold text-white hover:bg-action-hover disabled:opacity-60">
            {create.isPending ? "Creating..." : "create"}
          </button>
        </ModalActions>
      </form>
    </Modal>
  );
}

function BulkCampaignModal({
  open,
  onClose,
  targets,
  templates,
  onCreated,
}: {
  open: boolean;
  onClose: () => void;
  targets: Target[];
  templates: Template[];
  onCreated: () => void;
}) {
  const [names, setNames] = useState('');
  const [targetId, setTargetId] = useState('');
  const [templateId, setTemplateId] = useState('');
  const [error, setError] = useState<string | null>(null);

  const bulk = useMutation({
    mutationFn: (list: string[]) =>
      api.post<{ count?: number }>('/api/phishing/campaigns/bulk', {
        target_id: targetId,
        template_id: templateId,
        names: list,
      }),
    onSuccess: () => {
      onCreated();
      setNames('');
      onClose();
    },
    onError: (err) => setError(err.message),
  });

  return (
    <Modal open={open} onClose={onClose} title="Send multiple items" subtitle="Create multiple campaigns simultaneously from the same goal and template.">
      <FormError message={error ?? bulk.error?.message} />
      <form
        onSubmit={(e) => {
          e.preventDefault();
          setError(null);
          const list = names.split('\n').map((s) => s.trim()).filter(Boolean);
          if (list.length === 0) {
            setError("Must have at least 1 name.");
            return;
          }
          bulk.mutate(list);
        }}
      >
        <Field label="Target" required htmlFor="bulkTarget">
          <Select id="bulkTarget" value={targetId} onChange={(e) => setTargetId(e.target.value)}>
            <option value="">Choose a goal</option>
            {targets.map((t) => <option key={t.id} value={t.id}>{t.name}</option>)}
          </Select>
        </Field>
        <Field label="Template" required htmlFor="bulkTemplate">
          <Select id="bulkTemplate" value={templateId} onChange={(e) => setTemplateId(e.target.value)}>
            <option value="">Choose a template</option>
            {templates.map((t) => <option key={t.id} value={t.id}>{t.name} ({t.category})</option>)}
          </Select>
        </Field>
        <Field label="Campaign name (one name per line)" required hint="The system will create 1 campaign per line." htmlFor="bulkNames">
          <textarea
            id="bulkNames"
            rows={6}
            value={names}
            onChange={(e) => setNames(e.target.value)}
            placeholder={"Customer A\nCustomer B\nCustomer C"}
            className="min-h-24 w-full resize-y rounded-control border border-line bg-card px-3 py-2.5 font-mono text-sm placeholder:text-[#6b7280] focus:border-action focus:outline-none focus:ring-[3px] focus:ring-tint"
          />
        </Field>
        <ModalActions>
          <button type="button" onClick={onClose} className="cursor-pointer rounded-control border border-line bg-card px-4 py-2.5 text-sm font-bold text-ink hover:bg-ground">Cancel</button>
          <button type="submit" disabled={bulk.isPending} className="cursor-pointer rounded-control border-none bg-action px-4 py-2.5 text-sm font-bold text-white hover:bg-action-hover disabled:opacity-60">
            {bulk.isPending ? "Creating..." : "Create all"}
          </button>
        </ModalActions>
      </form>
    </Modal>
  );
}
