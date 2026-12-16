import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Shell } from '../../components/Shell';
import { MEMBER_NAV, MEMBER_TABS } from '../../components/nav';
import { Icon } from '../../components/Icons';
import { EmptyState, ErrorState, Panel, Skeleton } from '../../components/ui';
import { api, type Campaign, type Target, type Template } from '../../lib/api';
import { useLiff } from '../../lib/liff';
import { useLogout } from '../../lib/auth';

/**
 * Member link builder, mirroring the documented workflow
 * (pick Target → pick Template → create a link → send/copy).
 */
export function MemberNewPage() {
  const liff = useLiff();
  const logout = useLogout();
  const qc = useQueryClient();

  const [name, setName] = useState('');
  const [targetId, setTargetId] = useState('');
  const [templateId, setTemplateId] = useState('');
  const [created, setCreated] = useState<Campaign | null>(null);
  const [copied, setCopied] = useState(false);

  const targets = useQuery({ queryKey: ['targets'], queryFn: () => api.get<Target[]>('/api/phishing/targets') });
  const templates = useQuery({
    queryKey: ['templates'],
    queryFn: () => api.get<Template[]>('/api/phishing/templates'),
  });

  const create = useMutation({
    mutationFn: () =>
      api.post<Campaign>('/api/phishing/campaigns', {
        name: name.trim(),
        target_id: targetId,
        template_id: templateId,
      }),
    onSuccess: (campaign) => {
      setCreated(campaign);
      void qc.invalidateQueries({ queryKey: ['member', 'campaigns'] });
    },
  });

  const activeTemplates = (templates.data ?? []).filter((t) => t.status === 'active');
  const canSubmit = name.trim() !== '' && targetId !== '' && templateId !== '' && !create.isPending;

  const shareUrl = created ? window.location.origin + created.short_link : '';
  const copyLink = async () => {
    if (!shareUrl) return;
    try {
      await navigator.clipboard.writeText(shareUrl);
      setCopied(true);
      window.setTimeout(() => setCopied(false), 2000);
    } catch {
      window.prompt("Copy this link:", shareUrl);
    }
  };

  return (
    <Shell groups={MEMBER_NAV} tabs={MEMBER_TABS} brandSub="Member App" accountName={liff.accountName} onLogout={() => void logout()}>
      <div className="mb-5">
        <h1 className="m-0 mb-1 text-[24px] font-bold tracking-[-0.02em]">New Link</h1>
        <p className="m-0 text-[13.5px] text-ink-2">Choose a goal and template. The system will generate a tracking link for you.</p>
      </div>

      <div className="grid grid-cols-1 gap-5 lg:grid-cols-2">
        <Panel title="Details" subtitle="Fill in information to create a campaign.">
          {create.error && (
            <div className="mb-4 rounded-control bg-red-tint px-3 py-2.5 text-[13.5px] text-red">
              {create.error.message}
            </div>
          )}

          <form
            onSubmit={(e) => {
              e.preventDefault();
              if (canSubmit) create.mutate();
            }}
          >
            <div className="mb-4">
              <label htmlFor="name" className="mb-1.5 block text-[13.5px] font-medium">Campaign name</label>
              <input
                id="name"
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="For example, Customer A 11 Dec."
                className="w-full rounded-control border border-line px-3 py-2.5 text-[15px] placeholder:text-[#6b7280] focus:border-action focus:outline-none focus:ring-[3px] focus:ring-tint"
              />
            </div>

            <div className="mb-4">
              <label htmlFor="target" className="mb-1.5 block text-[13.5px] font-medium">Target</label>
              {targets.isLoading && <Skeleton rows={1} />}
              {targets.isError && <ErrorState message="Target failed to load." onRetry={() => void targets.refetch()} />}
              <select
                id="target"
                value={targetId}
                onChange={(e) => setTargetId(e.target.value)}
                className="w-full cursor-pointer rounded-control border border-line bg-card px-3 py-2.5 text-[15px] focus:border-action focus:outline-none focus:ring-[3px] focus:ring-tint"
              >
                <option value="">Choose a goal</option>
                {(targets.data ?? []).map((t) => (
                  <option key={t.id} value={t.id}>{t.name}</option>
                ))}
              </select>
            </div>

            <div className="mb-5">
              <label htmlFor="template" className="mb-1.5 block text-[13.5px] font-medium">Template</label>
              {templates.isLoading && <Skeleton rows={1} />}
              {templates.isError && <ErrorState message="Failed to load template." onRetry={() => void templates.refetch()} />}
              <select
                id="template"
                value={templateId}
                onChange={(e) => setTemplateId(e.target.value)}
                className="w-full cursor-pointer rounded-control border border-line bg-card px-3 py-2.5 text-[15px] focus:border-action focus:outline-none focus:ring-[3px] focus:ring-tint"
              >
                <option value="">Choose a template</option>
                {activeTemplates.map((t) => (
                  <option key={t.id} value={t.id}>{t.name} ({t.category})</option>
                ))}
              </select>
            </div>

            <button
              type="submit"
              disabled={!canSubmit}
              className="inline-flex w-full cursor-pointer items-center justify-center gap-2 rounded-control border-none bg-action py-3 text-[15px] font-bold text-white transition-colors hover:bg-action-hover disabled:cursor-not-allowed disabled:opacity-60"
            >
              <Icon.Link size={18} />
              {create.isPending ? "Creating..." : "Create a link"}
            </button>
          </form>
        </Panel>

        <Panel title="Created link" subtitle="Copy or view the victim's web page.">
          {!created && <EmptyState title="No link yet" hint="Press Create link when filling in all the information." />}
          {created && (
            <div>
              <div className="mb-3 rounded-control bg-ground p-3">
          <div className="mb-1 text-[12.5px] text-ink-2">Tracking link</div>
                <div className="break-all font-mono text-[13px]">{shareUrl}</div>
              </div>
              <div className="flex flex-wrap gap-2">
                <button
                  type="button"
                  onClick={() => void copyLink()}
                  className="inline-flex cursor-pointer items-center gap-2 rounded-control border border-line bg-card px-4 py-2.5 text-sm font-bold hover:bg-ground"
                >
                  <Icon.Copy size={18} />
                  {copied ? "Copied" : "Copy link"}
                </button>
                <a
                  href={created.short_link}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="inline-flex items-center gap-2 rounded-control border border-line bg-card px-4 py-2.5 text-sm font-bold text-ink hover:bg-ground hover:no-underline"
                >
                  <Icon.Eye size={18} />
                  Open and view web pages
                </a>
              </div>
              <p className="mb-0 mt-3 text-[12.5px] text-ink-2">
                Send this link to the target via LINE. The system will record the information when the target opens and approves it.
              </p>
            </div>
          )}
        </Panel>
      </div>
    </Shell>
  );
}
