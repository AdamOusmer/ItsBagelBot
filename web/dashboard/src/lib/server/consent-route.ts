// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { safeReturnPath } from '@bagel/kit/return-path';

export function returnTo(url: URL): string {
  const next = safeReturnPath(url.searchParams.get('next')) ?? '/';
  const path = next.split(/[?#]/, 1)[0]?.replace(/\/$/, '');
  return path === '/consent' ? '/' : next;
}

export function consentPath(next: string): string {
  return `/consent?next=${encodeURIComponent(next)}`;
}

export function loginPath(next: string): string {
  return `/login?next=${encodeURIComponent(consentPath(next))}`;
}
