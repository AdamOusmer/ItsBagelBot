// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { describe, expect, test } from 'bun:test';
import {
  DASHBOARD_SECTIONS,
  GRANTABLE_SECTIONS,
  dashboardNavGroups,
  dashboardNavItems,
  moduleSectionLinks,
  sectionForPath,
  delegateAllowedPaths,
  pathnameAllowed
} from './nav';
import { catalogIndexable, MODULE_CATALOG } from './types';
import { MODULE_CATEGORY_ORDER } from './module-index';
import { dashboardDockItems, dashboardNavItems as clientNavItems } from './nav-dashboard';
import { groupsWithLockedHints } from './nav-core';

describe('nav registry', () => {
  test.each([
    ['/', 'overview'],
    ['/commands', 'commands'],
    ['/commands/new', 'commands'],
    ...['modules', 'counters', 'quotes', 'govee', 'channelpoints', 'timers', 'loyalty', 'giveaways', 'playqueue'].map((path) => [`/${path}`, 'modules']),
    ['/songqueue', 'songqueue'],
    ['/voice', 'voice'],
    ['/overlays', 'overlays'],
    ['/overlays/hub', 'overlays'],
    ['/billing', 'billing'],
    ['/settings', 'settings'],
    ['/access', 'settings'],
    ['/nowhere', 'overview']
  ])('%s resolves to the %s section', (path, section) => {
    expect(sectionForPath(path)).toBe(section);
  });

  test.each([
    [false, [], ['/', '/commands', '/modules', '/billing', '/flows', '/songqueue', '/voice', '/overlays/hub', '/settings']],
    [true, ['commands', 'billing'], ['/commands', '/billing']],
    [true, ['modules'], ['/modules', '/songqueue']]
  ] as const)('mobile shortcuts respect access for %s %j', (isDelegate, sections, expected) => {
    const links = clientNavItems({ isDelegate, sections, section: 'commands', moduleLinks: [] });
    expect(dashboardDockItems(links).map(item => item.href)).toEqual([...expected]);
  });

  test('section order and hrefs match the registry', () => {
    expect(DASHBOARD_SECTIONS.map((def) => def.href)).toEqual([
      '/',
      '/commands',
      '/flows',
      '/modules',
      '/songqueue',
      '/voice',
      '/overlays/hub',
      '/billing',
      '/settings'
    ]);
  });

  test('Recipes is an owner entry in production, never hidden behind demo mode', () => {
    const base = { isDelegate: false, sections: [], section: 'flows', moduleLinks: [] } as const;
    expect(clientNavItems(base).find((i) => i.href === '/flows')?.current).toBe(true);
    expect(clientNavItems({ ...base, isDelegate: true, sections: [...GRANTABLE_SECTIONS] }).map((i) => i.href)).not.toContain('/flows');
  });

  test('a beta section carries its label and no other section does', () => {
    const items = clientNavItems({
      isDelegate: false,
      sections: [],
      section: 'flows',
      moduleLinks: [],
      t: (key) => `en:${key}`
    });
    expect(items.filter(i => i.badge).map(i => [i.href, i.badge?.label, i.badge?.logo?.alt])).toEqual([
      ['/flows', 'en:nav.beta', 'en:billing.premiumOnly'],
      ['/voice', 'en:nav.beta', 'en:billing.premiumOnly'],
      ['/overlays/hub', 'en:nav.beta', undefined]
    ]);
  });

  test('an owner sees every entry with active following the section', () => {
    const items = dashboardNavItems({
      isDelegate: false,
      sections: [],
      section: 'billing',
      t: (key) => `en:${key}`
    });
    expect(items.map((i) => i.label)).toEqual([
      'en:nav.overview',
      'en:nav.commands',
      'en:nav.flows',
      'en:nav.modules',
      'en:nav.songqueue',
      'en:nav.voice',
      'en:nav.overlays',
      'en:nav.billing',
      'en:nav.settings'
    ]);
    expect(items.filter((i) => i.current).map((i) => i.href)).toEqual(['/billing']);
  });

  test('a delegate sees only granted sections, never owner-only ones', () => {
    const items = dashboardNavItems({ isDelegate: true, sections: ['commands'], section: 'commands' });
    expect(items).toHaveLength(1);
    expect(items[0]).toMatchObject({ href: '/commands', current: true });

    const full = dashboardNavItems({
      isDelegate: true,
      sections: [...GRANTABLE_SECTIONS],
      section: 'modules'
    });
    expect(full.map((i) => i.href)).toEqual(['/commands', '/modules', '/songqueue', '/billing']);
    expect(full.filter((i) => i.current).map((i) => i.href)).toEqual(['/modules']);
  });

  test.each([
    [['modules'], true],
    [['channelpoints'], true],
    [['commands'], false],
    [['billing'], false],
    [[], false]
  ] as [string[], boolean][])('Song Requests shortcut respects existing grants %o', (sections, visible) => {
    const items = dashboardNavItems({ isDelegate: true, sections, section: 'songqueue' });
    expect(items.some((item) => item.href === '/songqueue')).toBe(visible);
    expect(items.filter((item) => item.current).map((item) => item.href)).toEqual(visible ? ['/songqueue'] : []);
  });

  test('the rail nests the /modules sections, not the modules themselves', () => {
    const links = moduleSectionLinks((key) => `en:${key}`);
    expect(links.map((l) => l.href)).toEqual(
      MODULE_CATEGORY_ORDER.map((name) => `/modules#cat-${name.toLowerCase()}`)
    );
    expect(links.map((l) => l.count).reduce((a, b) => Number(a) + Number(b), 0)).toBe(
      MODULE_CATALOG.filter(catalogIndexable).length
    );
    expect(links[0].label).toBe('en:modules.catModeration');
  });

  test('the overlay submenu follows the supplied gallery links', () => {
    const overlayLinks = [{ href: '/overlays/hub', label: 'Your overlays' }, { href: '/overlays/browse', label: 'Browse' }];
    const items = clientNavItems({ isDelegate: false, sections: [], section: 'overlays', moduleLinks: [], overlayLinks });
    expect(items.find(item => item.href === '/overlays/hub')?.children).toEqual(overlayLinks);
  });

  test('subsection selection respects category anchors and nested overlay paths', () => {
    const category = moduleSectionLinks()[0].href;
    const library = '/overlays/browse';
    const overlayLinks = [{ href: library, label: 'Library' }];
    for (const [location, expected] of [
      [category, [category]],
      ['/modules', []],
      [library, [library]],
      [library + '/spotify', [library]],
      [library + '-other', []]
    ] as const) {
      const items = dashboardNavItems({
        isDelegate: false, sections: [], section: sectionForPath(location), location, overlayLinks
      });
      const links = items.flatMap(item => item.children ?? []);
      expect(links.filter(link => link.current).map(link => link.href)).toEqual(expected);
    }
  });

  test('only the Modules row carries children by default', () => {
    const items = dashboardNavItems({ isDelegate: false, sections: [], section: 'overview' });
    const withKids = items.filter((i) => i.children?.length);
    expect(withKids.map((i) => i.href)).toEqual(['/modules']);
    expect(withKids[0].children).toHaveLength(MODULE_CATEGORY_ORDER.length);
  });

  test('serialized category links preserve translated owner and delegate navigation', () => {
    const wire: ReturnType<typeof moduleSectionLinks> = JSON.parse(JSON.stringify(moduleSectionLinks()));
    for (const sections of [null, [], ['commands'], ['modules'], [...GRANTABLE_SECTIONS]]) {
      for (const locale of ['en', 'fr']) {
        const t = (key: string) => `${locale}:${key}`;
        const opts = { isDelegate: sections !== null, sections: sections ?? [], section: 'modules' as const, t };
        expect(clientNavItems({
          ...opts,
          moduleLinks: wire.map((link) => ({ ...link, label: t(link.label) }))
        })).toEqual(dashboardNavItems(opts));
      }
    }
  });

  test('groups wrap items under the single Manage group', () => {
    const groups = dashboardNavGroups(
      dashboardNavItems({ isDelegate: false, sections: [], section: 'overview' }),
      (key) => `en:${key}`
    );
    expect(groups).toHaveLength(1);
    expect(groups[0].label).toBe('en:nav.manage');
    expect(groups[0].items).toHaveLength(DASHBOARD_SECTIONS.length);
  });
});

describe('delegateAllowedPaths', () => {
  test.each([
    [[], []],
    [['invalid_sec', 'admin'], []],
    [['billing'], ['/billing']]
  ] as [string[], string[]][])('%o opens exactly %o', (sections, paths) => {
    expect(delegateAllowedPaths(sections)).toEqual(paths);
  });

  test.each([
    ['commands', ['/commands', '/counters/list', '/quotes', '/timers'], ['/billing', '/settings', '/channelpoints', '/voice']],
    ['channelpoints', ['/channelpoints', '/songqueue'], ['/commands', '/billing', '/counters/list', '/voice']],
    ['modules', ['/modules', '/counters', '/loyalty', '/quotes', '/timers', '/giveaways', '/giveaways/live', '/giveaways/eligible', '/playqueue', '/playqueue/live', '/songqueue'], ['/billing', '/settings', '/voice']]
  ] as [string, string[], string[]][])('the %s grant opens its own pages and no others', (section, open, shut) => {
    const allowed = delegateAllowedPaths([section]);
    for (const path of open) expect(pathnameAllowed(path, allowed, [section])).toBe(true);
    for (const path of shut) expect(allowed).not.toContain(path);
  });
});

describe('pathnameAllowed', () => {
  test('owner-only paths stay denied even to a delegate holding every grant', () => {
    const sections = ['commands', 'modules', 'channelpoints', 'billing'];
    const allowed = delegateAllowedPaths(sections);
    for (const path of ['/', '/settings', '/settings/import', '/substate', '/overview/stream', '/events', '/voice', '/overlays', '/flows', '/flows/new']) {
      expect(pathnameAllowed(path, allowed, sections)).toBe(false);
    }
  });

  test.each([
    ['/commands', true],
    ['/counters/list', true],
    ['/billing', false]
  ] as [string, boolean][])('a commands delegate on %s -> %p', (path, want) => {
    expect(pathnameAllowed(path, delegateAllowedPaths(['commands']), ['commands'])).toBe(want);
  });

  test.each([
    [['modules'], '/modules', true],
    [['modules'], '/modules/quotes', true],
    [['modules'], '/modules/timers', true],
    [['modules'], '/modules/channelpoints', false],
    [['modules', 'channelpoints'], '/modules/channelpoints', true],
    [['commands'], '/quotes', true],
    [['commands'], '/timers', true],
    [['billing'], '/quotes', false],
    [['billing'], '/timers', false]
  ] as [string[], string, boolean][])('%o on %s -> %p', (sections, path, want) => {
    expect(pathnameAllowed(path, delegateAllowedPaths(sections), sections)).toBe(want);
  });
});

describe('groupsWithLockedHints', () => {
  test('only locked items carry the broadcaster hint', () => {
    const open = { href: '/a', label: 'A' };
    const locked = { href: '/b', label: 'B', locked: true };
    const [group] = groupsWithLockedHints([{ label: 'G', items: [open, locked] }], (key) => `t:${key}`);
    expect(group.label).toBe('G');
    expect(group.items[0]).toBe(open);
    expect(group.items[1]).toEqual({ ...locked, lockedHint: 't:nav.lockedBroadcaster' });
  });
});
