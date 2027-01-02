// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { Locale } from '@bagel/kit/i18n';

type Timestamp = string | null;

const DAY_MS = 86_400_000;
const formatsByLocale = new Map<Locale, ReturnType<typeof makeLocalDates>>();

export function localDates(locale: Locale) {
  const existing = formatsByLocale.get(locale);
  if (existing) return existing;

  const formats = makeLocalDates(locale);
  formatsByLocale.set(locale, formats);
  return formats;
}

const midnight = (stamp: number) => new Date(stamp).setHours(0, 0, 0, 0);

function makeLocalDates(locale: Locale) {
  const dates = new Intl.DateTimeFormat(locale, { dateStyle: 'medium' });
  const moments = new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeStyle: 'short' });
  const clocks = new Intl.DateTimeFormat(locale, { timeStyle: 'short' });
  const weekdays = new Intl.DateTimeFormat(locale, { weekday: 'long', day: 'numeric', month: 'long' });
  const relative = new Intl.RelativeTimeFormat(locale, { numeric: 'auto', style: 'short' });
  const days = new Intl.RelativeTimeFormat(locale, { numeric: 'auto' });

  const capitalized = (text: string) => text.charAt(0).toLocaleUpperCase(locale) + text.slice(1);

  function shown(value: Timestamp | undefined, format: (stamp: number) => string): string {
    const stamp = Date.parse(value ?? '');
    return Number.isNaN(stamp) ? '-' : format(stamp);
  }

  function since(stamp: number): string {
    const minutes = Math.max(Math.round((Date.now() - stamp) / 60_000), 0);
    if (minutes < 60) return relative.format(-minutes, 'minute');
    const hours = Math.round(minutes / 60);
    if (hours < 48) return relative.format(-hours, 'hour');
    return relative.format(-Math.round(hours / 24), 'day');
  }

  function dayOf(stamp: number): string {
    const past = Math.round((midnight(Date.now()) - midnight(stamp)) / DAY_MS);
    return capitalized(past === 0 || past === 1 ? days.format(-past, 'day') : weekdays.format(stamp));
  }

  return {
    date: (value?: Timestamp) => shown(value, dates.format),
    moment: (value?: Timestamp) => shown(value, moments.format),
    clock: (value?: Timestamp) => shown(value, clocks.format),
    ago: (value?: Timestamp) => shown(value, since),
    day: (value?: Timestamp) => shown(value, dayOf)
  };
}
