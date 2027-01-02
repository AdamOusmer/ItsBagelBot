// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { ImportDiagnostic, Perm } from './types';
import { slugifyName } from '../engine/fetch-tokens';
import { FETCH_NAME_MAX } from '../engine/fetch-validate';

export const CODE = {
  manifestEmpty: 'manifest_empty',
  unsupportedSource: 'unsupported_source',
  credentialRequired: 'credential_required',
  fileRequired: 'file_required',
  fileDecodeFailed: 'file_decode_failed',
  fileTooLarge: 'file_too_large',
  fetchFailed: 'fetch_failed',
  parseFailed: 'parse_failed',
  collisionLookupFailed: 'collision_lookup_failed',
  nameInvalid: 'command_name_invalid',
  aliasInvalid: 'command_alias_invalid',
  responseInvalid: 'command_response_invalid',
  responseTruncated: 'command_response_truncated',
  responseLineDropped: 'command_response_line_dropped',
  permissionUnmapped: 'command_permission_unmapped',
  cooldownClamped: 'command_cooldown_clamped',
  variableUnmapped: 'command_variable_unmapped',
  intervalClamped: 'timer_interval_clamped',
  timerGateInvalid: 'timer_gate_invalid',
  timerGateClamped: 'timer_gate_clamped',
  timerMessageEmpty: 'timer_message_empty',
  triggerInvalid: 'trigger_invalid',
  quoteTextInvalid: 'quote_text_invalid',
  quoteDateInvalid: 'quote_date_invalid',
  moduleReadFailed: 'module_read_failed',
  writeFailed: 'write_failed',
  commandTooMany: 'command_too_many',
  timerTooMany: 'timer_too_many',
  triggerTooMany: 'trigger_too_many',
  quoteTooMany: 'quote_too_many'
} as const;

const MAX_COOLDOWN_SECONDS = 86400;

export function normalizeName(name: string): string {
  return name.trim().replace(/^!/, '').trim().toLowerCase();
}

export function clampCooldown(seconds: number): number {
  if (seconds <= 0) return 0;
  if (seconds > MAX_COOLDOWN_SECONDS) return MAX_COOLDOWN_SECONDS;
  return seconds;
}

const PERMISSION_ALIASES: Record<string, Perm> = {
  everyone: 'everyone',
  viewer: 'everyone',
  viewers: 'everyone',
  user: 'everyone',
  regular: 'everyone',
  regulars: 'everyone',
  follower: 'everyone',
  followers: 'everyone',
  subscriber: 'sub',
  subscribers: 'sub',
  sub: 'sub',
  subs: 'sub',
  vip: 'vip',
  vips: 'vip',
  twitch_vip: 'vip',
  moderator: 'mod',
  moderators: 'mod',
  mod: 'mod',
  mods: 'mod',
  lead_mod: 'lead_mod',
  broadcaster: 'broadcaster',
  streamer: 'broadcaster',
  owner: 'broadcaster'
};

export function mapPermission(raw: string): { perm: Perm; recognized: boolean } {
  const label = raw.trim().toLowerCase();
  if (label === '') return { perm: 'everyone', recognized: true };
  const mapped = PERMISSION_ALIASES[label];
  if (mapped) return { perm: mapped, recognized: true };
  return { perm: 'everyone', recognized: false };
}

const MAX_FETCH_SLUG_SUFFIX = 5;

export type FetchSlugSource = 'se' | 'moobot' | 'nightbot' | 'fossabot' | 'wizebot' | 'slcb';

export function fetchDefSlug(source: FetchSlugSource, commandName: string): string {
  const budget = FETCH_NAME_MAX - source.length - 1 - MAX_FETCH_SLUG_SUFFIX;
  return `${source}_${slugifyName(slugifyName(commandName).slice(0, budget))}`;
}

export function warnDiag(itemIndex: ImportDiagnostic['item_index'], code: ImportDiagnostic['code'], message: ImportDiagnostic['message']): ImportDiagnostic {
  return { severity: 'warn', item_index: itemIndex, code, message };
}
