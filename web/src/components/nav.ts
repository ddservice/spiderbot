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
 * Admin panel. Terminology follows international security-tooling convention
 * (see docs/TERMINOLOGY.md): the English technical term is canonical, the Thai
 * label is the local explanation.
 */
export const ADMIN_NAV: NavGroup[] = [
  {
    group: 'ภาพรวม',
    items: [{ key: 'dashboard', to: '/admin/dashboard', label: 'แดชบอร์ด', icon: Icon.Dashboard }],
  },
  {
    group: 'ปฏิบัติการ',
    items: [
      { key: 'campaigns', to: '/admin/campaigns', label: 'แคมเปญ', icon: Icon.Campaigns, badge: 'campaigns' },
      { key: 'templates', to: '/admin/templates', label: 'เทมเพลต', icon: Icon.Templates },
      { key: 'template-import', to: '/admin/templates/import', label: 'สร้างจากลิงก์', icon: Icon.Media },
      { key: 'abtest', to: '/admin/ab-test', label: 'ทดสอบ A/B', icon: Icon.ABTest },
      { key: 'zeroclick', to: '/admin/zero-click', label: 'Zero-Click', icon: Icon.ZeroClick },
    ],
  },
  {
    group: 'ติดตาม',
    items: [
      { key: 'devices', to: '/admin/devices', label: 'ติดตามอุปกรณ์', icon: Icon.Devices },
      { key: 'hits', to: '/admin/hits', label: 'รายการที่เก็บได้', icon: Icon.Analytics },
    ],
  },
  {
    group: 'ข้อมูล',
    items: [
      { key: 'analytics', to: '/admin/analytics', label: 'วิเคราะห์', icon: Icon.Analytics },
      { key: 'media', to: '/admin/media', label: 'คลังภาพ', icon: Icon.Media },
    ],
  },
  {
    group: 'เชื่อมต่อ',
    items: [{ key: 'webhooks', to: '/admin/webhooks', label: 'Webhooks', icon: Icon.Webhooks }],
  },
  {
    group: 'จัดการระบบ',
    items: [
      { key: 'users', to: '/admin/users', label: 'ผู้ใช้', icon: Icon.Users },
      { key: 'audit', to: '/admin/audit', label: 'บันทึกกิจกรรม', icon: Icon.Audit },
      { key: 'settings', to: '/admin/settings', label: 'ตั้งค่า', icon: Icon.Settings },
    ],
  },
];

/** Member app opened from the LINE rich menu. */
export const MEMBER_NAV: NavGroup[] = [
  {
    group: 'ของฉัน',
    items: [
      { key: 'home', to: '/member', label: 'หน้าหลัก', icon: Icon.Dashboard },
      { key: 'campaigns', to: '/member/campaigns', label: 'แคมเปญ', icon: Icon.Campaigns },
      { key: 'new', to: '/member/new', label: 'สร้างลิงก์', icon: Icon.Plus },
    ],
  },
  {
    group: 'บัญชี',
    items: [{ key: 'account', to: '/member/account', label: 'บัญชี', icon: Icon.Users }],
  },
];

/** Mobile tab bar: the five most used destinations per tree. */
export const ADMIN_TABS = ['dashboard', 'campaigns', 'zeroclick', 'devices', 'menu'];
export const MEMBER_TABS = ['home', 'campaigns', 'new', 'account'];

export function flattenNav(groups: NavGroup[]): NavItem[] {
  return groups.flatMap((g) => g.items);
}
