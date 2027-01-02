// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { navItems, resolveSection, identity, type SectionDef } from './nav-core';
import { staffAtLeast, type StaffRole } from './staff-role';
import type { NavChild, NavGroupDef, NavLink } from './types';
import type { IconName } from '@bagel/ui/lib/icons';
import type { MessageKey } from './i18n/keys';

export type AdminSectionId =
  | 'overview'
  | 'users'
  | 'analytics'
  | 'notifications'
  | 'campaigns'
  | 'giveaways'
  | 'shards'
  | 'trials'
  | 'lanes'
  | 'events'
  | 'counters'
  | 'deploys'
  | 'staff'
  | 'audit'
  | 'secrets'
  | 'settings';

export type AdminGroupId = 'outreach' | 'system' | 'access';

export interface AdminSectionDef extends SectionDef {
  id: AdminSectionId;
  group?: AdminGroupId;
  minRole?: StaffRole;
}

export const ADMIN_GROUP_LABEL: Record<AdminGroupId, MessageKey> = {
  outreach: 'adminNav.outreach',
  system: 'adminNav.system',
  access: 'adminNav.access'
};

export const ADMIN_SECTIONS: readonly AdminSectionDef[] = [
  { id: 'overview', labelKey: 'adminNav.overview', icon: 'overview', href: '/', match: ['/'] },
  { id: 'users', labelKey: 'adminNav.users', icon: 'users', href: '/users', match: ['/users'] },
  { id: 'analytics', labelKey: 'adminNav.analytics', icon: 'activity', href: '/analytics', match: ['/analytics'], minRole: 'admin' },
  {
    id: 'notifications',
    group: 'outreach',
    labelKey: 'adminNav.notifications',
    icon: 'bell',
    href: '/notifications',
    match: ['/notifications']
  },
  {
    id: 'campaigns',
    group: 'outreach',
    labelKey: 'adminNav.campaigns',
    icon: 'share',
    href: '/campaigns',
    match: ['/campaigns'],
    minRole: 'admin'
  },
  {
    id: 'giveaways',
    group: 'outreach',
    labelKey: 'adminNav.giveaways',
    icon: 'activity',
    href: '/giveaways',
    match: ['/giveaways'],
    minRole: 'admin'
  },
  { id: 'shards', group: 'system', labelKey: 'adminNav.shards', icon: 'server', href: '/shards', match: ['/shards'] },
  { id: 'trials', group: 'system', labelKey: 'adminNav.trials', icon: 'pulse', href: '/trials', match: ['/trials'], minRole: 'admin' },
  { id: 'lanes', group: 'system', labelKey: 'adminNav.lanes', icon: 'lanes', href: '/lanes', match: ['/lanes'] },
  { id: 'events', group: 'system', labelKey: 'adminNav.events', icon: 'pulse', href: '/events', match: ['/events'] },
  { id: 'counters', group: 'system', labelKey: 'adminNav.counters', icon: 'list', href: '/counters', match: ['/counters'], minRole: 'owner' },
  { id: 'deploys', labelKey: 'adminNav.deploys', icon: 'github', href: '/deploys', match: ['/deploys'], minRole: 'owner' },
  { id: 'staff', group: 'access', labelKey: 'adminNav.staff', icon: 'moderation', href: '/staff', match: ['/staff'], minRole: 'admin' },
  { id: 'audit', group: 'access', labelKey: 'adminNav.audit', icon: 'audit', href: '/audit', match: ['/audit'], minRole: 'admin' },
  { id: 'secrets', group: 'access', labelKey: 'adminNav.secrets', icon: 'lock', href: '/secrets', match: ['/secrets'], minRole: 'owner' },
  { id: 'settings', labelKey: 'adminNav.settings', icon: 'settings', href: '/settings', match: ['/settings'] }
];

export function adminSectionForPath(path: string): AdminSectionId {
  return resolveSection(ADMIN_SECTIONS, path, 'overview');
}

export function adminSectionVisible(def: AdminSectionDef, role: StaffRole): boolean {
  return !def.minRole || staffAtLeast(role, def.minRole);
}

export function adminSectionLabelKey(id: AdminSectionId): MessageKey {
  return ADMIN_SECTIONS.find((def) => def.id === id)?.labelKey ?? 'adminNav.overview';
}

type AdminNavOptions = {
  role: StaffRole;
  section: AdminSectionId;
  t?: (key: MessageKey) => string;
  liveCount?: number | null;
};

function adminLinks(opts: AdminNavOptions, sections: readonly AdminSectionDef[]): NavLink[] {
  const links = navItems({
    sections,
    visible: (def) => adminSectionVisible(def, opts.role),
    current: (def) => def.id === opts.section,
    t: opts.t
  });
  const users = links.find((link) => link.href === '/users');
  if (users && opts.liveCount !== undefined) {
    users.count = String(opts.liveCount ?? '');
  }
  return links;
}

export function adminNavItems(opts: AdminNavOptions): NavLink[] {
  return adminLinks(opts, ADMIN_SECTIONS);
}

const ADMIN_GROUP_ICON: Record<AdminGroupId, IconName> = {
  outreach: 'bell',
  system: 'server',
  access: 'moderation'
};

function asChild({ href, label, current }: NavLink): NavChild {
  return { href, label, ...(current ? { current } : {}) };
}

function adminBranch(opts: AdminNavOptions, id: AdminGroupId): NavLink[] {
  const links = adminLinks(opts, ADMIN_SECTIONS.filter((def) => def.group === id));
  if (links.length < 2) return links;
  const label = opts.t ?? identity;
  return [
    {
      href: links[0].href,
      icon: ADMIN_GROUP_ICON[id],
      label: label(ADMIN_GROUP_LABEL[id]),
      current: links.some((link) => link.current),
      children: links.map(asChild)
    }
  ];
}

function sectionLink(opts: AdminNavOptions, id: AdminSectionId): NavLink[] {
  return adminLinks(opts, ADMIN_SECTIONS.filter((def) => def.id === id));
}

export function adminNavGroups(opts: AdminNavOptions): NavGroupDef[] {
  const label = opts.t ?? identity;
  return [
    {
      label: label('nav.manage'),
      items: [
        ...sectionLink(opts, 'overview'),
        ...sectionLink(opts, 'users'),
        ...sectionLink(opts, 'analytics'),
        ...adminBranch(opts, 'outreach'),
        ...adminBranch(opts, 'system'),
        ...sectionLink(opts, 'deploys'),
        ...adminBranch(opts, 'access')
      ]
    },
    { items: sectionLink(opts, 'settings') }
  ];
}
