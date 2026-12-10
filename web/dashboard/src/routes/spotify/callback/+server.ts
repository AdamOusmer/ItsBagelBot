// Copyright (c) 2026 Adam Ousmer. All rights reserved.

import type { RequestHandler } from './$types';
import { redirect } from '@sveltejs/kit';
import { rpc } from '@bagel/kit/server/nats';
import { logger } from '@bagel/kit/server/logger';
import { spotifyRedirectURI } from '#lib/server/oauth';
import { SUB, auditDashboardImpersonation } from '#lib/server/services';
import { spotifyStore } from '#lib/server/spotify-store';
import {
  SPOTIFY_STATE_COOKIE,
  requireSongqueueActor,
  songqueueFail,
  takeReturn,
  type SpotifyReturn
} from '#lib/server/spotify-oauth';

interface SpotifyGrantReply {
  refreshToken?: string;
  scopes: string[];
  warning?: string;
}

type Flow = { uid: string; back: SpotifyReturn };

async function exchangeCode(flow: Flow, code: string): Promise<SpotifyGrantReply> {
  let reply: { refresh_token?: string; scopes?: string[]; warning?: string; error?: string };
  try {
    reply = await rpc(
      `${SUB.gossip}.spotify.exchange`,
      { channel_id: flow.uid, code, redirect_uri: spotifyRedirectURI() },
      10000
    );
  } catch (err) {
    logger.error({ err }, '[spotify-callback] code exchange unreachable');
    songqueueFail('oauth', flow.back);
  }
  if (reply.error) {
    logger.warn({ err: reply.error }, '[spotify-callback] code exchange refused');
    songqueueFail('oauth', flow.back);
  }
  return {
    refreshToken: reply.refresh_token || undefined,
    scopes: Array.isArray(reply.scopes) ? reply.scopes : [],
    warning: reply.warning || undefined
  };
}

async function storeRefreshToken(flow: Flow, grant: SpotifyGrantReply): Promise<void> {
  try {
    await rpc<{ error?: string }>(
      `${SUB.spotifyKey}.set`,
      { user_id: flow.uid, refresh_token: grant.refreshToken, scopes: grant.scopes },
      5000
    );
  } catch (err) {
    logger.error({ err }, '[spotify-callback] token store failed');
    songqueueFail('store', flow.back);
  }
}

async function tokenPresent(flow: Flow): Promise<boolean> {
  try {
    const status = await rpc<{ present?: boolean }>(`${SUB.spotifyKey}.status`, { user_id: flow.uid }, 3000);
    return status.present === true;
  } catch {
    songqueueFail('store', flow.back);
  }
}

async function requireStoredToken(flow: Flow): Promise<void> {
  if (!(await tokenPresent(flow))) songqueueFail('notoken', flow.back);
}

function verifiedCode(
  code: string | null,
  state: string | null,
  storedState: string | undefined
): string | null {
  if (!code) return null;
  if (!state) return null;
  if (!storedState) return null;
  if (state !== storedState) return null;
  return code;
}

function connectedTarget(back: SpotifyReturn, warning: string | undefined): string {
  return warning ? `${back}?connected=1&w=${encodeURIComponent(warning)}` : `${back}?connected=1`;
}

export const GET: RequestHandler = async ({ url, cookies, locals }) => {
  const flow: Flow = { uid: requireSongqueueActor(locals), back: takeReturn(cookies) };

  const code = url.searchParams.get('code');
  const state = url.searchParams.get('state');
  const storedState = cookies.get(SPOTIFY_STATE_COOKIE);
  cookies.delete(SPOTIFY_STATE_COOKIE, { path: '/' });

  const error = url.searchParams.get('error');
  if (error === 'access_denied') songqueueFail('declined', flow.back);
  if (error) songqueueFail('oauth', flow.back);

  const accepted = verifiedCode(code, state, storedState);
  if (!accepted) songqueueFail('state', flow.back);

  const firstConnect = !(await tokenPresent(flow));
  const grant = await exchangeCode(flow, accepted);
  if (grant.refreshToken) await storeRefreshToken(flow, grant);
  else await requireStoredToken(flow);
  if (firstConnect) await spotifyStore(flow.uid).enableOnConnect();

  auditDashboardImpersonation(locals.session, 'spotify:connect', '');
  throw redirect(302, connectedTarget(flow.back, grant.warning));
};
