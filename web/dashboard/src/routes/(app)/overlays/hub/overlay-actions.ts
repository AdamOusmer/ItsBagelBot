// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { fail, redirect, type RequestEvent } from '@sveltejs/kit';
import { env } from '@bagel/kit/server/env';
import { translate, type Locale } from '@bagel/kit/i18n';
import { bestEffort } from '@bagel/kit/server/best-effort';
import { RpcError } from '@bagel/kit/server/nats';
import {
  MAX_EVERY_MINUTES, MAX_SHOW_SECONDS, MIN_EVERY_MINUTES, MIN_SHOW_SECONDS, POWERED_ORIGIN,
  type PoweredConfig, type PoweredConfigError, type SongsConfig, type SongsConfigError
} from '@bagel/kit/overlays';
import { hasOwnerAccess } from '#lib/server/owner';
import { auditDashboardImpersonation } from '#lib/server/services/audit';
import { OVERLAY_TEMPLATES } from '@bagel/kit/overlay-document';
import { overlayAddTemplate, overlayGet, overlayList, overlayRotate, overlaySave } from '#lib/server/services/overlays';
import type { OverlaySave, OverlayView, SystemSettings } from '#lib/server/services/overlays';
import type { Session } from '#lib/server/session';
import { parsePoweredSave } from '../powered-form';
import { parseSongsSave } from '../songs-form';

const HUB = '/overlays/hub';

const LIMITS = { everyMin: MIN_EVERY_MINUTES, everyMax: MAX_EVERY_MINUTES, showMin: MIN_SHOW_SECONDS, showMax: MAX_SHOW_SECONDS };

export const previewOrigin = env.OVERLAY_ORIGIN ?? POWERED_ORIGIN;

type ParsedSave =
  | { error: PoweredConfigError | SongsConfigError }
  | { error: null; id: number; revision: number; config: PoweredConfig | SongsConfig };

type SystemSave = { audit: string; field: 'config' | 'songs'; parse: (fields: FormData) => ParsedSave };

export const POWERED_SAVE: SystemSave = { audit: 'overlays:powered_save', field: 'config', parse: parsePoweredSave };
export const SONGS_SAVE: SystemSave = { audit: 'overlays:songs_save', field: 'songs', parse: parseSongsSave };

export async function saveSystemOverlay({ locals: { session, locale }, request }: RequestEvent, { audit, field, parse }: SystemSave) {
  const refused = ownerRefusal(session, locale, 'error');
  if (refused || !session) return refused;

  const save = parse(await request.formData());
  if (save.error !== null) return fail(400, { error: translate(locale, save.error, LIMITS) });
  try {
    const view = await overlaySave(session, { id: save.id, revision: save.revision, [field]: save.config } as OverlaySave);
    auditDashboardImpersonation(session, audit);
    return { ok: true, rev: view.revision };
  } catch (err) {
    return saveRefused(err, locale);
  }
}

export async function systemSettings(session: Session, overlays: OverlayView[] | null, template: string) {
  const id = overlays?.find((overlay) => overlay.template === template)?.id;
  return id ? bestEffort(overlayGet(session, id), null) : null;
}

export function systemLoad<K extends 'powered' | 'songs'>(key: K, template: string, path: string) {
  return async ({ locals: { session } }: RequestEvent) => {
    if (!session) throw redirect(302, `/login?next=${encodeURIComponent(path)}`);
    if (!hasOwnerAccess(session)) throw redirect(302, HUB);
    const overlays = await bestEffort(overlayList(session), null);
    if (overlays && !overlays.some((overlay) => overlay.template === template)) throw redirect(302, HUB);
    return { previewOrigin, [key]: await systemSettings(session, overlays, template) } as { previewOrigin: string } & Record<K, SystemSettings | null>;
  };
}

export function ownerRefusal(session: Session | null, locale: Locale, key: 'error' | 'listError') {
  if (!session) return fail(401, { [key]: translate(locale, 'serverErrors.notSignedIn') });
  if (!hasOwnerAccess(session)) return fail(403, { [key]: translate(locale, 'serverErrors.ownerOnly') });
  return null;
}

export function saveRefused(err: unknown, locale: Locale) {
  const code = err instanceof RpcError ? err.code : '';
  if (code === 'conflict') return fail(409, { conflict: true });
  if (code === 'invalid') return fail(400, { error: translate(locale, 'overlays.saveInvalid') });
  return fail(503, { error: translate(locale, 'overlays.saveFailed') });
}

export const refId = (fields: FormData) => Number(fields.get('id')) || 0;

export async function linkAction(session: Session, locale: Locale, run: () => Promise<OverlayView>, audit: string) {
  try {
    const { id, url, revision } = await run();
    auditDashboardImpersonation(session, audit);
    return { id, url, revision };
  } catch {
    return fail(503, { listError: translate(locale, 'overlays.listFailed') });
  }
}

export async function addTemplateOverlay({ locals: { session, locale }, request, setHeaders }: RequestEvent) {
  const refused = ownerRefusal(session, locale, 'listError');
  if (refused || !session) return refused;

  const template = String((await request.formData()).get('template') ?? '');
  if (!(OVERLAY_TEMPLATES as readonly string[]).includes(template)) {
    return fail(400, { listError: translate(locale, 'overlays.listFailed') });
  }
  setHeaders({ 'cache-control': 'no-store' });
  return linkAction(session, locale, () => overlayAddTemplate(session, template), 'overlays:add_template');
}

export async function rotateOverlay({ locals: { session, locale }, request, setHeaders }: RequestEvent) {
  const refused = ownerRefusal(session, locale, 'listError');
  if (refused || !session) return refused;

  setHeaders({ 'cache-control': 'no-store' });
  const id = refId(await request.formData());
  return linkAction(session, locale, () => overlayRotate(session, id), 'overlays:rotate');
}
