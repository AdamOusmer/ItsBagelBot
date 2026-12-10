// Copyright (c) 2026 Adam Ousmer. All rights reserved.

import { rpc, rpcReply } from '@bagel/kit/server/nats';
import type {
  SpotifySrConfig,
  SpotifyQuotas,
  SpotifyRedeemConfig,
  SpotifyReward,
  RewardOnRedeem,
  SpotifySrPerm
} from '@bagel/kit';
import {
  blankSpotifyRedeem,
  blankSpotifySr,
  blankSpotifyQuotas,
  DISABLED_TRIGGERS_KEY,
  formatDisabledTriggers,
  MOD,
  moduleAllowedTriggers,
  moduleDef,
  parseDisabledTriggers
} from '@bagel/kit';
import { SUB } from './services';
import {
  listModulesForEditing,
  patchModule,
  patchModuleConfig,
} from './commands-store';
import { readModuleBlob } from './module-blob';
import { deleteRemoteReward, saveRewardFlow } from './reward-wire';
import type { RewardCore } from './reward-form';

export type {
  SpotifySrConfig,
  SpotifyRedeemConfig,
  SpotifyReward,
  RewardOnRedeem,
  SpotifySrPerm,
  SpotifyQuotas
};

const SONGQUEUE_MODULE = MOD.songqueue;
const SONGQUEUE_ALLOWED_TRIGGERS = moduleAllowedTriggers(moduleDef(SONGQUEUE_MODULE)!);

const REWARD_PROMPT = 'Type a song: a name like Never Gonna Give You Up, "artist - song", or paste a Spotify link';

export interface SpotifyView {
  enabled: boolean;
  sr: SpotifySrConfig;
  redeem: SpotifyRedeemConfig;
  quotas: SpotifyQuotas;
  maxDepth: number | null;
  disabledTriggers: string;
}

export interface SpotifyLimits {
  quotas: SpotifyQuotas;
  maxDepth: number | null;
}

export interface SpotifyGrant {
  connected: boolean;
  scopes: string[];
  needsReconnect: boolean;
}

export interface SpotifyPlayerQueue {
  current?: { id: string } | null;
  up_next?: { id: string }[];
  progress_ms?: number;
  duration_ms?: number;
  playing?: boolean;
  error?: string;
}

const PLAYBACK_SCOPE = 'user-modify-playback-state';

export async function readSpotifyPlayerQueue(userId: string): Promise<SpotifyPlayerQueue | null> {
  try {
    const reply = await rpcReply<SpotifyPlayerQueue>(
      `${SUB.gossip}.spotify.playerqueue`,
      { channel_id: userId, progress: true },
      8000
    );
    return reply.error ? null : reply;
  } catch {
    return null;
  }
}

export type RewardDraft = RewardCore;

export type SpotifyResult = { ok: true } | { ok: false; missingScope?: boolean; missingSpotifyScope?: boolean; error?: string; code?: string };

function coercePerm(v: unknown): SpotifySrPerm {
  return v === 'sub' || v === 'vip' || v === 'mod' || v === 'broadcaster' ? v : 'everyone';
}

function coerceOnRedeem(v: unknown): RewardOnRedeem {
  return v === 'cancel' || v === 'leave' ? v : 'fulfill';
}

const isObject = (v: unknown): v is object => !!v && typeof v === 'object';

function readSr(raw: Partial<SpotifySrConfig> | undefined): SpotifySrConfig {
  const sr = blankSpotifySr();
  if (!isObject(raw)) return { ...sr, enabled: true };
  sr.enabled = raw.enabled !== false;
  sr.perm = coercePerm(raw.perm);
  sr.allowOffline = raw.allowOffline === true;
  return sr;
}

function serializeSr(sr: SpotifySrConfig): SpotifySrConfig {
  return { enabled: sr.enabled, perm: sr.perm, allowOffline: sr.allowOffline };
}

function mirroredReward(raw: Partial<SpotifyReward> | null | undefined): SpotifyReward | null {
  if (!isObject(raw)) return null;
  if (!raw.rewardId) return null;
  return {
    rewardId: String(raw.rewardId),
    title: String(raw.title ?? ''),
    cost: Number(raw.cost ?? 0),
    color: String(raw.color ?? ''),
    cooldown: Number(raw.cooldown ?? 0)
  };
}

function readReward(raw: Partial<SpotifyReward> | null | undefined, rewardId: string): SpotifyReward | null {
  const mirrored = mirroredReward(raw);
  if (mirrored) return mirrored;
  if (rewardId) return { rewardId, title: '', cost: 0, color: '', cooldown: 0 };
  return null;
}

function readRedeem(
  raw: (Partial<SpotifyRedeemConfig> & { reward?: Partial<SpotifyReward> | null }) | undefined
): SpotifyRedeemConfig {
  const redeem = blankSpotifyRedeem();
  if (!isObject(raw)) return redeem;
  redeem.enabled = raw.enabled === true;
  redeem.rewardId = String(raw.rewardId ?? '');
  redeem.onRedeem = coerceOnRedeem(raw.onRedeem);
  redeem.replyMessage = String(raw.replyMessage ?? '');
  redeem.allowOffline = raw.allowOffline === true;
  redeem.reward = readReward(raw.reward, redeem.rewardId);
  return redeem;
}

export function positiveCount(raw: unknown): number | null {
  const n = typeof raw === 'string' && raw.trim() !== '' ? Number(raw) : raw;
  return typeof n === 'number' && Number.isFinite(n) && n >= 1 ? Math.floor(n) : null;
}

function readQuotas(raw: Partial<SpotifyQuotas> | undefined): SpotifyQuotas {
  const q = blankSpotifyQuotas();
  if (!isObject(raw)) return q;
  for (const tier of ['everyone', 'sub', 'vip', 'mod'] as const) {
    q[tier] = positiveCount(raw[tier]);
  }
  return q;
}

function readView(configs: unknown): SpotifyView {
  const c = (configs ?? {}) as {
    sr?: Partial<SpotifySrConfig>;
    redeem?: Partial<SpotifyRedeemConfig> & { reward?: Partial<SpotifyReward> | null };
    quotas?: Partial<SpotifyQuotas>;
    maxDepth?: unknown;
    disabledTriggers?: unknown;
  };
  return {
    enabled: false,
    sr: readSr(c.sr),
    redeem: readRedeem(c.redeem),
    quotas: readQuotas(c.quotas),
    maxDepth: positiveCount(c.maxDepth),
    disabledTriggers: String(c[DISABLED_TRIGGERS_KEY] ?? '')
  };
}

export interface SpotifyApp {
  present: boolean;
  clientId: string;
}

export interface SpotifyStore {
  read(): Promise<SpotifyView>;
  grant(): Promise<SpotifyGrant>;
  app(): Promise<SpotifyApp>;
  saveApp(clientId: string, clientSecret: string): Promise<SpotifyResult>;
  clearApp(): Promise<SpotifyResult>;
  setEnabled(enabled: boolean): Promise<SpotifyResult>;
  enableOnConnect(): Promise<SpotifyResult>;
  saveSr(sr: SpotifySrConfig): Promise<SpotifyResult>;
  saveLimits(limits: SpotifyLimits): Promise<SpotifyResult>;
  saveDisabledTriggers(raw: string): Promise<SpotifyResult>;
  setRedeemPath(path: { enabled: boolean; allowOffline: boolean }): Promise<SpotifyResult>;
  saveReward(draft: RewardDraft): Promise<SpotifyResult>;
  deleteReward(): Promise<SpotifyResult>;
  disconnect(): Promise<SpotifyResult>;
  skip(): Promise<SpotifyResult>;
}

export function spotifyStore(userId: string): SpotifyStore {
  async function authoritativeRow(): Promise<{ enabled: boolean; view: SpotifyView }> {
    const rows = await listModulesForEditing(userId);
    const row = rows.find((r) => r.name === SONGQUEUE_MODULE);
    const enabled = row ? row.is_enabled : false;
    const view = readView(row?.configs);
    view.enabled = enabled;
    return { enabled, view };
  }

  function serializeRedeem(redeem: SpotifyRedeemConfig): Record<string, unknown> {
    return {
      enabled: redeem.enabled,
      rewardId: redeem.rewardId,
      onRedeem: redeem.onRedeem,
      replyMessage: redeem.replyMessage,
      allowOffline: redeem.allowOffline,
      ...(redeem.reward ? { reward: redeem.reward } : {})
    };
  }

  async function read(): Promise<SpotifyView> {
    const { enabled, configs } = await readModuleBlob<unknown>(userId, SONGQUEUE_MODULE);
    const view = readView(configs);
    view.enabled = enabled;
    return view;
  }

  async function grant(): Promise<SpotifyGrant> {
    try {
      const r = await rpc<{ present?: boolean; scopes?: string[]; needs_reconnect?: boolean }>(
        `${SUB.spotifyKey}.status`,
        { user_id: userId },
        3000
      );
      return {
        connected: !!r.present,
        scopes: Array.isArray(r.scopes) ? r.scopes : [],
        needsReconnect: r.needs_reconnect === true
      };
    } catch {
      return { connected: false, scopes: [], needsReconnect: false };
    }
  }

  async function app(): Promise<SpotifyApp> {
    try {
      const r = await rpc<{ present?: boolean; client_id?: string }>(
        `${SUB.spotifyKey}.app.status`,
        { user_id: userId },
        3000
      );
      return { present: !!r.present, clientId: r.client_id ?? '' };
    } catch {
      return { present: false, clientId: '' };
    }
  }

  async function saveApp(clientId: string, clientSecret: string): Promise<SpotifyResult> {
    const r = await rpcReply<{ error?: string }>(
      `${SUB.spotifyKey}.app.set`,
      { user_id: userId, client_id: clientId, client_secret: clientSecret },
      5000
    );
    if (r.error) return { ok: false, error: r.error };
    return { ok: true };
  }

  async function clearApp(): Promise<SpotifyResult> {
    const r = await rpcReply<{ error?: string }>(`${SUB.spotifyKey}.app.clear`, { user_id: userId }, 5000);
    if (r.error) return { ok: false, error: r.error };
    return { ok: true };
  }

  async function setEnabled(enabled: boolean): Promise<SpotifyResult> {
    await patchModule({ userId, name: SONGQUEUE_MODULE, isEnabled: enabled, partial: {} });
    return { ok: true };
  }

  async function enableOnConnect(): Promise<SpotifyResult> {
    const rows = await listModulesForEditing(userId);
    const configs = (rows.find((r) => r.name === SONGQUEUE_MODULE)?.configs ?? {}) as { sr?: unknown };
    const partial = isObject(configs.sr) ? {} : { sr: serializeSr(readSr(undefined)) };
    await patchModule({ userId, name: SONGQUEUE_MODULE, isEnabled: true, partial });
    return { ok: true };
  }

  async function saveSr(sr: SpotifySrConfig): Promise<SpotifyResult> {
    await patchModuleConfig({ userId, name: SONGQUEUE_MODULE, partial: { sr: serializeSr(sr) } });
    return { ok: true };
  }

  async function saveLimits(limits: SpotifyLimits): Promise<SpotifyResult> {
    await patchModuleConfig({
      userId,
      name: SONGQUEUE_MODULE,
      partial: { quotas: limits.quotas, maxDepth: limits.maxDepth ?? 0 }
    });
    return { ok: true };
  }

  async function setRedeemPath(path: { enabled: boolean; allowOffline: boolean }): Promise<SpotifyResult> {
    const cur = await authoritativeRow();
    const redeem = serializeRedeem({ ...cur.view.redeem, ...path });
    await patchModule({ userId, name: SONGQUEUE_MODULE, isEnabled: cur.enabled, partial: { redeem } });
    return { ok: true };
  }

  async function saveDisabledTriggers(raw: string): Promise<SpotifyResult> {
    const normalized = formatDisabledTriggers(parseDisabledTriggers(raw), SONGQUEUE_ALLOWED_TRIGGERS);
    await patchModuleConfig({ userId, name: SONGQUEUE_MODULE, partial: { [DISABLED_TRIGGERS_KEY]: normalized } });
    return { ok: true };
  }

  async function saveReward(draft: RewardDraft): Promise<SpotifyResult> {
    const initial = await authoritativeRow();
    return saveRewardFlow(userId, { draft, prompt: REWARD_PROMPT, existingId: initial.view.redeem.rewardId }, async (reward) => {
      const latest = await authoritativeRow();
      const redeem = serializeRedeem({
        ...latest.view.redeem,
        rewardId: reward.rewardId,
        onRedeem: draft.onRedeem,
        replyMessage: draft.replyMessage,
        reward
      });
      await patchModule({ userId, name: SONGQUEUE_MODULE, isEnabled: latest.enabled, partial: { redeem } });
    });
  }

  async function deleteReward(): Promise<SpotifyResult> {
    const cur = await authoritativeRow();
    if (!cur.view.redeem.rewardId) return { ok: true };
    const remote = await deleteRemoteReward(userId, cur.view.redeem.rewardId);
    if (!remote.ok) return remote;
    await patchModuleConfig({ userId, name: SONGQUEUE_MODULE, partial: { redeem: serializeRedeem(blankSpotifyRedeem()) } });
    return { ok: true };
  }

  async function disconnect(): Promise<SpotifyResult> {
    const r = await rpcReply<{ error?: string }>(`${SUB.spotifyKey}.clear`, { user_id: userId }, 3000);
    if (r.error) return { ok: false, error: r.error };
    return { ok: true };
  }

  async function skip(): Promise<SpotifyResult> {
    const g = await grant();
    if (g.scopes.length > 0 && !g.scopes.includes(PLAYBACK_SCOPE)) return { ok: false, missingSpotifyScope: true };
    const r = await rpcReply<{ error?: string; code?: string }>(
      `${SUB.gossip}.spotify.next`,
      { channel_id: userId },
      8000
    );
    if (!r.error) return { ok: true };
    return { ok: false, missingSpotifyScope: r.code === 'scope', code: r.code ?? 'failed' };
  }

  return {
    read,
    grant,
    app,
    saveApp,
    clearApp,
    setEnabled,
    enableOnConnect,
    saveSr,
    saveLimits,
    saveDisabledTriggers,
    setRedeemPath,
    saveReward,
    deleteReward,
    disconnect,
    skip
  };
}
