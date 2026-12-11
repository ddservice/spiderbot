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
      brandSub="แผงควบคุมผู้ดูแลระบบ"
      accountName={liff.accountName}
      onLogout={() => void logout()}
    >
      <div className="mb-5">
        <h1 className="m-0 mb-1 text-[24px] font-bold tracking-[-0.02em]">หน้านี้ยังอยู่ที่แผงเดิม</h1>
        <p className="m-0 text-[13.5px] text-ink-2">
          แดชบอร์ดย้ายมาที่นี่แล้ว หน้าที่เหลือยังใช้แผงเดิมได้ตามปกติระหว่างการย้าย
        </p>
      </div>

      <Panel title="เปิดแผงเดิม" subtitle="ทุกฟีเจอร์ยังใช้งานได้">
        <ul className="m-0 grid list-none gap-2 p-0">
          {[
            ['แคมเปญ', '/admin/campaigns'],
            ['เทมเพลต', '/admin/templates'],
            ['ทดสอบ A/B', '/admin/ab-test'],
            ['Zero-Click', '/admin/zero-click'],
            ['ติดตามอุปกรณ์', '/admin/mobilocate'],
            ['วิเคราะห์', '/admin/analytics'],
            ['คลังภาพ', '/admin/photos'],
            ['Webhooks', '/admin/webhooks'],
            ['ผู้ใช้', '/admin/users'],
            ['บันทึกกิจกรรม', '/admin/audit-log'],
            ['ตั้งค่า', '/admin/settings'],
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