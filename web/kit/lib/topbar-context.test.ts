// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { describe, expect, test } from 'bun:test';
import { STATIC_LOCALES, staticText } from './i18n/static';
import { buildConsoleContext, consoleAccountRole, type ConsoleContextInput, type ConsoleRoleInput } from './topbar-context';

function t(key: string, params?: Record<string, string | number>): string {
  const raw = staticText('en', key);
  if (!params) return raw;
  return raw.replace(/\{(\w+)\}/g, (_, k) => String(params[k] ?? ''));
}

describe('buildConsoleContext', () => {
  test('returns undefined for an owner session without impersonation', () => {
    expect(buildConsoleContext(t, { login: 'mavey_tv' })).toBeUndefined();
  });

  test.each(STATIC_LOCALES)('keeps the shared board and the acting account distinct in %s', (locale) => {
    const translate: typeof t = (key, params) => staticText(locale, key).replace(/\{(\w+)\}/g, (_, k) => String(params?.[k] ?? ''));
    const context = buildConsoleContext(translate, {
      login: 'alex_mod', delegateLogin: 'mavey_tv', impersonatorLogin: 'staff', sectionLabels: ['Commands'],
    })!;
    expect(context.subjectPre + context.subject! + context.subjectPost).toBe(translate('banner.sharedOwner', { owner: 'mavey_tv' }));
    expect(context.actingLabel).toContain('alex_mod');
    expect(context.statusText).toContain('staff');
    expect(new Set(context.actions.map(item => item.label)).size).toBe(2);
  });

  test.each([
    [
      'shared access builds a warm context with a leave link',
      { login: 'alex_mod', delegateLogin: 'mavey_tv', sectionLabels: ['Commands', 'Timers', 'Quotes'] } satisfies ConsoleContextInput,
      {
        tone: 'warm',
        subject: 'mavey_tv',
        subjectPost: "'s dashboard",
        sharedLabel: 'Shared access',
        signedInLabel: 'Signed in as alex_mod',
        scopesTitle: 'Commands, Timers, Quotes',
        actions: [{ label: 'Leave shared', compactLabel: 'Exit', href: '/delegate/exit' }],
      },
    ],
    [
      'admin view builds a danger context with logout form action',
      { login: 'mavey_tv', impersonatorLogin: 'itsmavey' } satisfies ConsoleContextInput,
      {
        tone: 'danger',
        subject: 'mavey_tv',
        subjectPost: "'s dashboard",
        actingLabel: 'Impersonating mavey_tv',
        statusText: 'Viewing as mavey_tv (admin itsmavey)',
        actions: [{ label: 'End view', compactLabel: 'Exit', formAction: '/auth/logout' }],
      },
    ],
    [
      'stacked session merges shared and admin into one compact danger context',
      {
        delegateLogin: 'mavey_tv',
        sectionLabels: ['Commands'],
        login: 'alex_mod',
        impersonatorLogin: 'itsmavey',
      } satisfies ConsoleContextInput,
      {
        tone: 'danger',
        subject: 'mavey_tv',
        sharedLabel: 'Shared access',
        actingLabel: 'Impersonating alex_mod',
        actions: [
          { label: 'Leave shared', compactLabel: 'Exit', href: '/delegate/exit', subtle: true },
          { label: 'End view', compactLabel: 'Exit', formAction: '/auth/logout' },
        ],
      },
    ],
  ])('%s', (_label, input, expected) => {
    expect(buildConsoleContext(t, input)).toMatchObject(expected);
  });
});

describe('consoleAccountRole', () => {
  test.each([
    ['owner session keeps broadcaster role', { isDelegate: false } satisfies ConsoleRoleInput, 'Broadcaster'],
    ['delegated session clarifies signed-in identity', { isDelegate: true } satisfies ConsoleRoleInput, 'Signed in as you'],
    [
      'admin view labels the acting admin',
      { isDelegate: false, impersonatorLogin: 'itsmavey' } satisfies ConsoleRoleInput,
      'Admin: itsmavey',
    ],
  ])('%s', (_label, input, want) => {
    expect(consoleAccountRole(t, input)).toBe(want);
  });
});
