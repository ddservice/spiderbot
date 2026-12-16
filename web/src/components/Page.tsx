/**
 * Page wrappers: every admin page shares the same shell, page head and
 * spacing. Adding a page means writing its body, not its chrome.
 */
import type { ReactNode } from 'react';
import { Shell } from './Shell';
import { ADMIN_NAV, ADMIN_TABS, MEMBER_NAV, MEMBER_TABS } from './nav';
import { useLogout } from '../lib/auth';
import { useLiff } from '../lib/liff';
import { NotificationBell } from './NotificationBell';

export function PageHead({
  title,
  subtitle,
  actions,
  bell = false,
}: {
  title: string;
  subtitle?: string;
  actions?: ReactNode;
  bell?: boolean;
}) {
  return (
    <div className="mb-5 flex flex-wrap items-start justify-between gap-4">
      <div>
        <h1 className="m-0 mb-1 text-[24px] font-bold tracking-[-0.02em]">{title}</h1>
        {subtitle && <p className="m-0 text-[13.5px] text-ink-2">{subtitle}</p>}
      </div>
      {(bell || actions) && (
        <div className="flex flex-wrap items-center gap-2.5">
          {bell && <NotificationBell />}
          {actions}
        </div>
      )}
    </div>
  );
}

export function AdminPage({
  title,
  subtitle,
  actions,
  children,
  campaignCount,
}: {
  title: string;
  subtitle?: string;
  actions?: ReactNode;
  children: ReactNode;
  campaignCount?: number;
}) {
  const logout = useLogout();
  const liff = useLiff();

  return (
    <Shell
      groups={ADMIN_NAV}
      tabs={ADMIN_TABS}
      brandSub="Admin Console"
      campaignCount={campaignCount}
      accountName={liff.accountName}
      onLogout={() => void logout()}
    >
      <PageHead title={title} subtitle={subtitle} actions={actions} bell />
      {children}
    </Shell>
  );
}

export function MemberPage({
  title,
  subtitle,
  actions,
  children,
}: {
  title: string;
  subtitle?: string;
  actions?: ReactNode;
  children: ReactNode;
}) {
  const logout = useLogout();
  const liff = useLiff();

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
        <PageHead title={title} subtitle={subtitle} actions={actions} />
        {children}
      </div>
    </Shell>
  );
}
