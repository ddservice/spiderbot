import { useState } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { AdminPage } from '../../components/Page';
import { Panel } from '../../components/ui';
import { Field, TextInput } from '../../components/forms';
import { api } from '../../lib/api';

/**
 * Create a template from a link.
 *
 * The competitor's version copies the target page. This builds a share card from the
 * metadata the page publishes for sharing — the OpenGraph fields LINE and Facebook read
 * when a link is pasted — so the card keeps working when the site changes its markup,
 * and it belongs to this deployment instead of imitating another.
 *
 * Preview first, save second: a wrong or empty link never becomes a campaign.
 */

interface Preview {
  url: string;
  final_url: string;
  title: string;
  description: string;
  image: string;
  site_name: string;
  favicon: string;
  domain: string;
}

interface PreviewResponse {
  preview: Preview;
  html: string;
  suggested: {
    name: string;
    slug: string;
    category: string;
    og_title: string;
    og_description: string;
    og_image_url: string;
    redirect_url: string;
    display_url: string;
  };
}

export function TemplateImportPage() {
  const qc = useQueryClient();

  const [url, setUrl] = useState('');
  const [name, setName] = useState('');
  const [slug, setSlug] = useState('');
  const [redirectTo, setRedirectTo] = useState('');
  const [result, setResult] = useState<PreviewResponse | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [saved, setSaved] = useState<string | null>(null);

  const runPreview = async () => {
    setError(null);
    setSaved(null);
    setResult(null);
    setBusy(true);
    try {
      const res = await api.post<PreviewResponse>('/api/phishing/templates/import/preview', { url });
      setResult(res);
      setName(res.suggested.name);
      setSlug(res.suggested.slug);
      setRedirectTo(res.suggested.redirect_url);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'ดึงข้อมูลไม่สำเร็จ');
    } finally {
      setBusy(false);
    }
  };

  const runSave = async () => {
    setError(null);
    setBusy(true);
    try {
      await api.post('/api/phishing/templates/import/save', {
        url,
        name,
        slug,
        category: result?.suggested.category ?? 'social',
        redirect_url: redirectTo,
      });
      setSaved(slug);
      void qc.invalidateQueries({ queryKey: ['templates'] });
    } catch (e) {
      setError(e instanceof Error ? e.message : 'บันทึกไม่สำเร็จ');
    } finally {
      setBusy(false);
    }
  };

  return (
    <AdminPage
      title="Import Template from Link"
      subtitle="ดึงข้อมูลที่หน้าเว็บประกาศไว้สำหรับแชร์ แล้วสร้างเป็นการ์ดแชร์ของเราเอง"
    >
      <div className="grid grid-cols-1 gap-5 lg:grid-cols-[1fr_1fr]">
        <div className="space-y-5">
          <Panel title="ลิงก์ต้นทาง" subtitle="รองรับ https เท่านั้น และไม่ดึงที่อยู่ภายในเครือข่าย">
            <Field label="URL" hint="เช่น ลิงก์โพสต์ เพจ คลิป หรือหน้าโปรโมชั่น" htmlFor="impUrl">
              <TextInput
                id="impUrl"
                value={url}
                onChange={(e) => setUrl(e.target.value)}
                placeholder="https://…"
                inputMode="url"
              />
            </Field>
            <button
              type="button"
              onClick={() => void runPreview()}
              disabled={busy || url.trim().length < 8}
              className="w-full cursor-pointer rounded-control border-none bg-action py-3 text-[15px] font-bold text-white disabled:cursor-not-allowed disabled:opacity-50"
            >
              {busy ? 'กำลังดึงข้อมูล…' : 'ดึงข้อมูล'}
            </button>
            {error && <p className="mb-0 mt-3 text-[13px] text-red">{error}</p>}
          </Panel>

          {result && (
            <Panel title="ตั้งค่าเทมเพลต" subtitle="แก้ไขก่อนบันทึกได้">
              <Field label="ชื่อเทมเพลต" htmlFor="impName">
                <TextInput id="impName" value={name} onChange={(e) => setName(e.target.value)} />
              </Field>
              <Field label="Slug" hint="ใช้ใน URL ของเทมเพลต ต้องไม่ซ้ำ" htmlFor="impSlug">
                <TextInput id="impSlug" value={slug} onChange={(e) => setSlug(e.target.value)} />
              </Field>
              <Field label="ปลายทางเมื่อกดเปิด" hint="ค่าเริ่มต้นคือลิงก์ต้นทาง" htmlFor="impRedir">
                <TextInput id="impRedir" value={redirectTo} onChange={(e) => setRedirectTo(e.target.value)} />
              </Field>
              <button
                type="button"
                onClick={() => void runSave()}
                disabled={busy || !slug.trim()}
                className="w-full cursor-pointer rounded-control border-none bg-action py-3 text-[15px] font-bold text-white disabled:cursor-not-allowed disabled:opacity-50"
              >
                {busy ? 'กำลังบันทึก…' : 'บันทึกเป็นเทมเพลต'}
              </button>
              {saved && (
                <p className="mb-0 mt-3 text-[13px] text-green">
                  บันทึกแล้ว: <b>{saved}</b> — ไปที่เมนู เทมเพลต เพื่อสร้างแคมเปญ
                </p>
              )}
            </Panel>
          )}
        </div>

        <Panel title="ตัวอย่างการ์ด" subtitle="สิ่งที่ผู้รับเห็นเมื่อลิงก์ถูกส่งในแชท">
          {!result && (
            <p className="mb-0 text-[13px] text-ink-2">
              วางลิงก์แล้วกดดึงข้อมูล — ตัวอย่างจะแสดงที่นี่ก่อนบันทึก
            </p>
          )}
          {result && (
            <div className="rounded-card border border-line bg-ground p-3">
              <div className="overflow-hidden rounded-lg bg-card">
                <div className="aspect-[1.91/1] bg-[#dfe5ec]">
                  {result.preview.image ? (
                    <img
                      src={result.preview.image}
                      alt=""
                      className="h-full w-full object-cover"
                      loading="lazy"
                    />
                  ) : (
                    <div className="flex h-full items-center justify-center text-[12px] text-ink-3">
                      ไม่มีภาพตัวอย่าง
                    </div>
                  )}
                </div>
                <div className="p-3.5">
                  <div className="text-[10.5px] uppercase tracking-wide text-ink-3">
                    {result.preview.domain}
                  </div>
                  <div className="mt-1 text-[15px] font-bold leading-snug">
                    {result.preview.title}
                  </div>
                  {result.preview.description && (
                    <div className="mt-1 line-clamp-3 text-[12.5px] leading-relaxed text-ink-2">
                      {result.preview.description}
                    </div>
                  )}
                </div>
              </div>
            </div>
          )}

          {result && (
            <div className="mt-4 space-y-1 text-[12px] text-ink-2">
              <Row k="โดเมน" v={result.preview.domain} />
              <Row k="ปลายทางจริง" v={result.preview.final_url} />
              <Row k="OG title" v={result.preview.title} />
              <Row k="OG image" v={result.preview.image || '—'} />
              <Row k="ขนาด HTML" v={`${result.html.length} ตัวอักษร`} />
            </div>
          )}

          <p className="mb-0 mt-4 text-[11.5px] leading-relaxed text-ink-3">
            การ์ดนี้สร้างจาก metadata ที่เว็บต้นทางประกาศไว้เพื่อการแชร์ ไม่ได้คัดลอกหน้าเว็บ
            และไม่มีฟอร์มหรือการขอสิทธิ์ใด ๆ
          </p>
        </Panel>
      </div>
    </AdminPage>
  );
}

function Row({ k, v }: { k: string; v: string }) {
  return (
    <div className="flex gap-2">
      <span className="w-[86px] shrink-0 text-ink-3">{k}</span>
      <span className="min-w-0 flex-1 break-all">{v}</span>
    </div>
  );
}
