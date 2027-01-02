// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { expect, test } from 'bun:test';
import { DASHBOARD_SECTIONS } from '../lib/nav-dashboard';
import { routeIds } from '../../dashboard/resources/js/routes';
import { componentForPath, defineRoutes, groupOf, isPagePath, paramsOf, routeIdOf } from '../inertia/routes';

defineRoutes(routeIds);

test.each(DASHBOARD_SECTIONS.map(section => section.href))(
  'dashboard navigation keeps %s inside the app shell',
  (href) => {
    const component = componentForPath(href);
    expect(component && groupOf(component)).toBe('(app)');
  }
);

test.each(['/overlays/browse', '/overlays/browse/spotify', '/overlays/browse/support'])(
  'the Library intercepts and preloads %s in the dashboard shell',
  (path) => {
    const component = componentForPath(path);
    expect([isPagePath(path), component]).toEqual([true, 'OverlaysBrowse']);
    expect(groupOf(component!)).toBe('(app)');
    expect(routeIdOf(component!, path)).toBe('/(app)' + path);
  }
);

test('the Library only intercepts registered categories', () => {
  expect(isPagePath('/overlays/browse/unknown')).toBe(false);
  expect(componentForPath('/overlays/browse/spotify/')).toBe('OverlaysBrowse');
  expect(paramsOf('ModuleEditor', '/modules/example')).toEqual({ id: 'example' });
});
