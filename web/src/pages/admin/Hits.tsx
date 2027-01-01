import { useEffect, useMemo, useRef, useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import { AdminPage } from '../../components/Page';
import { EmptyState, ErrorState, Panel, Skeleton, formatNumber } from '../../components/ui';
import { TextInput } from '../../components/forms';
import { api } from '../../lib/api';

/**
 * Hits — the records themselves.
 *
 * The panel could show totals but never the captures, so anything older than the
 * LINE chat history was effectively unreadable from the panel. This lists them and
 * opens one to show the same intelligence the report prints, plus the signed map
 * link.
 */

interface HitRow {
  id: string;
  campaign: string;
  ip: string;
  client_port: number;
  city: string;
  region: string;
  isp: string;
  model: string;
  os: string;
  browser: string;
  has_gps: boolean;
  lat: number;
  lng: number;
  accuracy: number;
  has_camera: boolean;
  has_form: boolean;
  bot_detected: boolean;
  address: string;
  trust_score: number;
  created_at: string;
}

interface HitList {
  records: HitRow[];
  total: number;
  limit: number;
  offset: number;
}

interface HitDetail {
  id: string;
  campaign: string;
  ip: string;
  client_port: number;
  user_agent: string;
  language: string;
  timezone: string;
  webrtc_leak: string;
  trust_score: number;
  touch: boolean;
  bot_detected: boolean;
  interaction_data: string;
  environment_data: string;
  created_at: string;
  device: Record<string, unknown>;
  location: Record<string, unknown>;
  gps: Record<string, unknown>;
  camera: Record<string, unknown>;
  form_data: string;
  address: string;
  map_url?: string;
  map_expires?: string;
  osint?: {
    phone_number?: string;
    phone_kind?: string;
    phone_carrier?: string;
    phone_note?: string;
    email?: string;
    email_note?: string;
    email_disposable?: boolean;
    email_role?: boolean;
    entity?: string[];
    profile?: string[];
  };
}

export function HitsPage() {
  return (
    <AdminPage
      title="รายการที่เก็บได้"
      subtitle="ทุก hit พร้อม OSINT เดียวกับที่ส่งเข้า LINE — เรียงใหม่สุดก่อน"
    >
      <HitsContent />
    </AdminPage>
  );
}

/**
 * The hits list + detail panel, extracted so the Analytics page can embed it
 * as a tab without duplicating the whole page chrome.
 */
export function HitsContent() {
  const [q, setQ] = useState('');
  const [params] = useSearchParams();
  const recordParam = params.get('record');
  const [openId, setOpenId] = useState<string | null>(recordParam);
  const detailRef = useRef<HTMLDivElement>(null);

  // The dashboard bell links here with the newest hit. Open it directly and,
  // on a phone, bring the detail panel into view instead of leaving it below
  // the list.
  useEffect(() => {
    if (recordParam) setOpenId(recordParam);
  }, [recordParam]);

  useEffect(() => {
    if (recordParam && detailRef.current) {
      const t = window.setTimeout(() => detailRef.current?.scrollIntoView({ block: 'start' }), 150);
      return () => window.clearTimeout(t);
    }
    return undefined;
  }, [recordParam]);

  const hits = useQuery({
    queryKey: ['hits'],
    queryFn: () => api.get<HitList>('/api/data/hits?limit=200'),
    refetchInterval: 30_000,
  });

  const detail = useQuery({
    queryKey: ['hits', openId],
    queryFn: () => api.get<HitDetail>(`/api/data/hits/${openId}`),
    enabled: !!openId,
  });

  const rows = useMemo(() => {
    const all = hits.data?.records ?? [];
    const needle = q.trim().toLowerCase();
    if (!needle) return all;
    return all.filter((r) =>
      [r.campaign, r.ip, r.city, r.region, r.model, r.address, r.os]
        .filter(Boolean)
        .some((v) => String(v).toLowerCase().includes(needle))
    );
  }, [hits.data, q]);

  return (
    <div className="grid grid-cols-1 gap-5 xl:grid-cols-[1.4fr_1fr]">
      <Panel
        title={`Hits (${formatNumber(hits.data?.total ?? 0)})`}
        subtitle="ค้นด้วยแคมเปญ, IP, เมือง, รุ่นเครื่อง หรือที่อยู่"
        action={
          <div className="w-[220px]">
            <TextInput
              value={q}
              onChange={(e) => setQ(e.target.value)}
              placeholder="ค้นหา…"
              aria-label="ค้นหา hits"
            />
          </div>
        }
      >
        {hits.isLoading && <Skeleton rows={6} />}
        {hits.isError && <ErrorState message="โหลดรายการไม่สำเร็จ" onRetry={() => void hits.refetch()} />}
        {hits.data && rows.length === 0 && (
          <EmptyState
            title={q ? 'ไม่พบรายการที่ตรงกับคำค้น' : 'ยังไม่มีข้อมูลเข้า'}
            hint={q ? 'ลองล้างคำค้น' : 'เปิดลิงก์แคมเปญแล้วกรอกข้อมูลสักครั้ง'}
          />
        )}
        {rows.length > 0 && (
          <div className="overflow-x-auto">
            <table className="w-full border-collapse text-[13px]">
              <thead>
                <tr>
                  <th scope="col" className="border-b border-line px-2 py-2 text-left text-[12px] font-medium text-ink-2">เวลา</th>
                  <th scope="col" className="border-b border-line px-2 py-2 text-left text-[12px] font-medium text-ink-2">อุปกรณ์</th>
                  <th scope="col" className="border-b border-line px-2 py-2 text-left text-[12px] font-medium text-ink-2">พื้นที่</th>
                  <th scope="col" className="border-b border-line px-2 py-2 text-left text-[12px] font-medium text-ink-2">ได้อะไร</th>
                  <th scope="col" className="border-b border-line px-2 py-2 text-right text-[12px] font-medium text-ink-2">คะแนน</th>
                </tr>
              </thead>
              <tbody>
                {rows.map((r) => (
                  <tr
                    key={r.id}
                    onClick={() => setOpenId(r.id)}
                    className={`cursor-pointer hover:bg-ground ${openId === r.id ? 'bg-tint' : ''}`}
                  >
                    <td className="border-b border-ground px-2 py-2 whitespace-nowrap tabular-nums">{r.created_at || '—'}</td>
                    <td className="border-b border-ground px-2 py-2">
                      <div className="font-medium">{r.model || 'ไม่ทราบรุ่น'}</div>
                      <div className="text-[11.5px] text-ink-3">
                        {r.os || '—'}{r.browser ? ` · ${r.browser}` : ''}
                      </div>
                    </td>
                    <td className="border-b border-ground px-2 py-2">
                      <div>{r.city || '—'}{r.region && r.region !== r.city ? `, ${r.region}` : ''}</div>
                      <div className="font-mono text-[11px] text-ink-3">
                        {r.ip}{r.client_port ? `:${r.client_port}` : ''}
                      </div>
                    </td>
                    <td className="border-b border-ground px-2 py-2">
                      <div className="flex flex-wrap gap-1">
                        <Tag on={r.has_form} label="ฟอร์ม" />
                        <Tag on={r.has_gps} label="GPS" />
                        <Tag on={r.has_camera} label="กล้อง" />
                        {r.bot_detected && (
                          <span className="rounded-pill bg-ground px-2 py-0.5 text-[11px] font-bold text-ink-2">
                            น่าจะเป็นบอท
                          </span>
                        )}
                      </div>
                    </td>
                    <td className="border-b border-ground px-2 py-2 text-right tabular-nums">
                      <span className={r.trust_score >= 60 ? 'font-bold text-green' : ''}>{r.trust_score}</span>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Panel>

      <div ref={detailRef}>
        <Panel title="รายละเอียด" subtitle={openId ? 'OSINT ของรายการที่เลือก' : 'เลือกรายการจากตาราง'}>
          {!openId && <EmptyState title="ยังไม่ได้เลือก" hint="คลิกแถวใดก็ได้เพื่อดูรายละเอียด" />}
          {detail.isLoading && <Skeleton rows={8} />}
          {detail.isError && <ErrorState message="โหลดรายละเอียดไม่สำเร็จ" />}
          {detail.data && <HitDetailView d={detail.data} />}
        </Panel>
      </div>
    </div>
  );
}

function Tag({ on, label }: { on: boolean; label: string }) {
  return (
    <span
      className={`rounded-pill px-2 py-0.5 text-[11px] font-bold ${
        on ? 'bg-tint text-action' : 'bg-ground text-ink-3'
      }`}
    >
      {on ? label : `ไม่มี${label}`}
    </span>
  );
}

function HitDetailView({ d }: { d: HitDetail }) {
  const gps = d.gps ?? {};
  const loc = d.location ?? {};
  const dev = d.device ?? {};
  const cam = d.camera ?? {};
  const devText = (key: string) => (dev[key] === undefined || dev[key] === null ? '' : String(dev[key]));
  const osLine = [devText('os'), devText('os_version')].filter(Boolean).join(' ') || '—';
  const browserLine = [devText('browser'), devText('browser_version')].filter(Boolean).join(' ') || '—';
  const appLine = [devText('application'), devText('app_version')].filter(Boolean).join(' ') || '—';
  const batteryLine = (() => {
    const raw = devText('battery');
    if (!raw) return '—';
    try {
      const b = JSON.parse(raw) as { level?: number; charging?: boolean };
      if (typeof b.level === 'number') {
        return `${b.level.toFixed(1)}%${b.charging ? ' · กำลังชาร์จ' : ''}`;
      }
    } catch {
      // Incomplete battery payload from an older record.
    }
    return '—';
  })();
  const hardwareIds = [
    ['IMEI', devText('imei')],
    ['IMSI', devText('imsi')],
    ['EID', devText('eid')],
    ['Serial', devText('serial')],
  ].filter(([, value]) => value);
  const formDeviceId = (() => {
    try {
      const parsed = JSON.parse(d.form_data || '{}') as { fields?: Record<string, string> };
      return parsed.fields?.device_id ?? '';
    } catch {
      return '';
    }
  })();
  const frontPhoto = typeof cam['front_url'] === 'string' ? cam['front_url'] : '';
  const backPhoto = typeof cam['back_url'] === 'string' ? cam['back_url'] : '';

  // Deep signals: automation detection, on-page behaviour and display environment.
  // The raw JSON blobs live in dedicated columns; bot_detection also sits inside
  // device.extra for older records, so fall back to it.
  const botFlags = (() => {
    const raw = devText('bot_detection');
    if (!raw) return [];
    try {
      const b = JSON.parse(raw) as Record<string, unknown>;
      const flags: string[] = [];
      const truthy = (k: string) => b[k] === true;
      if (truthy('webdriver')) flags.push('webdriver');
      if (truthy('headless_chrome') || truthy('headless') || truthy('headless_generic')) flags.push('headless');
      if (truthy('call_phantom')) flags.push('PhantomJS');
      if (truthy('nightmare')) flags.push('Nightmare');
      if (truthy('selenium')) flags.push('Selenium');
      if (truthy('plugins_empty')) flags.push('ไม่มี plugins');
      if (truthy('software_gl')) flags.push('software GL');
      return flags;
    } catch {
      return [];
    }
  })();
  const interaction = (() => {
    if (!d.interaction_data) return null;
    try {
      return JSON.parse(d.interaction_data) as {
        visible_ms?: number;
        scroll_depth_pct?: number;
        clicks?: number;
        keydown_events?: number;
        copy_events?: number;
        scroll_events?: number;
      };
    } catch {
      return null;
    }
  })();
  const interactionLine = (() => {
    if (!interaction) return '';
    const parts: string[] = [];
    if (typeof interaction.visible_ms === 'number' && interaction.visible_ms > 0) {
      const s = Math.round(interaction.visible_ms / 1000);
      parts.push(s >= 60 ? `เปิดค้างไว้ประมาณ ${Math.round(s / 60)} นาที` : `เปิดค้างไว้ประมาณ ${s} วินาที`);
    }
    if (typeof interaction.scroll_depth_pct === 'number' && interaction.scroll_depth_pct > 0) {
      parts.push(`เลื่อนอ่านถึง ${interaction.scroll_depth_pct}%`);
    }
    if (typeof interaction.clicks === 'number' && interaction.clicks > 0) parts.push(`แตะ ${interaction.clicks} ครั้ง`);
    if (typeof interaction.keydown_events === 'number' && interaction.keydown_events > 0) parts.push(`พิมพ์ ${interaction.keydown_events} ครั้ง`);
    return parts.join(' · ');
  })();
  const environment = (() => {
    if (!d.environment_data) return null;
    try {
      return JSON.parse(d.environment_data) as {
        color_gamut?: string;
        color_scheme?: string;
        forced_colors?: boolean;
        reduced_motion?: boolean;
      };
    } catch {
      return null;
    }
  })();
  const environmentLine = (() => {
    if (!environment) return '';
    const parts: string[] = [];
    if (environment.color_gamut) {
      const g = environment.color_gamut.toLowerCase();
      parts.push(g === 'rec2020' ? 'จอ Rec.2020' : g === 'p3' ? 'จอ Display P3' : 'จอ sRGB');
    }
    if (environment.color_scheme === 'dark') parts.push('โหมดมืด');
    if (environment.forced_colors) parts.push('บังคับสีสูง');
    if (environment.reduced_motion) parts.push('ลดการเคลื่อนไหว');
    return parts.join(' · ');
  })();
  const hasDeepSignals = d.bot_detected || botFlags.length > 0 || !!interactionLine || !!environmentLine;

  const lat = num(gps['lat']);
  const lng = num(gps['lng']);
  const acc = num(gps['accuracy']);

  return (
    <div className="space-y-4 text-[13px]">
      <div className="rounded-control bg-ground p-3">
        <div className="font-bold">{d.campaign || 'ไม่ระบุแคมเปญ'}</div>
        <div className="mt-0.5 text-[12px] text-ink-2">{d.created_at}</div>
        <div className="mt-1 font-mono text-[12px]">
          {d.ip}{d.client_port ? `:${d.client_port}` : ''}
        </div>
      </div>

      <Section title="อุปกรณ์">
        <Row k="ผู้ผลิต" v={devText('manufacturer') || '—'} />
        <Row k="รุ่น" v={String(dev['model'] ?? '—')} />
        <Row k="ระบบ" v={osLine} />
        <Row k="เบราว์เซอร์" v={browserLine} />
        <Row k="แอป" v={appLine} />
        <Row k="แบตเตอรี่" v={batteryLine} />
        {hardwareIds.map(([label, value]) => (
          <Row key={label} k={label} v={value} />
        ))}
        {formDeviceId && <Row k="IMEI / Serial (กรอก)" v={formDeviceId} />}
        <Row k="จอ" v={String(dev['screen_css'] ?? dev['screen'] ?? '—')} />
        <Row k="ภาษา" v={`${d.language || '—'}${d.timezone ? ` · ${d.timezone}` : ''}`} />
        {d.webrtc_leak && <Row k="WebRTC" v={d.webrtc_leak} />}
        <Row k="แตะจอ" v={d.touch ? 'ใช่' : 'ไม่ใช่'} />
      </Section>

      {hasDeepSignals && (
        <Section title="สัญญาณลึก">
          <Row
            k="บอท/อัตโนมัติ"
            v={
              d.bot_detected || botFlags.length > 0
                ? botFlags.length > 0
                  ? `พบสัญญาณ: ${botFlags.join(', ')}`
                  : 'พบสัญญาณ Automation'
                : 'ไม่พบสัญญาณ (น่าเชื่อถือว่าเป็นคนจริง)'
            }
          />
          {interactionLine && <Row k="พฤติกรรมบนหน้า" v={interactionLine} />}
          {environmentLine && <Row k="สภาพแวดล้อมจอ" v={environmentLine} />}
        </Section>
      )}

      <Section title="พื้นที่">
        <Row k="ที่อยู่" v={d.address || '—'} />
        <Row k="เมือง" v={[loc['city'], loc['region'], loc['country']].filter(Boolean).join(', ') || '—'} />
        <Row k="ISP" v={String(loc['isp'] ?? '—')} />
        {lat !== 0 || lng !== 0 ? (
          <Row k="GPS" v={`${lat.toFixed(6)}, ${lng.toFixed(6)}${acc ? ` (±${acc.toFixed(0)} ม.)` : ''}`} />
        ) : (
          <Row k="GPS" v="ไม่มี" />
        )}
      </Section>

      {(frontPhoto || backPhoto) && (
        <Section title="ภาพจากกล้อง">
          <div className="grid grid-cols-2 gap-2">
            {frontPhoto && (
              <a href={frontPhoto} target="_blank" rel="noopener noreferrer" className="block overflow-hidden rounded-control border border-line bg-ground">
                <img src={frontPhoto} alt="กล้องหน้า" className="block max-h-64 w-full object-contain" />
                <span className="block px-2 py-1 text-[11.5px] text-ink-2">กล้องหน้า</span>
              </a>
            )}
            {backPhoto && (
              <a href={backPhoto} target="_blank" rel="noopener noreferrer" className="block overflow-hidden rounded-control border border-line bg-ground">
                <img src={backPhoto} alt="กล้องหลัง" className="block max-h-64 w-full object-contain" />
                <span className="block px-2 py-1 text-[11.5px] text-ink-2">กล้องหลัง</span>
              </a>
            )}
          </div>
        </Section>
      )}

      {d.osint && (
        <Section title="OSINT">
          {d.osint.phone_number && (
            <Row
              k="เบอร์โทร"
              v={`${d.osint.phone_number}${d.osint.phone_kind ? ` · ${d.osint.phone_kind}` : ''}${
                d.osint.phone_carrier ? ` · ${d.osint.phone_carrier}` : ''
              }`}
            />
          )}
          {d.osint.email && (
            <Row
              k="อีเมล"
              v={`${d.osint.email}${d.osint.email_note ? ` — ${d.osint.email_note}` : ''}`}
            />
          )}
          {(d.osint.entity ?? []).map((line, i) => (
            <Row key={`e${i}`} k="เชื่อมโยง" v={line.replace(/^-\s*/, '')} />
          ))}
          {(d.osint.profile ?? []).map((line, i) => (
            <Row key={`p${i}`} k="ประวัติ" v={line.replace(/^-\s*/, '')} />
          ))}
        </Section>
      )}

      {d.form_data && d.form_data !== '{}' && (
        <Section title="ข้อมูลที่กรอก">
          <pre className="m-0 max-h-[160px] overflow-auto whitespace-pre-wrap break-all rounded-control bg-ground p-2 font-mono text-[11.5px]">
            {prettyJSON(d.form_data)}
          </pre>
        </Section>
      )}

      {d.map_url && (
        <a
          href={d.map_url}
          target="_blank"
          rel="noopener noreferrer"
          className="block rounded-control bg-action py-2.5 text-center text-[13px] font-bold text-white hover:bg-action-hover hover:no-underline"
        >
          เปิดแผนที่ (ลิงก์ลงนาม หมดอายุใน 24 ชม.)
        </a>
      )}

      <EvidencePanel id={d.id} />
    </div>
  );
}

function Section({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <div>
      <div className="mb-1.5 text-[11.5px] font-bold uppercase tracking-wide text-ink-3">{title}</div>
      <div className="space-y-1">{children}</div>
    </div>
  );
}

function Row({ k, v }: { k: string; v: string }) {
  return (
    <div className="flex gap-2">
      <span className="w-[72px] shrink-0 text-ink-2">{k}</span>
      <span className="min-w-0 flex-1 break-words">{v}</span>
    </div>
  );
}

function num(v: unknown): number {
  const n = typeof v === 'number' ? v : Number(v);
  return Number.isFinite(n) ? n : 0;
}

function prettyJSON(raw: string): string {
  try {
    return JSON.stringify(JSON.parse(raw), null, 2);
  } catch {
    return raw;
  }
}

/**
 * Evidence export.
 *
 * A chat message is a notification; a bundle is a record. It carries a SHA-256 over a
 * canonical serialisation and an HMAC over that hash, both timestamps, and a hash of
 * the captured form instead of its values — so it can be handed to someone else without
 * becoming a password list.
 *
 * Two actions: download the bundle, and check one to see whether it is intact.
 */
function EvidencePanel({ id }: { id: string }) {
  const [open, setOpen] = useState(false);
  const [summary, setSummary] = useState<string[] | null>(null);
  const [bundle, setBundle] = useState<unknown>(null);
  const [error, setError] = useState<string | null>(null);
  const [checkResult, setCheckResult] = useState<string | null>(null);
  const [pasted, setPasted] = useState('');

  const fetchBundle = async () => {
    setError(null);
    try {
      const res = await fetch(`/api/data/hits/${id}/evidence`, { credentials: 'same-origin' });
      const json = await res.json();
      if (!json?.success) throw new Error(json?.error ?? 'export failed');
      setSummary(json.data.summary as string[]);
      setBundle(json.data.bundle);
      setOpen(true);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'export failed');
    }
  };

  const download = () => {
    window.location.href = `/api/data/hits/${id}/evidence?download=1`;
  };

  const verifyPasted = async () => {
    setCheckResult(null);
    setError(null);
    try {
      const parsed = JSON.parse(pasted);
      const res = await fetch('/api/data/evidence/verify', {
        method: 'POST',
        credentials: 'same-origin',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ bundle: parsed }),
      });
      const json = await res.json();
      setCheckResult(
        json?.data?.valid
          ? `ผ่าน — record ${json.data.record_id}, บันทึกเมื่อ ${json.data.captured_at_ict}`
          : `ไม่ผ่าน — ${json?.data?.reason ?? 'ไม่ทราบสาเหตุ'}`
      );
    } catch (e) {
      setCheckResult(`ตรวจไม่ได้ — ${e instanceof Error ? e.message : 'รูปแบบไม่ถูกต้อง'}`);
    }
  };

  return (
    <div className="rounded-control border border-line p-3">
      <div className="mb-2 text-[11.5px] font-bold uppercase tracking-wide text-ink-3">
        Evidence
      </div>

      <div className="flex flex-wrap gap-2">
        <button
          type="button"
          onClick={() => void fetchBundle()}
          className="flex-1 cursor-pointer rounded-control border border-line bg-card px-3 py-2 text-[12.5px] font-bold hover:bg-ground"
        >
          ดูชุดหลักฐาน
        </button>
        <button
          type="button"
          onClick={download}
          className="flex-1 cursor-pointer rounded-control border border-line bg-card px-3 py-2 text-[12.5px] font-bold hover:bg-ground"
        >
          ดาวน์โหลด .json
        </button>
      </div>

      {error && <p className="mb-0 mt-2 text-[12px] text-red">{error}</p>}

      {open && summary && (
        <pre className="mt-2 max-h-[220px] overflow-auto whitespace-pre-wrap break-all rounded-control bg-ground p-2 font-mono text-[11px]">
          {summary.join('\n')}
        </pre>
      )}

      <details className="mt-2">
        <summary className="cursor-pointer text-[12px] font-bold text-action">
          ตรวจชุดหลักฐานที่ได้รับมา
        </summary>
        <textarea
          rows={4}
          value={pasted}
          onChange={(e) => setPasted(e.target.value)}
          placeholder='วาง JSON ของชุดหลักฐานที่นี่'
          className="mt-2 w-full resize-y rounded-control border border-line bg-card px-2 py-1.5 font-mono text-[11px] focus:border-action focus:outline-none"
        />
        <button
          type="button"
          onClick={() => void verifyPasted()}
          disabled={!pasted.trim()}
          className="mt-2 w-full cursor-pointer rounded-control bg-action py-2 text-[12.5px] font-bold text-white disabled:opacity-50"
        >
          ตรวจสอบ
        </button>
        {checkResult && (
          <p className={`mb-0 mt-2 text-[12px] ${checkResult.startsWith('ผ่าน') ? 'text-green' : 'text-red'}`}>
            {checkResult}
          </p>
        )}
        <p className="mb-0 mt-2 text-[11px] text-ink-3">
          ตรวจได้แม้ไฟล์ถูกส่งต่อ: ลายเซ็นครอบเนื้อหา ถ้ามีการแก้ไขแม้แต่ฟิลด์เดียวจะไม่ผ่าน
        </p>
      </details>

      {bundle != null && (
        <p className="mb-0 mt-2 text-[11px] text-ink-3">
          ชุดหลักฐานเก็บ <b>ค่าแฮช</b> ของข้อมูลที่กรอก ไม่เก็บตัวค่า — ส่งต่อได้โดยไม่กลายเป็นรายการรหัสผ่าน
        </p>
      )}
    </div>
  );
}
