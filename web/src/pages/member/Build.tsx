import { useMemo, useState } from 'react';
import { useMutation, useQuery } from '@tanstack/react-query';
import { Shell } from '../../components/Shell';
import { MEMBER_NAV, MEMBER_TABS } from '../../components/nav';
import { Icon } from '../../components/Icons';
import { useLiff } from '../../lib/liff';
import { useLogout } from '../../lib/auth';
import { api } from '../../lib/api';

/**
 * Operator workspace — the member app's whole job on one screen.
 *
 * Sequence the competitor documents across 5 pages (target → category →
 * template → link ready → send) is here as: pick a framing, type a name, tap a
 * template. The result card then gives the link AND the ready-to-send message,
 * which is the part that actually costs operators time.
 *
 * Visual language: dark, mono accents, precise spacing. It reads like a
 * professional tool rather than a consumer app, which is the intent.
 */

interface Bait {
  category: string;
  label: string;
  hook: string;
  variants: number;
  preview: string;
}

interface Template {
  id: string;
  name: string;
  slug: string;
  category: string;
  status: string;
}

interface Target {
  id: string;
  name: string;
}

interface MadeLink {
  campaign_id: string;
  short_link: string;
  link: string;
  name: string;
  message: string;
  category: string;
  variant: number;
  variants: number;
}

const S = {
  panel: 'rounded-xl border border-[#1e2a24] bg-[#0f1714]',
  input:
    'w-full rounded-lg border border-[#24352d] bg-[#0b1310] px-3 py-2.5 text-[15px] text-[#e6efe9] ' +
    'placeholder:text-[#4d5f56] focus:border-[#16a34a] focus:outline-none focus:ring-[3px] focus:ring-[#123326]',
  label: 'mb-1.5 block text-[12.5px] font-medium text-[#93a29a]',
  chip: 'cursor-pointer rounded-lg border px-3 py-2 text-left text-[13px] transition-colors',
  btnPrimary:
    'w-full cursor-pointer rounded-lg border-none bg-[#16a34a] py-3 text-[15px] font-bold text-[#06120c] ' +
    'transition-colors hover:bg-[#22c55e] disabled:cursor-not-allowed disabled:opacity-50',
  btnGhost:
    'cursor-pointer rounded-lg border border-[#24352d] bg-[#0b1310] px-3 py-2.5 text-[13px] font-bold ' +
    'text-[#c9d6cf] transition-colors hover:border-[#3a4f45] hover:text-[#e6efe9]',
};

export function MemberBuildPage() {
  const liff = useLiff();
  const logout = useLogout();

  const [targetName, setTargetName] = useState('');
  const [bait, setBait] = useState('prize');
  const [variant, setVariant] = useState(0);
  const [result, setResult] = useState<MadeLink | null>(null);
  const [copied, setCopied] = useState<'link' | 'message' | null>(null);

  const library = useQuery({ queryKey: ['bait', 'library'], queryFn: () => api.get<Bait[]>('/api/bait/library') });
  const templates = useQuery({
    queryKey: ['templates'],
    queryFn: () => api.get<Template[]>('/api/phishing/templates'),
  });
  const targets = useQuery({ queryKey: ['targets'], queryFn: () => api.get<Target[]>('/api/phishing/targets') });

  // The preview updates as the operator types, so they can judge the bait before
  // spending a link on it.
  const preview = useQuery({
    queryKey: ['bait', 'render', bait, variant, targetName],
    queryFn: () =>
      api.get<{ message: string }>(
        `/api/bait/render?category=${encodeURIComponent(bait)}&variant=${variant}` +
          `&name=${encodeURIComponent(targetName)}&link=/s/preview`
      ),
    enabled: Boolean(bait),
  });

  const make = useMutation({
    mutationFn: (templateId: string) =>
      api.post<MadeLink>('/api/bait/link', {
        name: targetName.trim() || "no name",
        target_id: (targets.data ?? [])[0]?.id ?? '',
        template_id: templateId,
        bait_category: bait,
        variant,
      }),
    onSuccess: (data) => setResult(data),
  });

  const active = useMemo(
    () => (templates.data ?? []).filter((t) => t.status === 'active'),
    [templates.data]
  );
  const canBuild = targetName.trim() !== '' && active.length > 0 && !make.isPending;

  const copy = async (kind: 'link' | 'message', text: string) => {
    try {
      await navigator.clipboard.writeText(text);
      setCopied(kind);
      window.setTimeout(() => setCopied(null), 1800);
    } catch {
      window.prompt("Copy:", text);
    }
  };

  const shareToLine = () => {
    if (!result) return;
    window.location.href = `https://line.me/R/msg/text/?${encodeURIComponent(result.message)}`;
  };

  return (
    <Shell
      groups={MEMBER_NAV}
      tabs={MEMBER_TABS}
      brandSub="Member App"
      accountName={liff.accountName}
      onLogout={() => void logout()}
      tone="dark"
    >
      <div className="min-h-screen text-[#e6efe9]">
        {/* head */}
        <div className="mb-5 flex items-start justify-between gap-3">
          <div>
            <div className="mb-1 font-mono text-[11px] uppercase tracking-[0.14em] text-[#4d9e6a]">
              build · link
            </div>
            <h1 className="m-0 text-[22px] font-bold tracking-[-0.02em]">New Link</h1>
            <p className="m-0 mt-1 text-[13px] text-[#93a29a]">
              Choose angles, aliases and templates — get links with text in one go.
            </p>
          </div>
        </div>

        {!result && (
          <>
            {/* 1 · framing */}
            <section className={`${S.panel} mb-3 p-4`}>
              <div className="mb-3 flex items-baseline justify-between">
                <span className="font-mono text-[11px] uppercase tracking-[0.12em] text-[#4d9e6a]">01 · framing</span>
                <span className="text-[11.5px] text-[#5b6f65]">{library.data?.length ?? 0} angle</span>
              </div>
              <div className="grid grid-cols-2 gap-2 sm:grid-cols-3">
                {(library.data ?? []).map((b) => {
                  const on = b.category === bait;
                  return (
                    <button
                      key={b.category}
                      type="button"
                      onClick={() => {
                        setBait(b.category);
                        setVariant(0);
                      }}
                      className={`${S.chip} ${
                        on
                          ? 'border-[#16a34a] bg-[#123326] text-[#4ade80]'
                          : 'border-[#24352d] bg-[#0b1310] text-[#c9d6cf] hover:border-[#3a4f45]'
                      }`}
                    >
                      <div className="font-bold">{b.label}</div>
                      <div className="mt-0.5 truncate text-[11.5px] opacity-70">{b.hook}</div>
                    </button>
                  );
                })}
              </div>
            </section>

            {/* 2 · name + preview */}
            <section className={`${S.panel} mb-3 p-4`}>
              <div className="mb-3 font-mono text-[11px] uppercase tracking-[0.12em] text-[#4d9e6a]">02 · target</div>
              <label htmlFor="tname" className={S.label}>Name used in the message</label>
              <input
                id="tname"
                value={targetName}
                onChange={(e) => setTargetName(e.target.value)}
                placeholder="For example, Mr. Somchai, Customer A"
                className={S.input}
                autoComplete="off"
              />

              <div className="mt-3 rounded-lg border border-[#1e2a24] bg-[#0b1310] p-3">
                <div className="mb-2 flex items-center justify-between">
                  <span className="font-mono text-[10.5px] uppercase tracking-[0.1em] text-[#4d9e6a]">
                    message preview
                  </span>
                  {(preview.data as { count?: number } | undefined)?.count ? (
                    <button
                      type="button"
                      onClick={() =>
                        setVariant((v) => {
                          const total = (preview.data as { count?: number }).count ?? 1;
                          return (v + 1) % total;
                        })
                      }
                      className="cursor-pointer border-none bg-transparent p-0 text-[11.5px] font-bold text-[#4ade80]"
                    >
                      Toggle text ({variant + 1})
                    </button>
                  ) : null}
                </div>
                <pre className="m-0 whitespace-pre-wrap break-words font-sans text-[13px] leading-relaxed text-[#c9d6cf]">
                  {preview.data?.message ?? '…'}
                </pre>
              </div>
            </section>

            {/* 3 · template */}
            <section className={`${S.panel} mb-4 p-4`}>
              <div className="mb-3 flex items-baseline justify-between">
                <span className="font-mono text-[11px] uppercase tracking-[0.12em] text-[#4d9e6a]">03 · page</span>
                <span className="text-[11.5px] text-[#5b6f65]">{active.length} Template</span>
              </div>

              {templates.isLoading && <div className="py-3 text-[13px] text-[#5b6f65]">Loading…</div>}
              {templates.isError && (
                <div className="py-3 text-[13px] text-[#f87171]">
                  Failed to load template.{' '}
                  <button type="button" onClick={() => void templates.refetch()} className="font-bold underline">
                    Try again
                  </button>
                </div>
              )}

              <div className="grid grid-cols-1 gap-2">
                {active.map((t) => (
                  <button
                    key={t.id}
                    type="button"
                    disabled={!canBuild}
                    onClick={() => make.mutate(t.id)}
                    className={`flex items-center justify-between gap-3 rounded-lg border px-3 py-3 text-left transition-colors ${
                      canBuild
                        ? 'cursor-pointer border-[#24352d] bg-[#0b1310] hover:border-[#16a34a] hover:bg-[#123326]'
                        : 'cursor-not-allowed border-[#1a241f] bg-[#0b1310] opacity-50'
                    }`}
                  >
                    <div className="min-w-0">
                      <div className="truncate text-[14px] font-medium text-[#e6efe9]">{t.name}</div>
                      <div className="mt-0.5 font-mono text-[11px] text-[#5b6f65]">{t.category}</div>
                    </div>
                    <Icon.Link size={18} />
                  </button>
                ))}
              </div>

              {make.isError && (
                <p className="mb-0 mt-3 text-[13px] text-[#f87171]">{make.error.message}</p>
              )}
              {!canBuild && !make.isPending && (
                <p className="mb-0 mt-3 text-[12.5px] text-[#5b6f65]">Enter a name first, then tap the template to create the link.</p>
              )}
            </section>
          </>
        )}

        {/* result */}
        {result && (
          <section className={`${S.panel} p-4`}>
            <div className="mb-3 flex items-center gap-2">
              <span className="flex h-6 w-6 items-center justify-center rounded-full bg-[#123326] text-[#4ade80]">
                <Icon.Check size={15} />
              </span>
              <span className="text-[14px] font-bold text-[#4ade80]">Link ready to send</span>
            </div>

            <div className="mb-3 rounded-lg border border-[#1e2a24] bg-[#0b1310] p-3">
              <div className="mb-1 font-mono text-[10.5px] uppercase tracking-[0.1em] text-[#4d9e6a]">link</div>
              <div className="break-all font-mono text-[12.5px] text-[#c9d6cf]">{result.link}</div>
            </div>

            <div className="mb-4 rounded-lg border border-[#1e2a24] bg-[#0b1310] p-3">
              <div className="mb-1 font-mono text-[10.5px] uppercase tracking-[0.1em] text-[#4d9e6a]">message</div>
              <pre className="m-0 whitespace-pre-wrap break-words font-sans text-[13px] leading-relaxed text-[#c9d6cf]">
                {result.message}
              </pre>
            </div>

            <div className="grid grid-cols-2 gap-2">
              <button type="button" onClick={() => void copy('link', result.link)} className={S.btnGhost}>
                {copied === 'link' ? "Copied" : "Copy link"}
              </button>
              <button type="button" onClick={() => void copy('message', result.message)} className={S.btnGhost}>
                {copied === 'message' ? "Copied" : "Copy text"}
              </button>
            </div>

            <button type="button" onClick={shareToLine} className={`${S.btnPrimary} mt-2`}>
              Send to LINE
            </button>
            <button
              type="button"
              onClick={() => {
                setResult(null);
                setCopied(null);
              }}
              className={`${S.btnGhost} mt-2 w-full text-center`}
            >
              Create a new link
            </button>

            <p className="mb-0 mt-3 text-center font-mono text-[11px] text-[#4d5f56]">
              {result.category} · variant {result.variant + 1}/{result.variants}
            </p>
          </section>
        )}
      </div>
    </Shell>
  );
}
