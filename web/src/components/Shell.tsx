/**
 * App shell: sidebar on desktop, bottom tab bar + sheet on mobile.
 * Also renders the LIFF state banner so every page shows the same truth about
 * whether the session came from LINE or from the password login.
 */
import { useEffect, useState } from 'react';
import type { ReactNode } from 'react';
import { NavLink, useNavigate } from 'react-router-dom';
import { Icon } from './Icons';
import { flattenNav, type NavGroup } from './nav';
import { useLiff } from '../lib/liff';

export interface ShellProps {
  groups: NavGroup[];
  tabs: string[];
  brandSub: string;
  children: ReactNode;
  campaignCount?: number;
  onLogout?: () => void;
  accountName?: string;
  /** Dark chrome for the operator-facing member app (LINE in-app view). */
  tone?: 'light' | 'dark';
}

export function Shell({
  groups,
  tabs,
  brandSub,
  children,
  campaignCount,
  onLogout,
  accountName,
  tone = 'light',
}: ShellProps) {
  const dark = tone === 'dark';
  const t = {
    sidebar: dark ? 'border-[#1e2a24] bg-[#0b1310]' : 'border-line bg-card',
    sidebarText: dark ? 'text-[#93a29a]' : 'text-ink-2',
    sidebarTextHover: dark ? 'hover:bg-[#131d19] hover:text-[#e6efe9]' : 'hover:bg-ground hover:text-ink',
    active: dark ? 'bg-[#123326] font-bold text-[#4ade80]' : 'bg-tint font-bold text-action',
    brand: dark ? 'text-[#e6efe9]' : '',
    brandSub: dark ? 'text-[#6b7f75]' : 'text-ink-2',
    group: dark ? 'text-[#5b6f65]' : 'text-ink-3',
    bottombar: dark ? 'border-[#1e2a24] bg-[#0b1310]' : 'border-line bg-card',
    tabIdle: dark ? 'font-medium text-[#6b7f75]' : 'font-medium text-ink-2',
    tabActive: dark ? 'font-bold text-[#4ade80]' : 'font-bold text-action',
    sheet: dark ? 'bg-[#0b1310]' : 'bg-card',
    sheetTitle: dark ? 'text-[#e6efe9]' : '',
    foot: dark ? 'text-[#4d5f56]' : 'text-ink-3',
    badge: dark ? 'bg-[#16a34a]' : 'bg-brand',
  };
  const [sheetOpen, setSheetOpen] = useState(false);
  const liff = useLiff();
  const navigate = useNavigate();
  const items = flattenNav(groups);

  // Escape closes the mobile sheet.
  useEffect(() => {
    if (!sheetOpen) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') setSheetOpen(false);
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [sheetOpen]);

  const badgeFor = (badge?: string) => {
    if (badge === 'campaigns' && campaignCount && campaignCount > 0) {
      return campaignCount > 99 ? '99+' : String(campaignCount);
    }
    return null;
  };

  const renderNav = (withGroups: boolean) => (
    <>
      {groups.map((g) => (
        <div key={g.group}>
          {withGroups && (
            <div className={`px-3 pb-1.5 pt-3.5 text-[11px] font-bold uppercase tracking-[0.06em] ${t.group}`}>
              {g.group}
            </div>
          )}
          {g.items.map((item) => {
            const badge = badgeFor(item.badge);
            return (
              <NavLink
                key={item.key}
                to={item.to}
                end={item.to === '/member'}
                onClick={() => setSheetOpen(false)}
                className={({ isActive }) =>
                  [
                    'flex items-center gap-2.5 rounded-control px-3 py-2.5 text-sm transition-colors',
                    isActive ? t.active : `${t.sidebarText} ${t.sidebarTextHover}`,
                  ].join(' ')
                }
              >
                <item.icon size={20} className="shrink-0" />
                <span className="truncate">{item.label}</span>
                {badge && (
                  <span className={`ml-auto flex h-5 min-w-5 items-center justify-center rounded-full px-1.5 text-[11.5px] font-bold text-white ${t.badge}`}>
                    {badge}
                  </span>
                )}
              </NavLink>
            );
          })}
        </div>
      ))}
    </>
  );

  const liffBanner = () => {
    if (liff.status === 'pending') {
      return (
        <div className="mb-5 flex items-start gap-2.5 rounded-control bg-amber-tint px-3.5 py-2.5 text-[13.5px] text-amber">
          <Icon.Warn size={18} className="mt-0.5 shrink-0" />
          <div>
            <strong>Pending approval</strong>
            <div className="mt-0.5 text-[13px]">{liff.pendingMessage}</div>
          </div>
        </div>
      );
    }
    if (liff.status === 'error' && liff.errorMessage) {
      return (
        <div className="mb-5 flex items-start gap-2.5 rounded-control bg-red-tint px-3.5 py-2.5 text-[13.5px] text-red">
          <Icon.Warn size={18} className="mt-0.5 shrink-0" />
          <div>{liff.errorMessage}</div>
        </div>
      );
    }
    return null;
  };

  return (
    <div className="flex min-h-screen">
      {/* Sidebar (desktop) */}
      <aside
        aria-label="Main menu"
        className={`fixed inset-y-0 left-0 z-20 hidden w-60 flex-col gap-0.5 overflow-y-auto border-r px-3 py-5 md:flex ${t.sidebar}`}
      >
        <div className="flex items-center gap-2.5 px-2.5 pb-4">
          <Brand />
          <div>
            <div className={`text-[15px] font-bold leading-tight tracking-[-0.01em] ${t.brand}`}>SPIDER-BOT v5</div>
            <div className={`mt-px text-[11.5px] ${t.brandSub}`}>{brandSub}</div>
          </div>
        </div>
        {renderNav(true)}
        <div className="flex-1" />
        {onLogout && (
          <button
            type="button"
            onClick={onLogout}
            className={`flex w-full cursor-pointer items-center gap-2.5 rounded-control border-none bg-transparent px-3 py-2.5 text-left text-sm ${t.sidebarText} ${t.sidebarTextHover}`}
          >
            <Icon.Logout size={20} className="shrink-0" />
            Sign out
          </button>
        )}
        <div className={`px-3 py-2.5 text-xs ${t.foot}`}>v5.0 · id-verifyth.com</div>
      </aside>

      {/* Content */}
      <main className="min-w-0 flex-1 px-4 pb-24 pt-5 md:ml-60 md:px-8 md:pb-12 md:pt-7">
        {liffBanner()}
        {children}
      </main>

      {/* Bottom tab bar (mobile) */}
      <nav
        aria-label="Main menu (mobile)"
        className={`fixed inset-x-0 bottom-0 z-30 border-t px-1 pb-[calc(6px+env(safe-area-inset-bottom))] pt-1.5 md:hidden ${t.bottombar}`}
      >
        <div className="flex">
          {tabs.map((key) => {
            if (key === 'menu') {
              return (
                <button
                  key="menu"
                  type="button"
                  onClick={() => setSheetOpen(true)}
                  className={`flex flex-1 cursor-pointer flex-col items-center gap-0.5 rounded-control border-none bg-transparent px-0.5 py-1.5 text-[11px] ${t.tabIdle}`}
                >
                  <Icon.Menu size={22} />
                  Menu
                </button>
              );
            }
            const item = items.find((i) => i.key === key);
            if (!item) return null;
            return (
              <NavLink
                key={key}
                to={item.to}
                end={item.to === '/member'}
                className={({ isActive }) =>
                  [
                    'flex flex-1 flex-col items-center gap-0.5 rounded-control px-0.5 py-1.5 text-[11px]',
                    isActive ? t.tabActive : t.tabIdle,
                  ].join(' ')
                }
              >
                <item.icon size={22} />
                <span className="max-w-full truncate">{item.label}</span>
              </NavLink>
            );
          })}
        </div>
      </nav>

      {/* Nav sheet (mobile) */}
      {sheetOpen && (
        <div
          className="fixed inset-0 z-40 bg-[rgba(16,24,32,0.4)]"
          onClick={(e) => {
            if (e.target === e.currentTarget) setSheetOpen(false);
          }}
        >
          <div
            role="dialog"
            aria-modal="true"
            aria-label="All menus"
            className={`absolute inset-x-0 bottom-0 max-h-[72vh] overflow-y-auto rounded-t-2xl p-4 ${t.sheet}`}
          >
            <div className="mb-2 flex items-center justify-between px-2.5">
              <div className={`text-sm font-bold ${t.sheetTitle}`}>Menu</div>
              <button
                type="button"
                onClick={() => setSheetOpen(false)}
                className="cursor-pointer border-none bg-transparent px-2 py-1 text-[13px] font-bold text-action"
              >
                Close
              </button>
            </div>
            {renderNav(true)}
            {onLogout && (
              <button
                type="button"
                onClick={() => {
                  setSheetOpen(false);
                  void onLogout();
                }}
                className={`mt-2 flex w-full cursor-pointer items-center gap-2.5 rounded-control border-none bg-transparent px-3 py-3 text-left text-[15px] ${t.sidebarText}`}
              >
                <Icon.Logout size={20} />
                Sign out
              </button>
            )}
          </div>
        </div>
      )}

      {/* Floating account chip when signed in through LINE */}
      {accountName && (
        <div className="fixed bottom-[76px] right-3 z-10 max-w-[60vw] truncate rounded-full bg-ink px-3 py-1.5 text-[11.5px] text-white shadow-lift md:bottom-4 md:right-4">
          {accountName}
        </div>
      )}
      {/* Keep navigate referenced for future deep-link helpers */}
      <span className="hidden" aria-hidden="true" onClick={() => navigate('/')} />
    </div>
  );
}

export function Brand({ size = 30 }: { size?: number }) {
  return (
    <svg width={size} height={size} viewBox="0 0 40 40" fill="none" aria-hidden="true" className="shrink-0">
      <rect width="40" height="40" rx="10" fill="#06c755" />
      <g stroke="#fff" strokeWidth="2.4" strokeLinecap="round" fill="none">
        <path d="M20 8v24M8 20h24M11.5 11.5l17 17M28.5 11.5l-17 17" />
      </g>
    </svg>
  );
}
