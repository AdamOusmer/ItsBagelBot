// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { toast, toasts } from '@bagel/ui/svelte/toast';
import { get } from 'svelte/store';
import { DEFAULT_LOCALE, isLocale, translate } from '../lib/i18n/messages';

const RATE_LIMITED = 429;

export function isOutage(status: number): boolean {
  return status === RATE_LIMITED || status >= 500;
}

export function reportOutage(status?: number): void {
  const lang = document.documentElement.lang;
  const key = status === RATE_LIMITED ? 'error.rateLimitedDescription' : 'error.unavailableDescription';
  const message = translate(isLocale(lang) ? lang : DEFAULT_LOCALE, key);
  if (!get(toasts).some((item) => item.text === message)) toast('danger', message);
}
