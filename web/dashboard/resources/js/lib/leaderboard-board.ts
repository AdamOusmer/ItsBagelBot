// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { LOGIN_RE } from '@bagel/kit/twitch-names';

const MAX_QUERY_LENGTH = 25;
const MAX_ID_LENGTH = 20;

function cleanViewerId(digits: string): string {
  return digits.replace(/^0+/, '').slice(0, MAX_ID_LENGTH + 1);
}

function cleanText(typed: string): string {
  const login = typed.replace(/[A-Z]/g, (c) => c.toLowerCase());
  return LOGIN_RE.test(login) ? login : typed.slice(0, MAX_QUERY_LENGTH + 1);
}

export function cleanQuery(raw: string | null): string {
  const typed = (raw ?? '').replace(/^[@\s]+/, '').trim();
  return /^\d+$/.test(typed) ? cleanViewerId(typed) : cleanText(typed);
}

export function boardHref(query: string, pathname: string): string {
  const params = new URLSearchParams();
  if (query) params.set('q', query);
  const qs = params.toString();
  return qs ? `${pathname}?${qs}` : pathname;
}
