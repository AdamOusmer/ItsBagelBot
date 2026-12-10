// Copyright (c) 2026 Adam Ousmer. All rights reserved.

import { redirect, type Cookies } from '@sveltejs/kit';
import { gateModulePage } from '#lib/server/module-gate';
import { effectiveId } from '#lib/server/board';

export const SPOTIFY_STATE_COOKIE = 'spotify_oauth_state';

export const SPOTIFY_RETURN_COOKIE = 'spotify_oauth_return';

export const SPOTIFY_STATE_TTL_SECONDS = 600;

export type SpotifyReturn = '/songqueue' | '/welcome';

const ERROR_SLUGS = ['state', 'oauth', 'notoken', 'noapp', 'unconfigured', 'store', 'declined'];

const CONNECT_WARNINGS = ['owner_premium', 'not_registered'];

export function requireSongqueueActor(locals: App.Locals): string {
  gateModulePage(locals.session, 'songqueue');
  if (!locals.session) throw redirect(302, '/login?next=/songqueue');
  return effectiveId(locals.session);
}

export function songqueueFail(slug: string, back: SpotifyReturn = '/songqueue'): never {
  throw redirect(302, `${back}?e=${slug}`);
}

export function requestedReturn(url: URL): SpotifyReturn {
  return url.searchParams.get('return') === 'welcome' ? '/welcome' : '/songqueue';
}

export function takeReturn(cookies: Cookies): SpotifyReturn {
  const back = cookies.get(SPOTIFY_RETURN_COOKIE) === '/welcome' ? '/welcome' : '/songqueue';
  cookies.delete(SPOTIFY_RETURN_COOKIE, { path: '/' });
  return back;
}

export function spotifyReturnFlags(url: URL) {
  const query = url.searchParams;
  const error = query.get('e') ?? '';
  const warning = query.get('w') ?? '';
  return {
    justConnected: query.get('connected') === '1',
    errorSlug: ERROR_SLUGS.includes(error) ? error : '',
    connectWarning: CONNECT_WARNINGS.includes(warning) ? warning : ''
  };
}
