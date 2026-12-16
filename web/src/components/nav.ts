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
    group: 'Overview',
    items: [{ key: 'dashboard', to: '/admin/dashboard', label: 'Dashboard', icon: Icon.Dashboard }],
  },
  {
    group: 'Operations',
    items: [
      { key: 'campaigns', to: '/admin/campaigns', label: 'Campaigns', icon: Icon.Campaigns, badge: 'campaigns' },
      { key: 'templates', to: '/admin/templates', label: 'Templates', icon: Icon.Templates },
      { key: 'template-import', to: '/admin/templates/import', label: 'Import from Link', icon: Icon.Media },
      { key: 'abtest', to: '/admin/ab-test', label: 'A/B Testing', icon: Icon.ABTest },
      { key: 'zeroclick', to: '/admin/zero-click', label: 'Zero-Click', icon: Icon.ZeroClick },
    ],
  },
  {
    group: 'Tracking',
    items: [
      { key: 'devices', to: '/admin/devices', label: 'Device Tracking', icon: Icon.Devices },
      { key: 'hits', to: '/admin/hits', label: 'Monitor', icon: Icon.Analytics },
    ],
  },
  {
    group: 'Data',
    items: [
      { key: 'analytics', to: '/admin/analytics', label: 'Analytics', icon: Icon.Analytics },
      { key: 'media', to: '/admin/media', label: 'Media Library', icon: Icon.Media },
    ],
  },
  {
    group: 'Integrations',
    items: [{ key: 'webhooks', to: '/admin/webhooks', label: 'Webhooks', icon: Icon.Webhooks }],
  },
  {
    group: 'Administration',
    items: [
      { key: 'users', to: '/admin/users', label: 'Users', icon: Icon.Users },
      { key: 'audit', to: '/admin/audit', label: 'Audit Log', icon: Icon.Audit },
      { key: 'settings', to: '/admin/settings', label: 'Settings', icon: Icon.Settings },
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
export const ADMIN_TABS = ['dashboard', 'campaigns', 'zeroclick', 'devices', 'menu'];
export const MEMBER_TABS = ['home', 'campaigns', 'new', 'account'];

export function flattenNav(groups: NavGroup[]): NavItem[] {
  return groups.flatMap((g) => g.items);
}
