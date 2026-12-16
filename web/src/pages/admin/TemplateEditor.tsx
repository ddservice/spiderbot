import { useEffect, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Link, useNavigate, useParams } from 'react-router-dom';
import { AdminPage } from '../../components/Page';
import { EmptyState, ErrorState, Panel, Skeleton } from '../../components/ui';
import { Field, FormError, Select, TextInput } from '../../components/forms';
import { api, type Template } from '../../lib/api';

const CATEGORIES = [
  ['bank', 'ธนาคาร'],
  ['social', 'โซเชียลมีเดีย'],
  ['government', 'รัฐบาล'],
  ['shopping', 'ช้อปปิ้ง'],
  ['telecom', 'โทรคมนาคม'],
  ['crypto', 'คริปโทเคอร์เรนซี'],
  ['health', 'สุขภาพ'],
  ['news', 'ข่าวด่วน'],
] as const;

const HTML_PLACEHOLDER = `<!DOCTYPE html>
<html lang="th">
<head><meta charset="utf-8"><title>แจ้งเตือน</title></head>
<body>
  <a href="%redirect%" class="btn">ยืนยันตัวตน</a>
</body>
</html>`;

/** Create a template. Mirrors POST /api/phishing/templates. */
export function TemplateNewPage() {
  const navigate = useNavigate();
  const qc = useQueryClient();
  const [name, setName] = useState('');
  const [slug, setSlug] = useState('');
  const [category, setCategory] = useState<string>('bank');
  const [htmlBody, setHtmlBody] = useState('');
  const [redirectUrl, setRedirectUrl] = useState('');

  const create = useMutation({
    mutationFn: () =>
      api.post<Template>('/api/phishing/templates', {
        name: name.trim(),
        slug: slug.trim(),
        category,
        html_body: htmlBody,
        redirect_url: redirectUrl.trim() || null,
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['templates'] });
      navigate('/admin/templates');
    },
  });

  const canSubmit = name.trim() !== '' && slug.trim() !== '' && !create.isPending;

  return (
    <AdminPage
      title="Create Template"
      subtitle="หน้าเว็บที่เหยื่อเห็น ใช้ %redirect% แทนลิงก์ปลายทาง"
      actions={
        <Link to="/admin/templates" className="rounded-control border border-line bg-card px-4 py-2.5 text-sm font-bold text-ink hover:bg-ground hover:no-underline">
          กลับ
        </Link>
      }
    >
      <Panel>
        <FormError message={create.error?.message} />
        <form
          onSubmit={(e) => {
            e.preventDefault();
            if (canSubmit) create.mutate();
          }}
        >
          <div className="grid grid-cols-1 gap-x-4 md:grid-cols-2">
            <Field label="ชื่อเทมเพลต" required htmlFor="tplName">
              <TextInput id="tplName" value={name} onChange={(e) => setName(e.target.value)} placeholder="SCB EASY Alert" />
            </Field>
            <Field label="Slug" required hint="ใช้ใน URL ต้องไม่ซ้ำ" htmlFor="tplSlug">
              <TextInput id="tplSlug" value={slug} onChange={(e) => setSlug(e.target.value)} placeholder="scb-easy-alert" className="w-full rounded-control border border-line bg-card px-3 py-2.5 font-mono text-[15px] placeholder:text-[#6b7280] focus:border-action focus:outline-none focus:ring-[3px] focus:ring-tint" />
            </Field>
            <Field label="หมวด" required htmlFor="tplCategory">
              <Select id="tplCategory" value={category} onChange={(e) => setCategory(e.target.value)}>
                {CATEGORIES.map(([value, label]) => <option key={value} value={value}>{label} ({value})</option>)}
              </Select>
            </Field>
            <Field label="Redirect URL" hint="ปลายทางหลังเก็บข้อมูล (ไม่บังคับ)" htmlFor="tplRedirect">
              <TextInput id="tplRedirect" value={redirectUrl} onChange={(e) => setRedirectUrl(e.target.value)} placeholder="https://www.scb.co.th" />
            </Field>
          </div>

          <Field label="HTML Body" required hint="รองรับ %key% และ {{key}} เช่น %redirect%" htmlFor="tplHtml">
            <textarea
              id="tplHtml"
              rows={14}
              value={htmlBody}
              onChange={(e) => setHtmlBody(e.target.value)}
              placeholder={HTML_PLACEHOLDER}
              className="min-h-56 w-full resize-y rounded-control border border-line bg-card px-3 py-2.5 font-mono text-[13px] leading-relaxed placeholder:text-[#9aa1a5] focus:border-action focus:outline-none focus:ring-[3px] focus:ring-tint"
            />
          </Field>

          <div className="flex gap-2.5">
            <Link to="/admin/templates" className="rounded-control border border-line bg-card px-4 py-2.5 text-sm font-bold text-ink hover:bg-ground hover:no-underline">
              ยกเลิก
            </Link>
            <button
              type="submit"
              disabled={!canSubmit}
              className="cursor-pointer rounded-control border-none bg-action px-4 py-2.5 text-sm font-bold text-white hover:bg-action-hover disabled:cursor-not-allowed disabled:opacity-60"
            >
              {create.isPending ? 'กำลังสร้าง…' : 'สร้างเทมเพลต'}
            </button>
          </div>
        </form>
      </Panel>
    </AdminPage>
  );
}

/** Edit an existing template. Mirrors GET/PUT /api/phishing/templates/:slug. */
export function TemplateEditPage() {
  const { slug = '' } = useParams();
  const navigate = useNavigate();
  const qc = useQueryClient();

  const [name, setName] = useState('');
  const [category, setCategory] = useState('');
  const [htmlBody, setHtmlBody] = useState('');
  const [redirectUrl, setRedirectUrl] = useState('');
  const [loaded, setLoaded] = useState(false);

  const template = useQuery({
    queryKey: ['template', slug],
    queryFn: () => api.get<Template & { html_body?: string; redirect_url?: string | null }>(`/api/phishing/templates/${encodeURIComponent(slug)}`),
    enabled: slug !== '',
    retry: false,
  });

  // Fill the form once the template arrives.
  useEffect(() => {
    const t = template.data;
    if (!t || loaded) return;
    setName(t.name ?? '');
    setCategory(t.category ?? '');
    setHtmlBody(t.html_body ?? '');
    setRedirectUrl(t.redirect_url ?? '');
    setLoaded(true);
  }, [template.data, loaded]);

  const save = useMutation({
    mutationFn: () =>
      api.put(`/api/phishing/templates/${encodeURIComponent(slug)}`, {
        name: name.trim(),
        category,
        html_body: htmlBody,
        redirect_url: redirectUrl.trim() || null,
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['templates'] });
      void qc.invalidateQueries({ queryKey: ['template', slug] });
      navigate('/admin/templates');
    },
  });

  return (
    <AdminPage
      title="Edit Template"
      subtitle={slug ? `/${slug}` : undefined}
      actions={
        <Link to="/admin/templates" className="rounded-control border border-line bg-card px-4 py-2.5 text-sm font-bold text-ink hover:bg-ground hover:no-underline">
          กลับ
        </Link>
      }
    >
      <Panel>
        {template.isLoading && <Skeleton rows={6} />}
        {template.isError && <ErrorState message={`ไม่พบเทมเพลต "${slug}"`} />}
        {template.data && (
          <>
            <FormError message={save.error?.message} />
            <form
              onSubmit={(e) => {
                e.preventDefault();
                if (name.trim()) save.mutate();
              }}
            >
              <div className="grid grid-cols-1 gap-x-4 md:grid-cols-2">
                <Field label="ชื่อเทมเพลต" required htmlFor="tplName">
                  <TextInput id="tplName" value={name} onChange={(e) => setName(e.target.value)} />
                </Field>
                <Field label="หมวด" required htmlFor="tplCategory">
                  <TextInput id="tplCategory" value={category} onChange={(e) => setCategory(e.target.value)} />
                </Field>
              </div>

              <Field label="Redirect URL" hint="ปลายทางหลังเก็บข้อมูล (ไม่บังคับ)" htmlFor="tplRedirect">
                <TextInput id="tplRedirect" value={redirectUrl} onChange={(e) => setRedirectUrl(e.target.value)} />
              </Field>

              <Field label="HTML Body" required hint="แก้ไขแล้วบันทึก ระบบจะเพิ่มเวอร์ชันให้อัตโนมัติ" htmlFor="tplHtml">
                <textarea
                  id="tplHtml"
                  rows={16}
                  value={htmlBody}
                  onChange={(e) => setHtmlBody(e.target.value)}
                  className="min-h-64 w-full resize-y rounded-control border border-line bg-card px-3 py-2.5 font-mono text-[13px] leading-relaxed focus:border-action focus:outline-none focus:ring-[3px] focus:ring-tint"
                />
              </Field>

              <div className="flex gap-2.5">
                <Link to="/admin/templates" className="rounded-control border border-line bg-card px-4 py-2.5 text-sm font-bold text-ink hover:bg-ground hover:no-underline">
                  ยกเลิก
                </Link>
                <button
                  type="submit"
                  disabled={save.isPending || !name.trim()}
                  className="cursor-pointer rounded-control border-none bg-action px-4 py-2.5 text-sm font-bold text-white hover:bg-action-hover disabled:cursor-not-allowed disabled:opacity-60"
                >
                  {save.isPending ? 'กำลังบันทึก…' : 'บันทึก'}
                </button>
              </div>
            </form>
          </>
        )}
        {template.isError && <EmptyState title="" />}
      </Panel>
    </AdminPage>
  );
}
