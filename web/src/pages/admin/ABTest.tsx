import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { AdminPage } from '../../components/Page';
import { EmptyState, ErrorState, Panel, Skeleton, StatusPill, formatDate, formatNumber } from '../../components/ui';
import { Field, Modal, Select, TextArea, TextInput } from '../../components/forms';
import { api, type Campaign, type Target, type Template } from '../../lib/api';

interface GroupResult {
  group_id: string;
  template_id: string;
  template_name: string;
  campaign_id: string;
  short_link?: string;
  status?: string;
  clicks: number;
  data_records?: number;
  conversion: number;
}

interface ABTestResult {
  ab_test_id: string;
  name: string;
  total_clicks: number;
  group_a: GroupResult;
  group_b: GroupResult;
  winner: string;
  status: string;
  created_at: string;
}

interface CreateABTestResponse {
  campaigns: Campaign[];
  groups: string[];
  message: string;
  ab_test_id: string;
  share_url: string;
}

function groupName(group?: string): string {
  if (group === 'group_a') return 'กลุ่ม A';
  if (group === 'group_b') return 'กลุ่ม B';
  if (group === 'tie') return 'เสมอกัน';
  return 'ยังไม่สรุป';
}

function percent(value?: number): string {
  return `${(value ?? 0).toFixed(1)}%`;
}

function shareUrl(path: string): string {
  return path ? window.location.origin + (path.startsWith('/') ? path : `/${path}`) : '';
}

export function ABTestPage() {
  const qc = useQueryClient();
  const [createOpen, setCreateOpen] = useState(false);
  const [selectedId, setSelectedId] = useState('');
  const [created, setCreated] = useState<{ name: string; shareUrl: string } | null>(null);
  const [copied, setCopied] = useState<string | null>(null);
  const [form, setForm] = useState({
    name: '',
    targetId: '',
    templateA: '',
    templateB: '',
    message: '',
  });

  const tests = useQuery({
    queryKey: ['abtest', 'tests'],
    queryFn: () => api.get<ABTestResult[]>('/api/ab-test/tests'),
  });
  const targets = useQuery({
    queryKey: ['targets'],
    queryFn: () => api.get<Target[]>('/api/phishing/targets'),
  });
  const templates = useQuery({
    queryKey: ['templates'],
    queryFn: () => api.get<Template[]>('/api/phishing/templates'),
  });
  const detail = useQuery({
    queryKey: ['abtest', 'test', selectedId],
    queryFn: () => api.get<ABTestResult>(`/api/ab-test/tests/${encodeURIComponent(selectedId)}`),
    enabled: selectedId !== '',
  });

  const create = useMutation({
    mutationFn: () =>
      api.post<CreateABTestResponse>('/api/ab-test/campaigns', {
        name: form.name.trim(),
        target_id: form.targetId,
        template_ids: [form.templateA, form.templateB],
        message: form.message.trim(),
      }),
    onSuccess: (data) => {
      setCreateOpen(false);
      setCreated({ name: form.name.trim(), shareUrl: data.share_url || `/ab/${data.ab_test_id}` });
      setSelectedId(data.ab_test_id);
      void qc.invalidateQueries({ queryKey: ['abtest', 'tests'] });
    },
  });

  const stop = useMutation({
    mutationFn: (id: string) => api.put(`/api/ab-test/tests/${encodeURIComponent(id)}/stop`, {}),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['abtest', 'tests'] });
      void qc.invalidateQueries({ queryKey: ['abtest', 'test', selectedId] });
    },
  });

  const copy = async (label: string, text: string) => {
    try {
      await navigator.clipboard.writeText(text);
      setCopied(label);
      window.setTimeout(() => setCopied(null), 1800);
    } catch {
      window.prompt('คัดลอก:', text);
    }
  };

  const openCreate = () => {
    const activeTemplates = (templates.data ?? []).filter((t) => t.status === 'active');
    setForm({
      name: '',
      targetId: (targets.data ?? [])[0]?.id ?? '',
      templateA: activeTemplates[0]?.id ?? '',
      templateB: activeTemplates[1]?.id ?? '',
      message: '',
    });
    setCreateOpen(true);
  };

  const activeTemplates = (templates.data ?? []).filter((t) => t.status === 'active');
  const list = tests.data ?? [];
  const canCreate =
    form.name.trim() !== '' &&
    form.targetId !== '' &&
    form.templateA !== '' &&
    form.templateB !== '' &&
    form.templateA !== form.templateB;

  return (
    <AdminPage
      title="ทดสอบ A/B"
      subtitle="เปรียบเทียบผลระหว่าง Group A และ Group B เพื่อเลือกหน้าที่ได้ผลกว่า"
      actions={
        <button
          type="button"
          onClick={openCreate}
          disabled={targets.isLoading || templates.isLoading}
          className="cursor-pointer rounded-control border-none bg-action px-4 py-2.5 text-sm font-bold text-white hover:bg-action-hover disabled:cursor-not-allowed disabled:opacity-60"
        >
          สร้างการทดสอบ
        </button>
      }
    >
      {created && (
        <Panel className="mb-5" title="สร้าง A/B test แล้ว" subtitle={created.name}>
          <div className="mb-1 text-[12px] text-ink-2">ลิงก์แบ่งกลุ่มอัตโนมัติ (A/B)</div>
          <div className="break-all rounded-control bg-ground p-3 font-mono text-[13px]">
            {shareUrl(created.shareUrl)}
          </div>
          <div className="mt-3 flex flex-wrap gap-2">
            <button
              type="button"
              onClick={() => void copy('created', shareUrl(created.shareUrl))}
              className="cursor-pointer rounded-control border border-line bg-card px-3 py-2 text-[13px] font-bold hover:bg-ground"
            >
              {copied === 'created' ? 'คัดลอกแล้ว' : 'คัดลอกลิงก์ A/B'}
            </button>
            <button
              type="button"
              onClick={() => setCreated(null)}
              className="cursor-pointer rounded-control border border-line bg-card px-3 py-2 text-[13px] font-bold hover:bg-ground"
            >
              ปิด
            </button>
          </div>
          <p className="mb-0 mt-2 text-[12px] text-ink-2">
            ส่งลิงก์นี้ให้เป้าหมาย ระบบจะแบ่ง Group A/B ตาม IP ของผู้เปิดโดยอัตโนมัติ
          </p>
        </Panel>
      )}

      <Panel title="การทดสอบทั้งหมด" subtitle="แสดงผลจาก API โดยตรง ไม่มี cache ค้าง">
        {tests.isLoading && <Skeleton rows={3} />}
        {tests.isError && <ErrorState message="โหลดการทดสอบไม่สำเร็จ" onRetry={() => void tests.refetch()} />}
        {tests.data && list.length === 0 && (
          <EmptyState title="ยังไม่มีการทดสอบ A/B" hint="กด “สร้างการทดสอบ” เพื่อเริ่ม" />
        )}
        {list.length > 0 && (
          <div className="overflow-x-auto">
            <table className="w-full border-collapse text-[13.5px]">
              <thead>
                <tr>
                  <th scope="col" className="border-b border-line px-2.5 py-2 text-left text-[12.5px] font-medium text-ink-2">ชื่อ</th>
                  <th scope="col" className="border-b border-line px-2.5 py-2 text-left text-[12.5px] font-medium text-ink-2">สถานะ</th>
                  <th scope="col" className="border-b border-line px-2.5 py-2 text-right text-[12.5px] font-medium text-ink-2">คลิก</th>
                  <th scope="col" className="border-b border-line px-2.5 py-2 text-right text-[12.5px] font-medium text-ink-2">Conversion A / B</th>
                  <th scope="col" className="border-b border-line px-2.5 py-2 text-left text-[12.5px] font-medium text-ink-2">ผู้ชนะ</th>
                  <th scope="col" className="border-b border-line px-2.5 py-2 text-left text-[12.5px] font-medium text-ink-2">สร้างเมื่อ</th>
                </tr>
              </thead>
              <tbody>
                {list.map((t) => (
                  <tr key={t.ab_test_id} className="hover:bg-ground">
                    <td className="border-b border-ground px-2.5 py-2.5">
                      <button
                        type="button"
                        onClick={() => setSelectedId(t.ab_test_id)}
                        className="cursor-pointer border-none bg-transparent p-0 text-left font-medium text-ink hover:text-action hover:underline"
                      >
                        {t.name}
                      </button>
                    </td>
                    <td className="border-b border-ground px-2.5 py-2.5"><StatusPill status={t.status} /></td>
                    <td className="border-b border-ground px-2.5 py-2.5 text-right tabular-nums">{formatNumber(t.total_clicks)}</td>
                    <td className="border-b border-ground px-2.5 py-2.5 text-right tabular-nums">
                      {percent(t.group_a.conversion)} / {percent(t.group_b.conversion)}
                    </td>
                    <td className="border-b border-ground px-2.5 py-2.5">{groupName(t.winner)}</td>
                    <td className="whitespace-nowrap border-b border-ground px-2.5 py-2.5 text-[12.5px] text-ink-2">{formatDate(t.created_at)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Panel>

      <Modal
        open={createOpen}
        title="สร้างการทดสอบ A/B"
        subtitle="เลือกเทมเพลต 2 แบบ ระบบจะสร้างลิงก์แบ่งกลุ่มอัตโนมัติ"
        onClose={() => setCreateOpen(false)}
      >
        <Field label="ชื่อการทดสอบ" required htmlFor="abName">
          <TextInput
            id="abName"
            value={form.name}
            onChange={(e) => setForm({ ...form, name: e.target.value })}
            placeholder="เช่น ทดสอบหน้า parcel vs verify"
          />
        </Field>
        <Field label="เป้าหมาย" required htmlFor="abTarget">
          <Select
            id="abTarget"
            value={form.targetId}
            onChange={(e) => setForm({ ...form, targetId: e.target.value })}
          >
            <option value="">เลือกเป้าหมาย</option>
            {(targets.data ?? []).map((t) => (
              <option key={t.id} value={t.id}>{t.name}</option>
            ))}
          </Select>
        </Field>
        <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <Field label="Template A" required htmlFor="abTemplateA">
            <Select
              id="abTemplateA"
              value={form.templateA}
              onChange={(e) => setForm({ ...form, templateA: e.target.value })}
            >
              <option value="">เลือก Template A</option>
              {activeTemplates.map((t) => (
                <option key={t.id} value={t.id}>{t.name}</option>
              ))}
            </Select>
          </Field>
          <Field label="Template B" required htmlFor="abTemplateB">
            <Select
              id="abTemplateB"
              value={form.templateB}
              onChange={(e) => setForm({ ...form, templateB: e.target.value })}
            >
              <option value="">เลือก Template B</option>
              {activeTemplates.map((t) => (
                <option key={t.id} value={t.id}>{t.name}</option>
              ))}
            </Select>
          </Field>
        </div>
        <Field label="ข้อความสำหรับส่ง" htmlFor="abMessage">
          <TextArea
            id="abMessage"
            value={form.message}
            onChange={(e) => setForm({ ...form, message: e.target.value })}
            placeholder="ไม่บังคับ"
          />
        </Field>
        {form.templateA && form.templateB && form.templateA === form.templateB && (
          <p className="mb-0 mt-2 text-[12.5px] text-red">Template A และ B ต้องไม่ซ้ำกัน</p>
        )}
        {create.error && (
          <p className="mb-0 mt-2 text-[12.5px] text-red">
            {create.error instanceof Error ? create.error.message : 'สร้างการทดสอบไม่สำเร็จ'}
          </p>
        )}
        <div className="mt-5 flex justify-end gap-2.5">
          <button
            type="button"
            onClick={() => setCreateOpen(false)}
            className="cursor-pointer rounded-control border border-line bg-card px-3 py-2 text-[13px] font-bold hover:bg-ground"
          >
            ยกเลิก
          </button>
          <button
            type="button"
            onClick={() => create.mutate()}
            disabled={!canCreate || create.isPending}
            className="cursor-pointer rounded-control border-none bg-action px-3 py-2 text-[13px] font-bold text-white hover:bg-action-hover disabled:cursor-not-allowed disabled:opacity-60"
          >
            {create.isPending ? 'กำลังสร้าง…' : 'สร้างการทดสอบ'}
          </button>
        </div>
      </Modal>

      <Modal
        open={selectedId !== ''}
        title={detail.data?.name || 'รายละเอียด A/B'}
        subtitle="เปรียบเทียบ Group A และ Group B"
        onClose={() => setSelectedId('')}
      >
        {detail.isLoading && <Skeleton rows={4} />}
        {detail.isError && (
          <ErrorState message="โหลดรายละเอียดไม่สำเร็จ" onRetry={() => void detail.refetch()} />
        )}
        {detail.data && (
          <div className="space-y-4 text-[13px]">
            <div className="flex flex-wrap items-center justify-between gap-2 rounded-control border border-line p-3">
              <div className="min-w-0">
                <div className="text-[11.5px] text-ink-2">ลิงก์แบ่งกลุ่มอัตโนมัติ</div>
                <div className="break-all font-mono text-[12px]">
                  {shareUrl(`/ab/${detail.data.ab_test_id}`)}
                </div>
              </div>
              <button
                type="button"
                onClick={() => void copy('detail', shareUrl(`/ab/${detail.data?.ab_test_id ?? ''}`))}
                className="cursor-pointer rounded-control border border-line bg-card px-3 py-2 text-[12.5px] font-bold hover:bg-ground"
              >
                {copied === 'detail' ? 'คัดลอกแล้ว' : 'คัดลอก'}
              </button>
            </div>

            <div className="flex flex-wrap items-center gap-2">
              <StatusPill status={detail.data.status} />
              <span>ผู้ชนะ: <strong>{groupName(detail.data.winner)}</strong></span>
              <span className="text-ink-2">· ตัดสินจากอัตราแปลงผล</span>
            </div>

            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
              {[detail.data.group_a, detail.data.group_b].map((g) => {
                const won = detail.data?.winner === g.group_id;
                return (
                  <div
                    key={g.group_id}
                    className={`rounded-control border p-3 ${won ? 'border-action bg-tint' : 'border-line'}`}
                  >
                    <div className="flex items-center justify-between gap-2">
                      <strong>{groupName(g.group_id)}</strong>
                      {won && <span className="text-[11.5px] font-bold text-action">ผู้ชนะ</span>}
                    </div>
                    <div className="mt-2 text-[12.5px] text-ink-2">
                      Template: {g.template_name || '—'}
                    </div>
                    <div className="mt-2 grid grid-cols-3 gap-2">
                      <div>
                        <div className="text-[11px] text-ink-3">คลิก</div>
                        <div className="font-bold">{formatNumber(g.clicks)}</div>
                      </div>
                      <div>
                        <div className="text-[11px] text-ink-3">ข้อมูล</div>
                        <div className="font-bold">{formatNumber(g.data_records ?? 0)}</div>
                      </div>
                      <div>
                        <div className="text-[11px] text-ink-3">Conversion</div>
                        <div className="font-bold">{percent(g.conversion)}</div>
                      </div>
                    </div>
                    {g.short_link && (
                      <div className="mt-2 break-all font-mono text-[11.5px] text-ink-2">
                        {g.short_link}
                      </div>
                    )}
                  </div>
                );
              })}
            </div>

            <div className="flex justify-end gap-2">
              {detail.data.status === 'running' && (
                <button
                  type="button"
                  onClick={() => stop.mutate(detail.data?.ab_test_id ?? '')}
                  disabled={stop.isPending}
                  className="cursor-pointer rounded-control border border-line bg-card px-3 py-2 text-[13px] font-bold text-ink hover:bg-ground disabled:opacity-60"
                >
                  {stop.isPending ? 'กำลังหยุด…' : 'หยุดการทดสอบ'}
                </button>
              )}
              <button
                type="button"
                onClick={() => setSelectedId('')}
                className="cursor-pointer rounded-control border-none bg-action px-3 py-2 text-[13px] font-bold text-white"
              >
                ปิด
              </button>
            </div>
          </div>
        )}
      </Modal>
    </AdminPage>
  );
}
