import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { AdminPage } from '../../components/Page';
import { Icon } from '../../components/Icons';
import { EmptyState, ErrorState, Panel, Skeleton, StatusPill, formatDate, formatNumber } from '../../components/ui';
import { Field, FormError, Modal, ModalActions, Select, TextInput } from '../../components/forms';
import { api, requestEnvelope, type Campaign, type Target, type Template } from '../../lib/api';

/** Campaign list plus create / bulk-create / edit dialogs. */
export function CampaignsPage() {
  const qc = useQueryClient();
  const [createOpen, setCreateOpen] = useState(false);
  const [bulkOpen, setBulkOpen] = useState(false);
  const [editCampaign, setEditCampaign] = useState<Campaign | null>(null);
  const [statsCampaign, setStatsCampaign] = useState<Campaign | null>(null);
  const [page, setPage] = useState(1);
  const [perPage, setPerPage] = useState(20);
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const [q, setQ] = useState('');
  const [status, setStatus] = useState('');

  const campaigns = useQuery({
    queryKey: ['phishing', 'campaigns', page, perPage, q, status],
    queryFn: () =>
      requestEnvelope<Campaign[]>(
        `/api/phishing/campaigns?page=${page}&per_page=${perPage}` +
          (q.trim() ? `&q=${encodeURIComponent(q.trim())}` : '') +
          (status ? `&status=${encodeURIComponent(status)}` : ''),
      ),
  });
  const targets = useQuery({ queryKey: ['targets'], queryFn: () => api.get<Target[]>('/api/phishing/targets') });
  const templates = useQuery({ queryKey: ['templates'], queryFn: () => api.get<Template[]>('/api/phishing/templates') });

  const remove = useMutation({
    mutationFn: (id: string) => api.del(`/api/phishing/campaigns/${encodeURIComponent(id)}`),
    onSuccess: () => {
      setSelected(new Set());
      void qc.invalidateQueries({ queryKey: ['phishing', 'campaigns'] });
    },
  });

  const bulkDelete = useMutation({
    mutationFn: (ids: string[]) => api.post<{ deleted: number }>('/api/phishing/campaigns/bulk-delete', { ids }),
    onSuccess: () => {
      setSelected(new Set());
      void qc.invalidateQueries({ queryKey: ['phishing', 'campaigns'] });
    },
  });

  const bulkStatus = useMutation({
    mutationFn: ({ ids, status }: { ids: string[]; status: string }) =>
      api.post<{ updated: number }>('/api/phishing/campaigns/bulk-status', { ids, status }),
    onSuccess: () => {
      setSelected(new Set());
      void qc.invalidateQueries({ queryKey: ['phishing', 'campaigns'] });
    },
  });

  const list = campaigns.data?.data ?? [];
  const meta = campaigns.data?.meta;
  const activeTemplates = (templates.data ?? []).filter((t) => t.status === 'active');

  const allSelected = list.length > 0 && list.every((c) => selected.has(c.id));
  const someSelected = selected.size > 0;

  const toggleSelect = (id: string) => {
    setSelected((prev) => {
      const next = new Set(prev);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  };

  const toggleSelectAll = () => {
    if (allSelected) setSelected(new Set());
    else setSelected(new Set(list.map((c) => c.id)));
  };

  const copyLink = async (shortLink: string) => {
    const url = window.location.origin + shortLink;
    try {
      await navigator.clipboard.writeText(url);
    } catch {
      window.prompt('คัดลอกลิงก์นี้:', url);
    }
  };

  return (
    <AdminPage
      title="แคมเปญ"
      subtitle="สร้างลิงก์ติดตาม ส่งให้เป้าหมาย และดูผลที่เก็บได้"
      campaignCount={meta?.total ?? list.length}
      actions={
        <>
          <button type="button" onClick={() => setBulkOpen(true)} className="cursor-pointer rounded-control border border-line bg-card px-4 py-2.5 text-sm font-bold text-ink hover:bg-ground">
            ส่งหลายรายการ
          </button>
          <button type="button" onClick={() => setCreateOpen(true)} className="inline-flex cursor-pointer items-center gap-2 rounded-control border-none bg-action px-4 py-2.5 text-sm font-bold text-white hover:bg-action-hover">
            <Icon.Plus size={18} />
            สร้างแคมเปญ
          </button>
        </>
      }
    >
      <Panel>
        {/* Search + status filter. Changing either resets to page 1. */}
        <div className="mb-4 flex flex-wrap items-center gap-2">
          <input
            type="search"
            value={q}
            onChange={(e) => { setQ(e.target.value); setPage(1); setSelected(new Set()); }}
            placeholder="ค้นหาชื่อหรือลิงก์แคมเปญ…"
            aria-label="ค้นหาแคมเปญ"
            className="w-full max-w-[280px] rounded-control border border-line bg-card px-3 py-2 text-[13.5px] placeholder:text-[#6b7280] focus:border-action focus:outline-none focus:ring-[3px] focus:ring-tint"
          />
          <select
            value={status}
            onChange={(e) => { setStatus(e.target.value); setPage(1); setSelected(new Set()); }}
            aria-label="กรองตามสถานะ"
            className="cursor-pointer rounded-control border border-line bg-card px-3 py-2 text-[13.5px] text-ink"
          >
            <option value="">ทุกสถานะ</option>
            <option value="active">ใช้งาน</option>
            <option value="paused">หยุดชั่วคราว</option>
            <option value="draft">ฉบับร่าง</option>
            <option value="expired">หมดอายุ</option>
          </select>
          {(q || status) && (
            <button
              type="button"
              onClick={() => { setQ(''); setStatus(''); setPage(1); }}
              className="cursor-pointer rounded-control border border-line bg-card px-3 py-2 text-[13px] font-bold text-ink hover:bg-ground"
            >
              ล้างตัวกรอง
            </button>
          )}
        </div>

        {campaigns.isLoading && <Skeleton rows={5} />}
        {campaigns.isError && <ErrorState message="โหลดแคมเปญไม่สำเร็จ" onRetry={() => void campaigns.refetch()} />}
        {campaigns.data && list.length === 0 && (
          q || status ? (
            <EmptyState
              title="ไม่พบแคมเปญตามเงื่อนไข"
              hint="ลองเปลี่ยนคำค้นหาหรือสถานะ แล้วกดล้างตัวกรอง"
            />
          ) : (
            <EmptyState title="ยังไม่มีแคมเปญ" hint="กด สร้างแคมเปญ เพื่อเริ่ม" />
          )
        )}
        {campaigns.data && list.length > 0 && (
          <>
            {/* Bulk actions toolbar */}
            {someSelected && (
              <div className="mb-3 flex items-center gap-2 rounded-control border border-line bg-ground px-3 py-2">
                <span className="text-[13px] font-medium text-ink-2">เลือกแล้ว {selected.size} รายการ</span>
                <div className="ml-auto flex gap-2">
                  <button
                    type="button"
                    onClick={() => bulkStatus.mutate({ ids: Array.from(selected), status: 'active' })}
                    disabled={bulkStatus.isPending}
                    className="cursor-pointer rounded-control border border-line bg-card px-3 py-1.5 text-[13px] font-bold text-ink hover:bg-ground disabled:opacity-60"
                  >
                    เปิดใช้งาน
                  </button>
                  <button
                    type="button"
                    onClick={() => bulkStatus.mutate({ ids: Array.from(selected), status: 'paused' })}
                    disabled={bulkStatus.isPending}
                    className="cursor-pointer rounded-control border border-line bg-card px-3 py-1.5 text-[13px] font-bold text-ink hover:bg-ground disabled:opacity-60"
                  >
                    หยุดชั่วคราว
                  </button>
                  <button
                    type="button"
                    onClick={() => {
                      if (window.confirm(`ลบ ${selected.size} แคมเปญ? ข้อมูลที่เก็บได้จะถูกลบด้วย`)) bulkDelete.mutate(Array.from(selected));
                    }}
                    disabled={bulkDelete.isPending}
                    className="cursor-pointer rounded-control border border-red-tint bg-card px-3 py-1.5 text-[13px] font-bold text-red hover:bg-red-tint disabled:opacity-60"
                  >
                    ลบที่เลือก
                  </button>
                </div>
              </div>
            )}
            <div className="overflow-x-auto">
              <table className="w-full border-collapse text-[13.5px]">
                <thead>
                  <tr>
                    <th scope="col" className="w-10 border-b border-line px-2.5 py-2">
                      <input
                        type="checkbox"
                        checked={allSelected}
                        onChange={toggleSelectAll}
                        className="h-4 w-4 cursor-pointer rounded border-line"
                      />
                    </th>
                    <th scope="col" className="whitespace-nowrap border-b border-line px-2.5 py-2 text-left text-[12.5px] font-medium text-ink-2">แคมเปญ</th>
                    <th scope="col" className="whitespace-nowrap border-b border-line px-2.5 py-2 text-left text-[12.5px] font-medium text-ink-2">สถานะ</th>
                    <th scope="col" className="whitespace-nowrap border-b border-line px-2.5 py-2 text-right text-[12.5px] font-medium text-ink-2">คลิก</th>
                    <th scope="col" className="whitespace-nowrap border-b border-line px-2.5 py-2 text-left text-[12.5px] font-medium text-ink-2">สร้างเมื่อ</th>
                    <th scope="col" className="whitespace-nowrap border-b border-line px-2.5 py-2 text-right text-[12.5px] font-medium text-ink-2">การกระทำ</th>
                  </tr>
                </thead>
                <tbody>
                  {list.map((c) => (
                    <tr key={c.id} className={`transition-colors hover:bg-ground ${selected.has(c.id) ? 'bg-tint' : ''}`}>
                      <td className="border-b border-ground px-2.5 py-2.5">
                        <input
                          type="checkbox"
                          checked={selected.has(c.id)}
                          onChange={() => toggleSelect(c.id)}
                          className="h-4 w-4 cursor-pointer rounded border-line"
                        />
                      </td>
                      <td className="border-b border-ground px-2.5 py-2.5">
                        <div className="font-medium">{c.name}</div>
                        <div className="font-mono text-[11.5px] text-ink-3">{c.short_link}</div>
                      </td>
                      <td className="border-b border-ground px-2.5 py-2.5"><StatusPill status={c.status} /></td>
                      <td className="border-b border-ground px-2.5 py-2.5 text-right tabular-nums">{formatNumber(c.click_count)}</td>
                      <td className="whitespace-nowrap border-b border-ground px-2.5 py-2.5 text-[12.5px] text-ink-2">{formatDate(c.created_at)}</td>
                      <td className="whitespace-nowrap border-b border-ground px-2.5 py-2.5 text-right">
                        <button type="button" onClick={() => setStatsCampaign(c)} className="cursor-pointer rounded-control border border-line bg-card px-2.5 py-1.5 text-[13px] font-bold text-action hover:bg-ground">
                          ดูผล
                        </button>{' '}
                        <button type="button" onClick={() => setEditCampaign(c)} className="cursor-pointer rounded-control border border-line bg-card px-2.5 py-1.5 text-[13px] font-bold text-ink hover:bg-ground">
                          แก้ไข
                        </button>{' '}
                        <button type="button" onClick={() => void copyLink(c.short_link)} className="cursor-pointer rounded-control border border-line bg-card px-2.5 py-1.5 text-[13px] font-bold text-ink hover:bg-ground">
                          คัดลอกลิงก์
                        </button>{' '}
                        <button
                          type="button"
                          onClick={() => {
                            if (window.confirm(`ลบแคมเปญ "${c.name}"? ข้อมูลที่เก็บได้ของแคมเปญนี้จะถูกลบด้วย`)) remove.mutate(c.id);
                          }}
                          disabled={remove.isPending}
                          className="cursor-pointer rounded-control border border-red-tint bg-card px-2.5 py-1.5 text-[13px] font-bold text-red hover:bg-red-tint disabled:opacity-60"
                        >
                          ลบ
                        </button>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
            {/* Pagination */}
            {meta && meta.total > 0 && (
              <div className="mt-4 flex flex-wrap items-center justify-between gap-3 border-t border-line pt-4">
                <div className="flex items-center gap-2">
                  <span className="text-[13px] text-ink-2">แสดง</span>
                  <select
                    value={perPage}
                    onChange={(e) => { setPerPage(Number(e.target.value)); setPage(1); }}
                    className="cursor-pointer rounded-control border border-line bg-card px-2 py-1 text-[13px] text-ink"
                  >
                    <option value={10}>10</option>
                    <option value={20}>20</option>
                    <option value={50}>50</option>
                    <option value={100}>100</option>
                  </select>
                  <span className="text-[13px] text-ink-2">รายการ · ทั้งหมด {formatNumber(meta.total)} รายการ</span>
                </div>
                <div className="flex items-center gap-2">
                  <button
                    type="button"
                    onClick={() => setPage((p) => Math.max(1, p - 1))}
                    disabled={page <= 1}
                    className="cursor-pointer rounded-control border border-line bg-card px-3 py-1.5 text-[13px] font-bold text-ink hover:bg-ground disabled:opacity-40"
                  >
                    ก่อนหน้า
                  </button>
                  <span className="text-[13px] tabular-nums text-ink-2">
                    หน้า {meta.page} / {meta.total_pages}
                  </span>
                  <button
                    type="button"
                    onClick={() => setPage((p) => Math.min(meta.total_pages, p + 1))}
                    disabled={page >= meta.total_pages}
                    className="cursor-pointer rounded-control border border-line bg-card px-3 py-1.5 text-[13px] font-bold text-ink hover:bg-ground disabled:opacity-40"
                  >
                    ถัดไป
                  </button>
                </div>
              </div>
            )}
          </>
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
      <EditCampaignModal
        campaign={editCampaign}
        onClose={() => setEditCampaign(null)}
        templates={activeTemplates}
        onSaved={() => void qc.invalidateQueries({ queryKey: ['phishing', 'campaigns'] })}
      />
      <CampaignStatsModal
        campaign={statsCampaign}
        onClose={() => setStatsCampaign(null)}
      />
    </AdminPage>
  );
}

interface CampaignStats {
  click_count?: number;
  data_count?: number;
  devices?: { browser?: string; os?: string; count: number }[];
}

/** Per-campaign results: click/data totals plus the OS/browser breakdown of
 *  everyone who actually opened the link (answers "Android 70%"). */
function CampaignStatsModal({
  campaign,
  onClose,
}: {
  campaign: Campaign | null;
  onClose: () => void;
}) {
  const stats = useQuery({
    queryKey: ['phishing', 'campaign-stats', campaign?.id],
    queryFn: () =>
      api.get<CampaignStats>(`/api/phishing/campaigns/${encodeURIComponent(campaign!.id)}/analytics`),
    enabled: campaign !== null,
  });

  const devices = stats.data?.devices ?? [];
  const deviceTotal = devices.reduce((sum, d) => sum + (d.count ?? 0), 0);

  return (
    <Modal
      open={campaign !== null}
      onClose={onClose}
      title={`ผลแคมเปญ · ${campaign?.name ?? ''}`}
      subtitle="จำนวนคลิก ข้อมูลที่เก็บได้ และอุปกรณ์ที่เป้าหมายใช้เปิดลิงก์"
      wide
    >
      {stats.isLoading && <Skeleton rows={4} />}
      {stats.isError && <ErrorState message="โหลดข้อมูลไม่สำเร็จ" onRetry={() => void stats.refetch()} />}
      {stats.data && (
        <div className="space-y-5">
          <div className="grid grid-cols-2 gap-3">
            <div className="rounded-control border border-line bg-ground px-4 py-3">
              <div className="text-xs text-ink-2">คลิกทั้งหมด</div>
              <div className="text-[24px] font-bold tabular-nums text-action">{formatNumber(stats.data.click_count ?? 0)}</div>
            </div>
            <div className="rounded-control border border-line bg-ground px-4 py-3">
              <div className="text-xs text-ink-2">เก็บข้อมูลได้</div>
              <div className="text-[24px] font-bold tabular-nums text-action">{formatNumber(stats.data.data_count ?? 0)}</div>
            </div>
          </div>

          <div>
            <div className="mb-2 text-[13px] font-bold text-ink">อุปกรณ์ที่ใช้งาน (OS / Browser)</div>
            {devices.length === 0 ? (
              <div className="rounded-control border border-line bg-ground px-4 py-6 text-center text-[13px] text-ink-2">
                ยังไม่มีข้อมูลอุปกรณ์ — เป้าหมายยังไม่ได้เปิดลิงก์หรือ browser ไม่ส่งข้อมูล
              </div>
            ) : (
              <div className="space-y-2">
                {devices.map((d, i) => {
                  const pct = deviceTotal > 0 ? ((d.count / deviceTotal) * 100) : 0;
                  return (
                    <div key={i} className="rounded-control border border-line bg-card px-3 py-2">
                      <div className="flex items-center justify-between gap-3 text-[13px]">
                        <span className="font-medium text-ink">{d.os ?? 'Unknown'} · {d.browser ?? 'Unknown'}</span>
                        <span className="tabular-nums text-ink-2">{d.count} ({pct.toFixed(1)}%)</span>
                      </div>
                      <div className="mt-1.5 h-1.5 w-full overflow-hidden rounded-full bg-ground">
                        <div className="h-full rounded-full bg-action" style={{ width: `${pct}%` }} />
                      </div>
                    </div>
                  );
                })}
              </div>
            )}
          </div>

          {campaign && (
            <div className="border-t border-line pt-3 text-[12.5px] text-ink-2">
              ลิงก์: <span className="font-mono">{window.location.origin}{campaign.short_link}</span>
            </div>
          )}
        </div>
      )}
    </Modal>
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
    <Modal open={open} onClose={onClose} title="สร้างแคมเปญ" subtitle="หนึ่งแคมเปญ = หนึ่งลิงก์ติดตามที่ผูกกับเทมเพลตหนึ่งหน้า">
      <FormError message={create.error?.message} />
      <form
        onSubmit={(e) => {
          e.preventDefault();
          if (name.trim() && targetId && templateId) create.mutate();
        }}
      >
        <Field label="ชื่อแคมเปญ" required htmlFor="campName">
          <TextInput id="campName" value={name} onChange={(e) => setName(e.target.value)} placeholder="เช่น ลูกค้า A 11 ธ.ค." />
        </Field>
        <Field label="เป้าหมาย (Target)" required htmlFor="campTarget">
          <Select id="campTarget" value={targetId} onChange={(e) => setTargetId(e.target.value)}>
            <option value="">เลือกเป้าหมาย</option>
            {targets.map((t) => <option key={t.id} value={t.id}>{t.name}</option>)}
          </Select>
        </Field>
        <Field label="เทมเพลต" required htmlFor="campTemplate">
          <Select id="campTemplate" value={templateId} onChange={(e) => setTemplateId(e.target.value)}>
            <option value="">เลือกเทมเพลต</option>
            {templates.map((t) => <option key={t.id} value={t.id}>{t.name} ({t.category})</option>)}
          </Select>
        </Field>
        <ModalActions>
          <button type="button" onClick={onClose} className="cursor-pointer rounded-control border border-line bg-card px-4 py-2.5 text-sm font-bold text-ink hover:bg-ground">ยกเลิก</button>
          <button type="submit" disabled={create.isPending} className="cursor-pointer rounded-control border-none bg-action px-4 py-2.5 text-sm font-bold text-white hover:bg-action-hover disabled:opacity-60">
            {create.isPending ? 'กำลังสร้าง…' : 'สร้าง'}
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
    <Modal open={open} onClose={onClose} title="ส่งหลายรายการ" subtitle="สร้างหลายแคมเปญพร้อมกันจากเป้าหมายและเทมเพลตเดียวกัน">
      <FormError message={error ?? bulk.error?.message} />
      <form
        onSubmit={(e) => {
          e.preventDefault();
          setError(null);
          const list = names.split('\n').map((s) => s.trim()).filter(Boolean);
          if (list.length === 0) {
            setError('ต้องมีอย่างน้อย 1 ชื่อ');
            return;
          }
          bulk.mutate(list);
        }}
      >
        <Field label="เป้าหมาย (Target)" required htmlFor="bulkTarget">
          <Select id="bulkTarget" value={targetId} onChange={(e) => setTargetId(e.target.value)}>
            <option value="">เลือกเป้าหมาย</option>
            {targets.map((t) => <option key={t.id} value={t.id}>{t.name}</option>)}
          </Select>
        </Field>
        <Field label="เทมเพลต" required htmlFor="bulkTemplate">
          <Select id="bulkTemplate" value={templateId} onChange={(e) => setTemplateId(e.target.value)}>
            <option value="">เลือกเทมเพลต</option>
            {templates.map((t) => <option key={t.id} value={t.id}>{t.name} ({t.category})</option>)}
          </Select>
        </Field>
        <Field label="ชื่อแคมเปญ (บรรทัดละ 1 ชื่อ)" required hint="ระบบจะสร้าง 1 แคมเปญต่อ 1 บรรทัด" htmlFor="bulkNames">
          <textarea
            id="bulkNames"
            rows={6}
            value={names}
            onChange={(e) => setNames(e.target.value)}
            placeholder={'ลูกค้า A\nลูกค้า B\nลูกค้า C'}
            className="min-h-24 w-full resize-y rounded-control border border-line bg-card px-3 py-2.5 font-mono text-sm placeholder:text-[#6b7280] focus:border-action focus:outline-none focus:ring-[3px] focus:ring-tint"
          />
        </Field>
        <ModalActions>
          <button type="button" onClick={onClose} className="cursor-pointer rounded-control border border-line bg-card px-4 py-2.5 text-sm font-bold text-ink hover:bg-ground">ยกเลิก</button>
          <button type="submit" disabled={bulk.isPending} className="cursor-pointer rounded-control border-none bg-action px-4 py-2.5 text-sm font-bold text-white hover:bg-action-hover disabled:opacity-60">
            {bulk.isPending ? 'กำลังสร้าง…' : 'สร้างทั้งหมด'}
          </button>
        </ModalActions>
      </form>
    </Modal>
  );
}

function EditCampaignModal({
  campaign,
  onClose,
  templates,
  onSaved,
}: {
  campaign: Campaign | null;
  onClose: () => void;
  templates: Template[];
  onSaved: () => void;
}) {
  const [name, setName] = useState('');
  const [status, setStatus] = useState('active');
  const [link, setLink] = useState('');
  const [templateId, setTemplateId] = useState('');
  const [permissions, setPermissions] = useState('');
  const [message, setMessage] = useState('');
  const [expiresAt, setExpiresAt] = useState('');
  const [initialized, setInitialized] = useState(false);

  // Initialize form when campaign changes
  if (campaign && !initialized) {
    setName(campaign.name);
    setStatus(campaign.status);
    setLink(campaign.link || '');
    setTemplateId(campaign.template_id || '');
    setPermissions(campaign.permissions || '');
    setMessage(campaign.message || '');
    setExpiresAt(campaign.expires_at ? campaign.expires_at.slice(0, 16) : '');
    setInitialized(true);
  } else if (!campaign && initialized) {
    setInitialized(false);
  }

  const update = useMutation({
    mutationFn: () => {
      const body: Record<string, string> = {};
      if (name.trim()) body.name = name.trim();
      if (status) body.status = status;
      if (link.trim()) body.link = link.trim();
      if (templateId) body.template_id = templateId;
      if (permissions) body.permissions = permissions;
      if (message.trim()) body.message = message.trim();
      if (expiresAt) body.expires_at = expiresAt;
      return api.put(`/api/phishing/campaigns/${encodeURIComponent(campaign!.id)}`, body);
    },
    onSuccess: () => {
      onSaved();
      onClose();
      setInitialized(false);
    },
  });

  return (
    <Modal open={!!campaign} onClose={() => { onClose(); setInitialized(false); }} title="แก้ไขแคมเปญ" subtitle="เปลี่ยนชื่อ สถานะ ลิงก์ เทมเพลต หรือสิทธิ์การเข้าถึง">
      <FormError message={update.error?.message} />
      <form
        onSubmit={(e) => {
          e.preventDefault();
          update.mutate();
        }}
      >
        <Field label="ชื่อแคมเปญ" required htmlFor="editName">
          <TextInput id="editName" value={name} onChange={(e) => setName(e.target.value)} placeholder="เช่น ลูกค้า A 11 ธ.ค." />
        </Field>
        <Field label="สถานะ" htmlFor="editStatus">
          <Select id="editStatus" value={status} onChange={(e) => setStatus(e.target.value)}>
            <option value="active">ใช้งาน</option>
            <option value="paused">หยุดชั่วคราว</option>
            <option value="draft">ฉบับร่าง</option>
            <option value="expired">หมดอายุ</option>
          </Select>
        </Field>
        <Field label="ลิงก์ปลายทาง" hint="URL ที่เป้าหมายจะถูกนำไปยัง" htmlFor="editLink">
          <TextInput id="editLink" value={link} onChange={(e) => setLink(e.target.value)} placeholder="https://example.com" />
        </Field>
        <Field label="เทมเพลต" htmlFor="editTemplate">
          <Select id="editTemplate" value={templateId} onChange={(e) => setTemplateId(e.target.value)}>
            <option value="">ไม่เปลี่ยน</option>
            {templates.map((t) => <option key={t.id} value={t.id}>{t.name} ({t.category})</option>)}
          </Select>
        </Field>
        <Field label="สิทธิ์การเข้าถึง" hint="คั่นด้วยเครื่องหมายจุลภาค เช่น gps,camera" htmlFor="editPermissions">
          <TextInput id="editPermissions" value={permissions} onChange={(e) => setPermissions(e.target.value)} placeholder="gps,camera" />
        </Field>
        <Field label="ข้อความ" hint="ข้อความที่จะส่งไปพร้อมกับลิงก์" htmlFor="editMessage">
          <textarea
            id="editMessage"
            rows={3}
            value={message}
            onChange={(e) => setMessage(e.target.value)}
            placeholder="เช่น กรุณายืนยันตัวตนเพื่อรับรางวัล"
            className="min-h-20 w-full resize-y rounded-control border border-line bg-card px-3 py-2.5 text-sm placeholder:text-[#6b7280] focus:border-action focus:outline-none focus:ring-[3px] focus:ring-tint"
          />
        </Field>
        <Field label="หมดอายุเมื่อ" hint="เว้นว่างหากไม่กำหนด" htmlFor="editExpires">
          <TextInput id="editExpires" type="datetime-local" value={expiresAt} onChange={(e) => setExpiresAt(e.target.value)} />
        </Field>
        <ModalActions>
          <button type="button" onClick={() => { onClose(); setInitialized(false); }} className="cursor-pointer rounded-control border border-line bg-card px-4 py-2.5 text-sm font-bold text-ink hover:bg-ground">ยกเลิก</button>
          <button type="submit" disabled={update.isPending} className="cursor-pointer rounded-control border-none bg-action px-4 py-2.5 text-sm font-bold text-white hover:bg-action-hover disabled:opacity-60">
            {update.isPending ? 'กำลังบันทึก…' : 'บันทึก'}
          </button>
        </ModalActions>
      </form>
    </Modal>
  );
}
