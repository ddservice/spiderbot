import { useMemo, useRef, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { AdminPage } from '../../components/Page';
import { EmptyState, ErrorState, Panel, Skeleton } from '../../components/ui';
import { api } from '../../lib/api';

interface Photo {
  id: string;
  name_th?: string;
  name_en?: string;
  primary_category?: string;
  sub_type?: string;
  emotion_tags?: string[];
  viral_score?: number;
  thumb?: string;
  status?: string;
}

const CATEGORY_LABELS: Record<string, string> = {
  character: 'ตัวละคร',
  person: 'บุคคล',
  animal: 'สัตว์',
  meme: 'มีม',
  news: 'ข่าว',
  nature: 'ธรรมชาติ',
  info: 'ข้อมูล',
  illusion: 'ภาพลวง',
  game: 'เกม',
  celebrity: 'ดารา',
  scenery: 'ทิวทัศน์',
  food: 'อาหาร',
  baby: 'เด็ก',
  couple: 'คู่รัก',
  abstract: 'นามธรรม',
};

/** Media library: upload, filter by category, copy URL, delete. */
export function MediaPage() {
  return (
    <AdminPage title="คลังภาพ" subtitle="ภาพสำหรับแคมเปญ Zero-Click">
      <MediaContent />
    </AdminPage>
  );
}

/**
 * The photo library, extracted so the Zero-Click page can embed it as a tab
 * without duplicating the whole page chrome.
 */
export function MediaContent() {
  const qc = useQueryClient();
  const [filter, setFilter] = useState('');
  const [toast, setToast] = useState<string | null>(null);
  const fileRef = useRef<HTMLInputElement>(null);
  const nameRef = useRef<HTMLInputElement>(null);

  const photos = useQuery({
    queryKey: ['photos'],
    queryFn: () => api.get<Photo[]>('/api/zero-click/photos'),
  });

  const upload = useMutation({
    mutationFn: async () => {
      const file = fileRef.current?.files?.[0];
      const nameTh = nameRef.current?.value.trim() ?? '';
      if (!file) throw new Error('กรุณาเลือกไฟล์ภาพ');
      if (!nameTh) throw new Error('กรุณากรอกชื่อภาพ');

      const form = new FormData();
      form.append('photo', file);
      form.append('name_th', nameTh);

      // FormData must go out as-is (no JSON content type).
      const res = await fetch('/admin/photos/upload', {
        method: 'POST',
        credentials: 'same-origin',
        body: form,
      });
      if (!res.ok) throw new Error(`อัปโหลดไม่สำเร็จ (HTTP ${res.status})`);
      return res;
    },
    onSuccess: () => {
      if (fileRef.current) fileRef.current.value = '';
      if (nameRef.current) nameRef.current.value = '';
      void qc.invalidateQueries({ queryKey: ['photos'] });
      showToast('อัปโหลดภาพแล้ว');
    },
  });

  const remove = useMutation({
    mutationFn: (id: string) => api.del(`/api/zero-click/photos/${encodeURIComponent(id)}`),
    onSuccess: () => void qc.invalidateQueries({ queryKey: ['photos'] }),
  });

  const showToast = (message: string) => {
    setToast(message);
    window.setTimeout(() => setToast(null), 2500);
  };

  const all = photos.data ?? [];
  const categories = useMemo(() => {
    const seen = new Set<string>();
    for (const p of all) if (p.primary_category) seen.add(p.primary_category);
    return [...seen].sort();
  }, [all]);
  const list = filter ? all.filter((p) => p.primary_category === filter) : all;

  const copyUrl = async (url?: string) => {
    if (!url) {
      showToast('ภาพนี้ยังไม่มีไฟล์');
      return;
    }
    const absolute = window.location.origin + url;
    try {
      await navigator.clipboard.writeText(absolute);
      showToast('คัดลอกแล้ว: ' + absolute);
    } catch {
      window.prompt('คัดลอก URL นี้:', absolute);
    }
  };

  return (
    <>
      <Panel className="mb-5">
        <h2 className="m-0 mb-3 text-base font-bold">อัปโหลดภาพ</h2>
        <form
          onSubmit={(e) => {
            e.preventDefault();
            upload.mutate();
          }}
          className="flex flex-wrap items-end gap-3"
        >
          <div className="min-w-40 flex-1">
            <label htmlFor="photoName" className="mb-1.5 block text-[13.5px] font-medium">ชื่อภาพ</label>
            <input
              id="photoName"
              ref={nameRef}
              placeholder="เช่น หมีน่ารัก"
              className="w-full rounded-control border border-line bg-card px-3 py-2.5 text-[15px] placeholder:text-[#6b7280] focus:border-action focus:outline-none focus:ring-[3px] focus:ring-tint"
            />
          </div>
          <div className="min-w-48 flex-1">
            <label htmlFor="photoFile" className="mb-1.5 block text-[13.5px] font-medium">ไฟล์ภาพ</label>
            <input
              id="photoFile"
              ref={fileRef}
              type="file"
              accept="image/jpeg,image/png,image/webp"
              className="w-full rounded-control border border-line bg-card px-3 py-2 text-[13.5px] file:mr-3 file:rounded-lg file:border-0 file:bg-gray-tint file:px-3 file:py-1.5 file:font-bold file:text-ink"
            />
          </div>
          <button
            type="submit"
            disabled={upload.isPending}
            className="cursor-pointer rounded-control border-none bg-action px-4 py-2.5 text-sm font-bold text-white hover:bg-action-hover disabled:opacity-60"
          >
            {upload.isPending ? 'กำลังอัปโหลด…' : 'อัปโหลด'}
          </button>
        </form>
        {upload.error && <p className="mb-0 mt-3 text-[13px] text-red">{upload.error.message}</p>}
        <p className="mb-0 mt-2 text-[12.5px] text-ink-2">รับ JPG, PNG, WebP ขนาดไม่เกิน 10 MB</p>
      </Panel>

      <div className="mb-5 flex flex-wrap gap-2">
        <button
          type="button"
          onClick={() => setFilter('')}
          className={`cursor-pointer rounded-control px-3 py-1.5 text-[13px] font-bold ${filter === '' ? 'border-none bg-action text-white' : 'border border-line bg-card text-ink hover:bg-ground'}`}
        >
          ทั้งหมด
        </button>
        {categories.map((cat) => (
          <button
            key={cat}
            type="button"
            onClick={() => setFilter(cat)}
            className={`cursor-pointer rounded-control px-3 py-1.5 text-[13px] font-bold ${filter === cat ? 'border-none bg-action text-white' : 'border border-line bg-card text-ink hover:bg-ground'}`}
          >
            {CATEGORY_LABELS[cat] ?? cat}
          </button>
        ))}
      </div>

      {photos.isLoading && (
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-3">
          {[0, 1, 2].map((i) => (
            <div key={i} className="rounded-card bg-card p-4 shadow-card"><Skeleton rows={2} /></div>
          ))}
        </div>
      )}

      {photos.isError && (
        <Panel><ErrorState message="โหลดภาพไม่สำเร็จ" onRetry={() => void photos.refetch()} /></Panel>
      )}

      {photos.data && list.length === 0 && (
        <Panel>
          <EmptyState
            title={all.length === 0 ? 'ยังไม่มีภาพ อัปโหลดภาพแรกเพื่อใช้กับ Zero-Click' : 'ไม่พบภาพในหมวดนี้'}
          />
        </Panel>
      )}

      {list.length > 0 && (
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-3">
          {list.map((p) => (
            <article key={p.id} className="rounded-card bg-card p-4 shadow-card">
              {p.thumb ? (
                <img
                  src={p.thumb}
                  alt={p.name_th ?? ''}
                  loading="lazy"
                  className="h-[150px] w-full rounded-lg bg-gray-tint object-cover"
                />
              ) : (
                <div className="flex h-[150px] w-full items-center justify-center rounded-lg bg-gray-tint text-[13px] text-ink-2">
                  {CATEGORY_LABELS[p.primary_category ?? ''] ?? 'ไม่มีภาพตัวอย่าง'}
                </div>
              )}
              <div className="mt-3 flex items-start justify-between gap-2">
                <h2 className="m-0 truncate text-[15px] font-bold" title={p.name_th}>{p.name_th ?? p.name_en ?? 'ไม่มีชื่อ'}</h2>
                <span className="shrink-0 rounded-full bg-blue-tint px-2.5 py-[3px] text-xs font-bold text-blue" title="Viral score">
                  {p.viral_score ?? 0}
                </span>
              </div>
              <p className="m-0 mb-2.5 text-[12.5px] text-ink-2">
                {CATEGORY_LABELS[p.primary_category ?? ''] ?? p.primary_category ?? 'ทั่วไป'}
                {p.sub_type ? ` · ${p.sub_type}` : ''}
              </p>
              {(p.emotion_tags ?? []).length > 0 && (
                <div className="mb-2.5 flex flex-wrap gap-1">
                  {(p.emotion_tags ?? []).slice(0, 4).map((tag) => (
                    <span key={tag} className="rounded-full bg-gray-tint px-2 py-[3px] text-[11.5px] text-ink-2">{tag}</span>
                  ))}
                </div>
              )}
              <div className="flex gap-2">
                <button
                  type="button"
                  onClick={() => void copyUrl(p.thumb)}
                  className="flex-1 cursor-pointer rounded-control border border-line bg-card px-3 py-2 text-[13px] font-bold text-ink hover:bg-ground"
                >
                  คัดลอก URL
                </button>
                <button
                  type="button"
                  onClick={() => {
                    if (window.confirm('ลบภาพนี้? แคมเปญที่ใช้ภาพนี้จะแสดงภาพว่าง')) remove.mutate(p.id);
                  }}
                  className="cursor-pointer rounded-control border border-red-tint bg-card px-3 py-2 text-[13px] font-bold text-red hover:bg-red-tint"
                >
                  ลบ
                </button>
              </div>
            </article>
          ))}
        </div>
      )}

      {toast && (
        <div
          role="status"
          className="fixed bottom-6 left-1/2 z-50 max-w-[90vw] -translate-x-1/2 truncate rounded-control bg-ink px-5 py-3 text-sm text-white shadow-lift"
        >
          {toast}
        </div>
      )}
    </>
  );
}