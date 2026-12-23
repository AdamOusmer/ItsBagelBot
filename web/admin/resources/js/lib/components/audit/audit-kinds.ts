// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { MessageKey } from '@bagel/kit';
import type { AuditEntry } from '#lib/wire/audit';

export const AUDIT_KINDS = ['users', 'staff', 'system', 'outreach', 'config', 'other'] as const;

export type AuditKind = (typeof AUDIT_KINDS)[number];
export type AuditFilter = AuditKind | 'all';

export const KIND_LABEL = {
  all: 'admin.audit.kindAll',
  users: 'admin.audit.kindUsers',
  staff: 'admin.audit.kindStaff',
  system: 'admin.audit.kindSystem',
  outreach: 'admin.audit.kindOutreach',
  config: 'admin.audit.kindConfig',
  other: 'admin.audit.kindOther'
} as const satisfies Record<AuditFilter, string>;

type ActionName<K> = K extends `admin.auditAction.${infer Name}` ? Name : never;
export type AuditAction = ActionName<MessageKey>;

const ACTIONS: Record<AuditAction, AuditKind> = {
  ban: 'users',
  unban: 'users',
  delete: 'users',
  reset: 'users',
  clear_token: 'users',
  set_active: 'users',
  set_status: 'users',
  set_creator_code: 'users',
  set_test_account: 'users',
  set_alpha: 'users',
  voice_usage_set: 'users',
  impersonate: 'users',
  restart: 'users',
  staff_upsert: 'staff',
  staff_remove: 'staff',
  shard_scale: 'system',
  shard_autoscale: 'system',
  lane_alias: 'system',
  lane_durable: 'system',
  lane_delete: 'system',
  trial_add: 'system',
  trial_remove: 'system',
  trial_set_enabled: 'system',
  deploy_start: 'system',
  deploy_rollback: 'system',
  deploy_cancel: 'system',
  deploy_resume: 'system',
  deploy_approve: 'system',
  flux_sync: 'system',
  flux_pause: 'system',
  flux_resume: 'system',
  flux_pin: 'system',
  flux_unpin: 'system',
  db_credential_rotate: 'config',
  db_credential_set: 'config',
  db_credential_revoke: 'config',
  bot_counter_create: 'config',
  bot_counter_set: 'config',
  bot_counter_delete: 'config',
  giveaway_create: 'outreach',
  giveaway_freeze: 'outreach',
  giveaway_draw: 'outreach',
  giveaway_exclude: 'outreach',
  giveaway_include: 'outreach',
  giveaway_retry: 'outreach',
  campaign_create: 'outreach',
  campaign_save: 'outreach',
  campaign_test: 'outreach',
  campaign_approve: 'outreach',
  campaign_pause: 'outreach',
  campaign_resume: 'outreach',
  send_notification: 'outreach',
  delete_notification: 'outreach'
};

function isKnown(action: string): action is AuditAction {
  return Object.hasOwn(ACTIONS, action);
}

export function auditKind(action: string): AuditKind {
  return isKnown(action) ? ACTIONS[action] : 'other';
}

function spelledOut(action: string): string {
  const words = action.replaceAll('_', ' ');
  return words.charAt(0).toUpperCase() + words.slice(1);
}

export function auditActionLabel(action: string, t: (key: MessageKey) => string): string {
  return isKnown(action) ? t(`admin.auditAction.${action}`) : spelledOut(action);
}

export function auditKindCounts(entries: readonly AuditEntry[]): Map<AuditKind, number> {
  const counts = new Map<AuditKind, number>();
  for (const entry of entries) {
    const kind = auditKind(entry.action);
    counts.set(kind, (counts.get(kind) ?? 0) + 1);
  }
  return counts;
}
