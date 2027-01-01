import { useMemo, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Link } from 'react-router-dom';
import { AdminPage } from '../../components/Page';
import { Icon } from '../../components/Icons';
import { EmptyState, ErrorState, Panel, Skeleton, StatusPill } from '../../components/ui';
import { Modal } from '../../components/forms';
import { api, type Template } from '../../lib/api';

/** Template library: search, filter by category, edit and delete. */
export function TemplatesPage() {
  const qc = useQueryClient();
  const [query, setQuery] = useState('');
  const [category, setCategory] = useState('');
  const [previewSlug, setPreviewSlug] = useState<string | null>(null);

  const templates = useQuery({
    queryKey: ['templates'],
    queryFn: () => api.get<Template[]>('/api/phishing/templates'),
  });

  // The preview endpoint returns rendered HTML, not the JSON envelope, so it
  // bypasses the api client and only runs while the dialog is open.
  const preview = useQuery({
    queryKey: ['template-preview', previewSlug],
    queryFn: async () => {
      const res = await fetch(`/api/phishing/templates/${encodeURIComponent(previewSlug!)}/preview`, {
        credentials: 'same-origin',
      });
      if (!res.ok) throw new Error(`HTTP ${res.status}`);
      return res.text();
    },
    enabled: previewSlug !== null,
  });

  const remove = useMutation({
    mutationFn: (slug: string) => api.del(`/api/phishing/templates/${encodeURIComponent(slug)}`),
    onSuccess: () => void qc.invalidateQueries({ queryKey: ['templates'] }),
  });

  const all = templates.data ?? [];

  const categories = useMemo(() => {
    const seen = new Set<string>();
    for (const t of all) if (t.category) seen.add(t.category);
    return [...seen].sort();
  }, [all]);

  const filtered = useMemo(() => {
    const q = query.toLowerCase().trim();
    return all.filter((t) => {
      if (category && t.category !== category) return false;
      if (!q) return true;
      return `${t.name} ${t.slug} ${t.category}`.toLowerCase().includes(q);
    });
  }, [all, query, category]);

  return (
    <AdminPage
      title="เทมเพลต"
      subtitle="หน้าเว็บที่เหยื่อเห็นเมื่อเปิดลิงก์ แก้ไขและจัดการเวอร์ชัน"
      campaignCount={undefined}
      actions={
        <div className="flex items-center gap-2">
          <Link
            to="/admin/templates/import"
            className="rounded-control border border-line bg-card px-4 py-2.5 text-sm font-bold text-ink hover:bg-ground hover:no-underline"
          >
            นำเข้าจากลิงก์
          </Link>
          <Link
            to="/admin/templates/new"
            className="inline-flex items-center gap-2 rounded-control bg-action px-4 py-2.5 text-sm font-bold text-white hover:bg-action-hover hover:no-underline"
          >
            <Icon.Plus size={18} />
            สร้างเทมเพลต
          </Link>
        </div>
      }
    >
      <div className="mb-4 flex flex-wrap items-center gap-2">
        <input
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          placeholder="ค้นหาชื่อหรือหมวด…"
          className="w-full max-w-xs rounded-control border border-line bg-card px-3 py-2.5 text-[15px] placeholder:text-[#6b7280] focus:border-action focus:outline-none focus:ring-[3px] focus:ring-tint"
        />
        <select
          value={category}
          onChange={(e) => setCategory(e.target.value)}
          className="cursor-pointer rounded-control border border-line bg-card px-3 py-2.5 text-[15px] focus:border-action focus:outline-none focus:ring-[3px] focus:ring-tint"
        >
          <option value="">ทุกหมวด</option>
          {categories.map((c) => <option key={c} value={c}>{c}</option>)}
        </select>
        <span className="text-[12.5px] text-ink-2">{filtered.length} จาก {all.length} เทมเพลต</span>
      </div>

      {templates.isLoading && (
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-3">
          {[0, 1, 2].map((i) => (
            <div key={i} className="rounded-card bg-card p-4 shadow-card"><Skeleton rows={2} /></div>
          ))}
        </div>
      )}

      {templates.isError && (
        <Panel><ErrorState message="โหลดเทมเพลตไม่สำเร็จ" onRetry={() => void templates.refetch()} /></Panel>
      )}

      {templates.data && filtered.length === 0 && (
        <Panel>
          <EmptyState
            title={all.length === 0 ? 'ยังไม่มีเทมเพลต' : 'ไม่พบเทมเพลตที่ตรงกับเงื่อนไข'}
            action={all.length === 0 ? <Link to="/admin/templates/new" className="font-bold text-action">สร้างเทมเพลตแรก</Link> : undefined}
          />
        </Panel>
      )}

      {filtered.length > 0 && (
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-3">
          {filtered.map((t) => (
            <article key={t.slug} className="rounded-card bg-card p-4 shadow-card">
              <h2 className="m-0 mb-1 truncate text-[15px] font-bold tracking-[-0.01em]" title={t.name}>{t.name}</h2>
              <p className="m-0 mb-2.5 text-[12.5px] text-ink-2">
                <span className="rounded-full bg-gray-tint px-2.5 py-[3px] text-xs font-bold text-ink-2">{t.category || 'ไม่ระบุ'}</span>{' '}
                <StatusPill status={t.status} />
              </p>
              <p className="m-0 mb-3 text-[12.5px] text-ink-2">เวอร์ชัน {t.version ?? 1}</p>
              <div className="flex gap-2">
                <button
                  type="button"
                  onClick={() => setPreviewSlug(t.slug)}
                  className="flex-1 cursor-pointer rounded-control border border-line bg-card px-3 py-2 text-[13px] font-bold text-ink hover:bg-ground"
                >
                  ดูตัวอย่าง
                </button>
                <Link
                  to={`/admin/templates/${encodeURIComponent(t.slug)}/edit`}
                  className="flex-1 rounded-control border border-line bg-card px-3 py-2 text-center text-[13px] font-bold text-ink hover:bg-ground hover:no-underline"
                >
                  แก้ไข
                </Link>
                <button
                  type="button"
                  onClick={() => {
                    if (window.confirm(`ลบเทมเพลต "${t.name}"?\n\nแคมเปญที่ใช้เทมเพลตนี้อยู่จะแสดงหน้าเริ่มต้นแทน`)) {
                      remove.mutate(t.slug);
                    }
                  }}
                  disabled={remove.isPending}
                  className="cursor-pointer rounded-control border border-red-tint bg-card px-3 py-2 text-[13px] font-bold text-red hover:bg-red-tint disabled:opacity-60"
                >
                  ลบ
                </button>
              </div>
            </article>
          ))}
        </div>
      )}

      {/* Rendered preview: the server renders placeholders and injects the
          tracking pixel, so this is what the target actually sees. */}
      <Modal
        open={previewSlug !== null}
        onClose={() => setPreviewSlug(null)}
        title={`ตัวอย่าง · ${all.find((t) => t.slug === previewSlug)?.name ?? previewSlug ?? ''}`}
        subtitle="หน้าตาแบบที่เหยื่อเห็นเมื่อเปิดลิงก์ (ข้อมูลตัวอย่าง)"
        wide
      >
        {preview.isLoading && <Skeleton rows={6} />}
        {preview.isError && (
          <ErrorState message="โหลดตัวอย่างไม่สำเร็จ" onRetry={() => void preview.refetch()} />
        )}
        {preview.data !== undefined && (
          <iframe
            title="Template preview"
            srcDoc={preview.data}
            sandbox="allow-scripts allow-same-origin"
            className="h-[65vh] w-full rounded-control border border-line bg-white"
          />
        )}
      </Modal>
    </AdminPage>
  );
}