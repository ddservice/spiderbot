import { useMemo, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { AdminPage } from '../../components/Page';
import { Icon } from '../../components/Icons';
import { EmptyState, ErrorState, Panel, Skeleton, formatDate, formatNumber } from '../../components/ui';
import { Field, Select, TextInput } from '../../components/forms';
import { api } from '../../lib/api';

/**
 * Zero-click delivery.
 *
 * The competitor documents this as five screens (channel → target → message →
 * image → open app). Here it is one screen with a clear left-to-right order, and
 * the part that actually matters — what the recipient will see and which app opens
 * — is shown before anything is created.
 *
 * The backend already records a pixel per campaign, so the image URL carries the
 * tracking id and every load is logged without the recipient doing anything.
 */

interface Photo {
  id: string;
  name_th?: string;
  primary_category?: string;
  emotion_tags?: string[];
  viral_score?: number;
  thumb?: string;
  source_url?: string;
}

interface Target {
  id: string;
  name: string;
}

interface ZeroCampaign {
  id: string;
  name: string;
  channel?: string;
  status?: string;
  pixel_count?: number;
  click_count?: number;
  share_count?: number;
  created_at?: string;
}

interface ShareResult {
  share_url?: string;
  share_link?: string;
  link?: string;
  short_code?: string;
}

const CHANNELS = [
  {
    key: 'line',
    label: 'LINE',
    hint: 'Share Picker',
    accent: '#06c755',
    tint: 'bg-tint text-action border-action',
    idle: 'border-line bg-card',
  },
  {
    key: 'sms',
    label: 'SMS',
    hint: 'Messages',
    accent: '#1d4ed8',
    tint: 'bg-blue-tint text-blue border-blue',
    idle: 'border-line bg-card',
  },
  {
    key: 'telegram',
    label: 'Telegram',
    hint: 'เลือกแชท',
    accent: '#6d28d9',
    tint: 'bg-purple-tint text-purple border-purple',
    idle: 'border-line bg-card',
  },
] as const;

type ChannelKey = (typeof CHANNELS)[number]['key'];

/** Builds the deep link that opens the target app with the text pre-filled. */
function appLink(channel: ChannelKey, text: string, phone: string): string {
  const encoded = encodeURIComponent(text);
  switch (channel) {
    case 'line':
      // LINE accepts text pre-fill through the message scheme; an image cannot be
      // attached by URL, so the link is what carries the tracking.
      return `https://line.me/R/msg/text/?${encoded}`;
    case 'sms':
      return phone ? `sms:${phone.replace(/\s/g, '')}?body=${encoded}` : `sms:?body=${encoded}`;
    case 'telegram':
      return `https://t.me/share/url?url=${encoded}&text=`;
    default:
      return '';
  }
}

export function ZeroClickPage() {
  const qc = useQueryClient();

  const [channel, setChannel] = useState<ChannelKey>('line');
  const [name, setName] = useState('');
  const [targetId, setTargetId] = useState('');
  const [message, setMessage] = useState('');
  const [phone, setPhone] = useState('');
  const [photoId, setPhotoId] = useState('');
  const [made, setMade] = useState<{ campaign: ZeroCampaign; share: string } | null>(null);
  const [copied, setCopied] = useState<string | null>(null);

  const photos = useQuery({ queryKey: ['photos'], queryFn: () => api.get<Photo[]>('/api/zero-click/photos') });
  const targets = useQuery({ queryKey: ['targets'], queryFn: () => api.get<Target[]>('/api/phishing/targets') });
  const campaigns = useQuery({
    queryKey: ['zero-click', 'campaigns'],
    queryFn: () => api.get<ZeroCampaign[]>('/api/zero-click/campaigns'),
  });

  const selectedPhoto = useMemo(
    () => (photos.data ?? []).find((p) => p.id === photoId),
    [photos.data, photoId]
  );

  const create = useMutation({
    mutationFn: async () => {
      const campaign = await api.post<ZeroCampaign>('/api/zero-click/campaigns', {
        name: name.trim() || `Zero-Click ${channel.toUpperCase()}`,
        target_id: targetId,
        channel,
        message: message.trim(),
        card_message: message.trim(),
        photo_id: photoId || null,
      });
      // The share call returns the tracked link; fall back to the campaign id so the
      // UI still has something usable if the endpoint answers without a link.
      let share = '';
      try {
        const res = await api.post<ShareResult>(`/api/zero-click/campaigns/${campaign.id}/share`);
        share = res?.share_url || res?.share_link || res?.link || '';
      } catch {
        share = '';
      }
      return { campaign, share };
    },
    onSuccess: (data) => {
      setMade(data);
      void qc.invalidateQueries({ queryKey: ['zero-click', 'campaigns'] });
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

  const activePhoto = selectedPhoto?.thumb || selectedPhoto?.source_url || '';
  const trackedImage = made
    ? `/zero-click/track/pixel/${made.campaign.id}`
    : photoId
      ? `/zero-click/track/pixel/${photoId}`
      : '';

  const finalText = useMemo(() => {
    const link = made ? absolute(made.share) : '';
    const body = message.trim() || 'ดูภาพนี้สิ';
    return link ? `${body}\n${link}` : body;
  }, [made, message]);

  const canCreate = name.trim() !== '' || message.trim() !== '';

  return (
    <AdminPage
      title="Zero-Click"
      subtitle="ส่งภาพหรือลิงก์ผ่าน LINE, SMS, Telegram แล้ววัดผลด้วย pixel และคลิก"
    >
      {!made && (
        <div className="grid grid-cols-1 gap-5 lg:grid-cols-[1.1fr_1fr]">
          {/* left: compose */}
          <div className="space-y-5">
            <Panel title="1 · ช่องทาง" subtitle="เลือกแอปที่ใช้ส่ง ระบบจะปรับปุ่มและช่องกรอกให้">
              <div className="grid grid-cols-3 gap-2.5">
                {CHANNELS.map((c) => {
                  const on = c.key === channel;
                  return (
                    <button
                      key={c.key}
                      type="button"
                      onClick={() => setChannel(c.key)}
                      className={`cursor-pointer rounded-control border-2 px-3 py-3 text-left transition-colors ${on ? c.tint : c.idle}`}
                      style={on ? { borderColor: c.accent } : undefined}
                    >
                      <div className="text-[14px] font-bold">{c.label}</div>
                      <div className="mt-0.5 text-[11.5px] opacity-70">{c.hint}</div>
                    </button>
                  );
                })}
              </div>
              {channel === 'sms' && (
                <div className="mt-4">
                  <Field label="เบอร์ผู้รับ" hint="อย่างน้อย 9 หลัก ระบบจะเตรียมให้แอปข้อความ" htmlFor="zcPhone">
                    <TextInput
                      id="zcPhone"
                      type="tel"
                      inputMode="numeric"
                      value={phone}
                      onChange={(e) => setPhone(e.target.value)}
                      placeholder="08X-XXX-XXXX"
                    />
                  </Field>
                </div>
              )}
            </Panel>

            <Panel title="2 · เป้าหมายและข้อความ" subtitle="ชื่อสำหรับค้นหาภายหลัง และข้อความที่จะแสดงในแชท">
              <Field label="ชื่อรายการ" hint="ใช้แยกงานและค้นหาผลย้อนหลัง" htmlFor="zcName">
                <TextInput
                  id="zcName"
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  placeholder="เช่น ลูกค้า A 12 ธ.ค."
                />
              </Field>
              <Field label="เป้าหมาย (Target)" htmlFor="zcTarget">
                {targets.isLoading ? (
                  <Skeleton rows={1} />
                ) : (
                  <Select id="zcTarget" value={targetId} onChange={(e) => setTargetId(e.target.value)}>
                    <option value="">เลือกเป้าหมาย</option>
                    {(targets.data ?? []).map((t) => (
                      <option key={t.id} value={t.id}>{t.name}</option>
                    ))}
                  </Select>
                )}
              </Field>
              <Field label="ข้อความกำกับ" hint="ไม่บังคับ — บางช่องทางส่งข้อความพร้อมภาพไม่ได้" htmlFor="zcMessage">
                <textarea
                  id="zcMessage"
                  rows={3}
                  value={message}
                  onChange={(e) => setMessage(e.target.value)}
                  placeholder="เช่น ดูภาพนี้สิ น่ารักมาก"
                  className="min-h-[76px] w-full resize-y rounded-control border border-line bg-card px-3 py-2.5 text-[15px] placeholder:text-[#6b7280] focus:border-action focus:outline-none focus:ring-[3px] focus:ring-tint"
                />
              </Field>
            </Panel>

            <Panel title="3 · ภาพ" subtitle="ภาพคือสิ่งที่ผู้รับเห็นก่อนตัดสินใจแตะ">
              {photos.isLoading && <Skeleton rows={3} />}
              {photos.isError && <ErrorState message="โหลดคลังภาพไม่สำเร็จ" onRetry={() => void photos.refetch()} />}
              {photos.data && photos.data.length === 0 && (
                <EmptyState
                  title="คลังภาพว่าง"
                  hint="อัปโหลดภาพที่เมนู คลังภาพ ก่อนส่ง"
                  action={<a href="/app/admin/media" className="font-bold text-action">ไปที่คลังภาพ</a>}
                />
              )}
              {photos.data && photos.data.length > 0 && (
                <div className="grid max-h-[280px] grid-cols-3 gap-2 overflow-y-auto sm:grid-cols-4">
                  {photos.data.map((p) => {
                    const on = p.id === photoId;
                    const src = p.thumb || p.source_url || '';
                    return (
                      <button
                        key={p.id}
                        type="button"
                        onClick={() => setPhotoId(on ? '' : p.id)}
                        title={p.name_th ?? ''}
                        className={`relative aspect-square cursor-pointer overflow-hidden rounded-control border-2 transition-colors ${on ? 'border-action' : 'border-line hover:border-line-strong'}`}
                      >
                        {src ? (
                          <img src={src} alt={p.name_th ?? ''} loading="lazy" className="h-full w-full object-cover" />
                        ) : (
                          <span className="flex h-full items-center justify-center bg-ground text-[11px] text-ink-2">
                            {(p.primary_category ?? 'ภาพ').slice(0, 8)}
                          </span>
                        )}
                        {on && (
                          <span className="absolute right-1 top-1 flex h-5 w-5 items-center justify-center rounded-full bg-action text-white">
                            <Icon.Check size={13} />
                          </span>
                        )}
                      </button>
                    );
                  })}
                </div>
              )}
            </Panel>
          </div>

          {/* right: preview + action */}
          <div className="space-y-5">
            <Panel title="ตัวอย่างในแชท" subtitle="สิ่งที่ผู้รับจะเห็น">
              <div className="rounded-card border border-line bg-ground p-3">
                <div className="flex gap-2.5">
                  <div className="h-[92px] w-[92px] shrink-0 overflow-hidden rounded-lg bg-card">
                    {activePhoto ? (
                      <img src={activePhoto} alt="" className="h-full w-full object-cover" />
                    ) : (
                      <div className="flex h-full items-center justify-center text-[11px] text-ink-3">ไม่มีภาพ</div>
                    )}
                  </div>
                  <div className="min-w-0 flex-1">
                    <div className="truncate text-[13px] font-medium text-ink">
                      {message.trim() || 'ข้อความกำกับ'}
                    </div>
                    <div className="mt-1.5 truncate font-mono text-[11px] text-ink-2">
                      {'ลิงก์จะแสดงหลังสร้าง'}
                    </div>
                  </div>
                </div>
              </div>

              {trackedImage && (
                <div className="mt-3 rounded-control bg-card p-2.5 text-[12px] text-ink-2">
                  <span className="font-bold text-action">pixel:</span>{' '}
                  <span className="font-mono break-all">{trackedImage}</span>
                  <div className="mt-1">ทุกครั้งที่ภาพถูกโหลด ระบบบันทึก IP อุปกรณ์ และเวลา</div>
                </div>
              )}

              <button
                type="button"
                disabled={!canCreate || create.isPending}
                onClick={() => create.mutate()}
                className="mt-4 w-full cursor-pointer rounded-control border-none bg-action py-3 text-[15px] font-bold text-white hover:bg-action-hover disabled:cursor-not-allowed disabled:opacity-60"
              >
                {create.isPending ? 'กำลังสร้าง…' : 'สร้างและเตรียมส่ง'}
              </button>
              {create.error && <p className="mb-0 mt-2 text-[13px] text-red">{create.error.message}</p>}
              {!canCreate && (
                <p className="mb-0 mt-2 text-[12.5px] text-ink-2">กรอกชื่อรายการหรือข้อความก่อน</p>
              )}
            </Panel>

            <Panel title="ผลที่ผ่านมา" subtitle={`${(campaigns.data ?? []).length} รายการ`}>
              {campaigns.isLoading && <Skeleton rows={3} />}
              {campaigns.data && campaigns.data.length === 0 && <EmptyState title="ยังไม่มีรายการ" />}
              {campaigns.data && campaigns.data.length > 0 && (
                <div className="max-h-[240px] overflow-y-auto">
                  <table className="w-full border-collapse text-[13px]">
                    <thead>
                      <tr>
                        <th scope="col" className="border-b border-line px-2 py-1.5 text-left text-[12px] font-medium text-ink-2">ชื่อ</th>
                        <th scope="col" className="border-b border-line px-2 py-1.5 text-right text-[12px] font-medium text-ink-2">Pixel</th>
                        <th scope="col" className="border-b border-line px-2 py-1.5 text-right text-[12px] font-medium text-ink-2">คลิก</th>
                      </tr>
                    </thead>
                    <tbody>
                      {campaigns.data.slice(0, 8).map((c) => (
                        <tr key={c.id} className="hover:bg-ground">
                          <td className="border-b border-ground px-2 py-2">
                            <div className="truncate font-medium">{c.name}</div>
                            <div className="text-[11px] text-ink-3">{formatDate(c.created_at)}</div>
                          </td>
                          <td className="border-b border-ground px-2 py-2 text-right tabular-nums">{formatNumber(c.pixel_count)}</td>
                          <td className="border-b border-ground px-2 py-2 text-right tabular-nums">{formatNumber(c.click_count)}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}
            </Panel>
          </div>
        </div>
      )}

      {/* result: the send step */}
      {made && (
        <div className="mx-auto max-w-[640px] space-y-5">
          <Panel title="พร้อมส่ง" subtitle={`${channel.toUpperCase()} · ${made.campaign.name}`}>
            <div className="mb-3 rounded-control bg-ground p-3">
              <div className="mb-1 text-[12px] text-ink-2">ลิงก์ติดตาม</div>
              <div className="break-all font-mono text-[13px]">{made.share ? absolute(made.share) : '—'}</div>
            </div>

            <div className="mb-4 rounded-control bg-ground p-3">
              <div className="mb-1 text-[12px] text-ink-2">ข้อความที่จะส่ง</div>
              <pre className="m-0 whitespace-pre-wrap break-words font-sans text-[13.5px] leading-relaxed">{finalText}</pre>
            </div>

            <div className="flex flex-wrap gap-2">
              <button
                type="button"
                onClick={() => void copy('link', made.share ? absolute(made.share) : '')}
                className="flex-1 cursor-pointer rounded-control border border-line bg-card px-3 py-2.5 text-[13px] font-bold hover:bg-ground"
              >
                {copied === 'link' ? 'คัดลอกแล้ว' : 'คัดลอกลิงก์'}
              </button>
              <button
                type="button"
                onClick={() => void copy('msg', finalText)}
                className="flex-1 cursor-pointer rounded-control border border-line bg-card px-3 py-2.5 text-[13px] font-bold hover:bg-ground"
              >
                {copied === 'msg' ? 'คัดลอกแล้ว' : 'คัดลอกข้อความ'}
              </button>
            </div>

            <a
              href={appLink(channel, finalText, phone)}
              target="_blank"
              rel="noopener noreferrer"
              className="mt-2 flex w-full items-center justify-center gap-2 rounded-control border-none py-3 text-[15px] font-bold text-white hover:no-underline"
              style={{ backgroundColor: CHANNELS.find((c) => c.key === channel)?.accent }}
            >
              เปิด {channel === 'line' ? 'LINE' : channel === 'sms' ? 'แอปข้อความ' : 'Telegram'} เพื่อส่ง
            </a>

            {channel === 'line' && (
              <p className="mb-0 mt-3 text-center text-[12px] text-ink-2">
                LINE เปิดให้เลือกผู้รับเองทุกครั้ง · ภาพจะถูกส่งเป็นลิงก์ที่แตะแล้วแสดงภาพพร้อม pixel
              </p>
            )}

            <button
              type="button"
              onClick={() => {
                setMade(null);
                setCopied(null);
              }}
              className="mt-4 w-full cursor-pointer rounded-control border border-line bg-card px-3 py-2.5 text-[13px] font-bold text-ink hover:bg-ground"
            >
              สร้างรายการใหม่
            </button>
          </Panel>
        </div>
      )}
    </AdminPage>
  );
}

/** Turns a stored share path into an absolute URL for copying and previewing. */
function absolute(path: string): string {
  if (!path) return '';
  if (/^https?:\/\//i.test(path)) return path;
  return window.location.origin + (path.startsWith('/') ? path : '/' + path);
}
