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
      setError(e instanceof Error ? e.message : "Failed to retrieve data");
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
      setError(e instanceof Error ? e.message : "Failed to save");
    } finally {
      setBusy(false);
    }
  };

  return (
    <AdminPage
      title="Import Template from Link"
      subtitle="Retrieve information that a web page announces for sharing. Then create our own sharing card."
    >
      <div className="grid grid-cols-1 gap-5 lg:grid-cols-[1fr_1fr]">
        <div className="space-y-5">
          <Panel title="Source link" subtitle="It supports https only and does not retrieve addresses within the network.">
            <Field label="URL" hint="Such as links to posts, pages, clips, or promotional pages." htmlFor="impUrl">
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
              {busy ? "Fetching data..." : "Retrieve information"}
            </button>
            {error && <p className="mb-0 mt-3 text-[13px] text-red">{error}</p>}
          </Panel>

          {result && (
            <Panel title="Set up template" subtitle="You can edit before saving.">
              <Field label="Template name" htmlFor="impName">
                <TextInput id="impName" value={name} onChange={(e) => setName(e.target.value)} />
              </Field>
              <Field label="Slug" hint="Used in template URLs. Must be unique." htmlFor="impSlug">
                <TextInput id="impSlug" value={slug} onChange={(e) => setSlug(e.target.value)} />
              </Field>
              <Field label="Destination when pressed to open" hint="The default is the source link." htmlFor="impRedir">
                <TextInput id="impRedir" value={redirectTo} onChange={(e) => setRedirectTo(e.target.value)} />
              </Field>
              <button
                type="button"
                onClick={() => void runSave()}
                disabled={busy || !slug.trim()}
                className="w-full cursor-pointer rounded-control border-none bg-action py-3 text-[15px] font-bold text-white disabled:cursor-not-allowed disabled:opacity-50"
              >
                {busy ? "Recording..." : "Save as template"}
              </button>
              {saved && (
                <p className="mb-0 mt-3 text-[13px] text-green">
                  Saved: <b>{saved}</b> — Go to the Templates menu to create a campaign.
                </p>
              )}
            </Panel>
          )}
        </div>

        <Panel title="sample card" subtitle="What recipients see when the link is sent in chat">
          {!result && (
            <p className="mb-0 text-[13px] text-ink-2">
              Paste the link and press extract — a preview will be shown here before saving.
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
                      There is no preview image.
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
              <Row k="Domain" v={result.preview.domain} />
              <Row k="actual destination" v={result.preview.final_url} />
              <Row k="OG title" v={result.preview.title} />
              <Row k="OG image" v={result.preview.image || '—'} />
              <Row k="HTML size" v={`${result.html.length} characters`} />
            </div>
          )}

          <p className="mb-0 mt-4 text-[11.5px] leading-relaxed text-ink-3">
            This card is generated from metadata published by the originating website for sharing. Web page not copied
            And there is no form or permission request.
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
