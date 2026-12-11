// Copyright (c) 2026 Adam Ousmer. All rights reserved.

import type { RequestHandler } from './$types';
import { redirect } from '@sveltejs/kit';
import { generateState } from '@bagel/kit/server/oauth';
import { spotifyAuthorizeURL, spotifyConfigured } from '#lib/server/oauth';
import { spotifyStore } from '#lib/server/spotify-store';
import { cookieOptions } from '#lib/server/cookies';
import {
  SPOTIFY_RETURN_COOKIE,
  SPOTIFY_STATE_COOKIE,
  SPOTIFY_STATE_TTL_SECONDS,
  requestedReturn,
  requireSongqueueActor,
  songqueueFail
} from '#lib/server/spotify-oauth';

export const GET: RequestHandler = async ({ cookies, url, locals }) => {
  const uid = requireSongqueueActor(locals);
  const back = requestedReturn(url);

  if (!spotifyConfigured()) songqueueFail('unconfigured', back);

  const app = await spotifyStore(uid).app();
  if (!app.present) songqueueFail('noapp', back);

  const state = generateState();
  cookies.set(SPOTIFY_STATE_COOKIE, state, cookieOptions(url, SPOTIFY_STATE_TTL_SECONDS));
  cookies.set(SPOTIFY_RETURN_COOKIE, back, cookieOptions(url, SPOTIFY_STATE_TTL_SECONDS));

  throw redirect(302, spotifyAuthorizeURL(app.clientId, state), { external: true });
};
