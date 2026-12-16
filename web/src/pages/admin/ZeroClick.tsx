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
  name_en?: string;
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
    hint: "Select Chat",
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
      window.prompt("Copy:", text);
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
  const body = message.trim() || 'Check out this image';
    return link ? `${body}\n${link}` : body;
  }, [made, message]);

  const canCreate = name.trim() !== '' || message.trim() !== '';

  return (
    <AdminPage
      title="Zero-Click"
      subtitle="Send images or links via LINE, SMS, Telegram and measure results with pixels and clicks."
    >
      {!made && (
        <div className="grid grid-cols-1 gap-5 lg:grid-cols-[1.1fr_1fr]">
          {/* left: compose */}
          <div className="space-y-5">
            <Panel title="1 · Channel" subtitle="Choose the sending app. The buttons and fields adapt to the channel.">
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
              <Field label="Recipient number" hint="At least 9 digits; the Messages app will be pre-filled." htmlFor="zcPhone">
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

            <Panel title="2 · Target and message" subtitle="A name for later search and the message shown in the chat.">
              <Field label="Campaign name" hint="Used to organise work and find past results." htmlFor="zcName">
                <TextInput
                  id="zcName"
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  placeholder="For example, Customer A 12 Dec."
                />
              </Field>
              <Field label="Target" htmlFor="zcTarget">
                {targets.isLoading ? (
                  <Skeleton rows={1} />
                ) : (
                  <Select id="zcTarget" value={targetId} onChange={(e) => setTargetId(e.target.value)}>
                    <option value="">Choose a goal</option>
                    {(targets.data ?? []).map((t) => (
                      <option key={t.id} value={t.id}>{t.name}</option>
                    ))}
                  </Select>
                )}
              </Field>
              <Field label="Message" hint="Optional — some channels cannot include an image with text." htmlFor="zcMessage">
                <textarea
                  id="zcMessage"
                  rows={3}
                  value={message}
                  onChange={(e) => setMessage(e.target.value)}
                  placeholder="For example, look at this picture, it's so cute."
                  className="min-h-[76px] w-full resize-y rounded-control border border-line bg-card px-3 py-2.5 text-[15px] placeholder:text-[#6b7280] focus:border-action focus:outline-none focus:ring-[3px] focus:ring-tint"
                />
              </Field>
            </Panel>

            <Panel title="3 · Image" subtitle="The image the recipient sees before deciding to open.">
              {photos.isLoading && <Skeleton rows={3} />}
              {photos.isError && <ErrorState message="Failed to load photo gallery." onRetry={() => void photos.refetch()} />}
              {photos.data && photos.data.length === 0 && (
                <EmptyState
                  title="Photo library is empty"
                  hint="Upload images to the Gallery menu before sending."
                  action={<a href="/app/admin/media" className="font-bold text-action">Go to gallery</a>}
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
                        title={p.name_en ?? p.name_th ?? ''}
                        className={`relative aspect-square cursor-pointer overflow-hidden rounded-control border-2 transition-colors ${on ? 'border-action' : 'border-line hover:border-line-strong'}`}
                      >
                        {src ? (
                          <img src={src} alt={p.name_en ?? p.name_th ?? ''} loading="lazy" className="h-full w-full object-cover" />
                        ) : (
                          <span className="flex h-full items-center justify-center bg-ground text-[11px] text-ink-2">
                            {(p.primary_category ?? "picture").slice(0, 8)}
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
            <Panel title="Example in chat" subtitle="What the recipient will see">
              <div className="rounded-card border border-line bg-ground p-3">
                <div className="flex gap-2.5">
                  <div className="h-[92px] w-[92px] shrink-0 overflow-hidden rounded-lg bg-card">
                    {activePhoto ? (
                      <img src={activePhoto} alt="" className="h-full w-full object-cover" />
                    ) : (
                      <div className="flex h-full items-center justify-center text-[11px] text-ink-3">No picture</div>
                    )}
                  </div>
                  <div className="min-w-0 flex-1">
                    <div className="truncate text-[13px] font-medium text-ink">
                      {message.trim() || "Directed message"}
                    </div>
                    <div className="mt-1.5 truncate font-mono text-[11px] text-ink-2">
                      {"The link will be displayed after creation."}
                    </div>
                  </div>
                </div>
              </div>

              {trackedImage && (
                <div className="mt-3 rounded-control bg-card p-2.5 text-[12px] text-ink-2">
                  <span className="font-bold text-action">pixel:</span>{' '}
                  <span className="font-mono break-all">{trackedImage}</span>
                  <div className="mt-1">Every time an image is loaded, the system records the IP, device, and time.</div>
                </div>
              )}

              <button
                type="button"
                disabled={!canCreate || create.isPending}
                onClick={() => create.mutate()}
                className="mt-4 w-full cursor-pointer rounded-control border-none bg-action py-3 text-[15px] font-bold text-white hover:bg-action-hover disabled:cursor-not-allowed disabled:opacity-60"
              >
                {create.isPending ? "Creating..." : "Create and prepare to send"}
              </button>
              {create.error && <p className="mb-0 mt-2 text-[13px] text-red">{create.error.message}</p>}
              {!canCreate && (
                <p className="mb-0 mt-2 text-[12.5px] text-ink-2">Enter the name of the item or message first.</p>
              )}
            </Panel>

            <Panel title="Recent results" subtitle={`${(campaigns.data ?? []).length} items`}>
              {campaigns.isLoading && <Skeleton rows={3} />}
              {campaigns.data && campaigns.data.length === 0 && <EmptyState title="No campaigns yet." />}
              {campaigns.data && campaigns.data.length > 0 && (
                <div className="max-h-[240px] overflow-y-auto">
                  <table className="w-full border-collapse text-[13px]">
                    <thead>
                      <tr>
                        <th scope="col" className="border-b border-line px-2 py-1.5 text-left text-[12px] font-medium text-ink-2">Name</th>
                        <th scope="col" className="border-b border-line px-2 py-1.5 text-right text-[12px] font-medium text-ink-2">Pixel</th>
                        <th scope="col" className="border-b border-line px-2 py-1.5 text-right text-[12px] font-medium text-ink-2">Click</th>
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
          <Panel title="Ready to send" subtitle={`${channel.toUpperCase()} · ${made.campaign.name}`}>
            <div className="mb-3 rounded-control bg-ground p-3">
              <div className="mb-1 text-[12px] text-ink-2">Tracking link</div>
              <div className="break-all font-mono text-[13px]">{made.share ? absolute(made.share) : '—'}</div>
            </div>

            <div className="mb-4 rounded-control bg-ground p-3">
              <div className="mb-1 text-[12px] text-ink-2">Message to send</div>
              <pre className="m-0 whitespace-pre-wrap break-words font-sans text-[13.5px] leading-relaxed">{finalText}</pre>
            </div>

            <div className="flex flex-wrap gap-2">
              <button
                type="button"
                onClick={() => void copy('link', made.share ? absolute(made.share) : '')}
                className="flex-1 cursor-pointer rounded-control border border-line bg-card px-3 py-2.5 text-[13px] font-bold hover:bg-ground"
              >
                {copied === 'link' ? "Copied" : "Copy link"}
              </button>
              <button
                type="button"
                onClick={() => void copy('msg', finalText)}
                className="flex-1 cursor-pointer rounded-control border border-line bg-card px-3 py-2.5 text-[13px] font-bold hover:bg-ground"
              >
                {copied === 'msg' ? "Copied" : "Copy text"}
              </button>
            </div>

            <a
              href={appLink(channel, finalText, phone)}
              target="_blank"
              rel="noopener noreferrer"
              className="mt-2 flex w-full items-center justify-center gap-2 rounded-control border-none py-3 text-[15px] font-bold text-white hover:no-underline"
              style={{ backgroundColor: CHANNELS.find((c) => c.key === channel)?.accent }}
            >
              open {channel === 'line' ? 'LINE' : channel === 'sms' ? "Message app" : 'Telegram'} to send
            </a>

            {channel === 'line' && (
              <p className="mb-0 mt-3 text-center text-[12px] text-ink-2">
                LINE allows you to choose the recipient yourself every time. · Images are sent as a link that, if tapped, will display the image along with the pixels.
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
              Create a new item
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
