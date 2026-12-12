// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { seoHost } from '#lib/seo-host';

const NOT_FOUND_PATH = '/not-found';
const ERROR_PATH = '/error';

const SHOWN_CODES: ReadonlySet<number> = new Set([401, 403, 500, 502, 503]);

type PageUrl = Pick<URL, 'pathname' | 'hostname'> & { searchParams: Pick<URLSearchParams, 'get'> };

function isErrorStatus(status: number): boolean {
  return status >= 500 || SHOWN_CODES.has(status);
}

function onErrorPage(url: PageUrl): boolean {
  return url.pathname === NOT_FOUND_PATH || url.pathname === ERROR_PATH;
}

function withLang(path: string, url: PageUrl): string {
  const lang = url.searchParams.get('lang');
  if (!lang) return path;
  const joiner = path.includes('?') ? '&' : '?';
  return `${path}${joiner}lang=${encodeURIComponent(lang)}`;
}

export function errorTarget(url: PageUrl, status: number): string | null {
  if (onErrorPage(url) || seoHost(url) !== 'dashboard') return null;
  if (status === 404) return withLang(NOT_FOUND_PATH, url);
  if (isErrorStatus(status)) return withLang(`${ERROR_PATH}?code=${status}`, url);
  return null;
}
