import { Shell } from '../components/Shell';
import { ADMIN_NAV, ADMIN_TABS } from '../components/nav';
import { Panel } from '../components/ui';
import { useLogout } from '../lib/auth';
import { useLiff } from '../lib/liff';

/**
 * Placeholder for admin pages that still live in the server-rendered panel.
 * It keeps the SPA honest: the page exists, the work is not migrated yet.
 */
export function LegacyNotice() {
  const logout = useLogout();
  const liff = useLiff();

  return (
    <Shell
      groups={ADMIN_NAV}
      tabs={ADMIN_TABS}
      brandSub="Admin Console"
      accountName={liff.accountName}
      onLogout={() => void logout()}
    >
      <div className="mb-5">
        <h1 className="m-0 mb-1 text-[24px] font-bold tracking-[-0.02em]">This page is still in the original panel.</h1>
        <p className="m-0 text-[13.5px] text-ink-2">
          The dashboard has moved here. The remaining pages can still use the same panel during the move.
        </p>
      </div>

      <Panel title="Open the legacy panel" subtitle="All features are still available">
        <ul className="m-0 grid list-none gap-2 p-0">
          {[
            ['Campaigns', '/admin/campaigns'],
            ['Templates', '/admin/templates'],
            ['A/B Testing', '/admin/ab-test'],
            ['Zero-Click', '/admin/zero-click'],
            ['Device Tracking', '/admin/mobilocate'],
            ['Analytics', '/admin/analytics'],
            ['Media Library', '/admin/photos'],
            ['Webhooks', '/admin/webhooks'],
            ['Users', '/admin/users'],
            ['Audit Log', '/admin/audit-log'],
            ['Settings', '/admin/settings'],
          ].map(([label, href]) => (
            <li key={href}>
              <a
                href={href}
                className="flex items-center justify-between rounded-control border border-line bg-card px-3.5 py-3 text-[14px] font-medium text-ink hover:bg-ground hover:no-underline"
              >
                {label}
                <span aria-hidden="true" className="text-ink-3">→</span>
              </a>
            </li>
          ))}
        </ul>
      </Panel>
    </Shell>
  );
}
