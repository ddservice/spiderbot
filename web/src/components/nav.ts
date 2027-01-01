/**
 * Navigation for the admin panel and the member app.
 * One definition per tree: the sidebar, the mobile tab bar and the sheet all
 * read from here, so a menu change happens in exactly one place.
 */
import type { ComponentType, SVGProps } from 'react';
import { Icon } from './Icons';

export interface NavItem {
  key: string;
  to: string;
  label: string;
  icon: ComponentType<SVGProps<SVGSVGElement> & { size?: number }>;
  badge?: 'campaigns';
}

export interface NavGroup {
  group: string;
  items: NavItem[];
}

/**
 * Admin panel — reduced to 9 items in 4 groups.
 *
 * Merged pages (still reachable by URL, just not in the menu):
 *   - Import from Link  → Templates page (button)
 *   - A/B Testing       → hidden until used
 *   - Monitor (Hits)    → Analytics page (tab)
 *   - Media Library     → Zero-Click page (tab)
 *   - Webhooks          → Settings page (tab)
 *   - Audit Log         → Settings page (tab)
 */
export const ADMIN_NAV: NavGroup[] = [
  {
    group: 'ภาพรวม',
    items: [{ key: 'dashboard', to: '/admin/dashboard', label: 'แดชบอร์ด', icon: Icon.Dashboard }],
  },
  {
    group: 'การทำงาน',
    items: [
      { key: 'campaigns', to: '/admin/campaigns', label: 'แคมเปญ', icon: Icon.Campaigns, badge: 'campaigns' },
      { key: 'templates', to: '/admin/templates', label: 'เทมเพลต', icon: Icon.Templates },
      { key: 'zeroclick', to: '/admin/zero-click', label: 'Zero-Click', icon: Icon.ZeroClick },
    ],
  },
  {
    group: 'ติดตามผล',
    items: [
      { key: 'devices', to: '/admin/devices', label: 'อุปกรณ์', icon: Icon.Devices },
      { key: 'analytics', to: '/admin/analytics', label: 'วิเคราะห์', icon: Icon.Analytics },
    ],
  },
  {
    group: 'ระบบ',
    items: [
      { key: 'users', to: '/admin/users', label: 'ผู้ใช้', icon: Icon.Users },
      { key: 'settings', to: '/admin/settings', label: 'ตั้งค่า', icon: Icon.Settings },
    ],
  },
];

/** Member app opened from the LINE rich menu. */
export const MEMBER_NAV: NavGroup[] = [
  {
    group: 'Workspace',
    items: [
      { key: 'home', to: '/member', label: 'Home', icon: Icon.Dashboard },
      { key: 'campaigns', to: '/member/campaigns', label: 'Campaigns', icon: Icon.Campaigns },
      { key: 'new', to: '/member/new', label: 'New Link', icon: Icon.Plus },
    ],
  },
  {
    group: 'Account',
    items: [{ key: 'account', to: '/member/account', label: 'Account', icon: Icon.Users }],
  },
];

/** Mobile tab bar: the five most used destinations per tree. */
export const ADMIN_TABS = ['dashboard', 'campaigns', 'templates', 'analytics', 'menu'];
export const MEMBER_TABS = ['home', 'campaigns', 'new', 'account'];

export function flattenNav(groups: NavGroup[]): NavItem[] {
  return groups.flatMap((g) => g.items);
}
