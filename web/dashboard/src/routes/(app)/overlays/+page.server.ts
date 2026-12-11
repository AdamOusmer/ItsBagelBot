// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { fail, redirect } from '@sveltejs/kit';
import { translate } from '@bagel/kit/i18n';
import { bestEffort } from '@bagel/kit/server/best-effort';
import { hasOwnerAccess } from '#lib/server/owner';
import { auditDashboardImpersonation } from '#lib/server/services/audit';
import { overlayDelete, overlayList } from '#lib/server/services/overlays';
import {
  addTemplateOverlay, ownerRefusal, POWERED_SAVE, previewOrigin, refId, rotateOverlay, saveSystemOverlay, SONGS_SAVE, systemSettings
} from './hub/overlay-actions';
import type { Actions, PageServerLoad } from './$types';

const liveLoad = (async ({ locals: { session } }) => {
  if (!session) throw redirect(302, '/login?next=%2Foverlays');
  if (!hasOwnerAccess(session)) return { readOnly: true, previewOrigin, overlays: null, powered: null, songs: null };
  const overlays = await bestEffort(overlayList(session), null);
  return {
    readOnly: false,
    previewOrigin,
    overlays,
    powered: await systemSettings(session, overlays, 'powered'),
    songs: await systemSettings(session, overlays, 'songqueue')
  };
}) satisfies PageServerLoad;

export const load: PageServerLoad = async (event) => {
  if ((await event.parent()).isAlpha) throw redirect(302, '/overlays/hub');
  return liveLoad(event);
};

export const actions = {
  save: (event) => saveSystemOverlay(event, POWERED_SAVE),
  savesongs: (event) => saveSystemOverlay(event, SONGS_SAVE),
  add: addTemplateOverlay,
  rotate: rotateOverlay,
  delete: async ({ locals: { session, locale }, request }) => {
    const refused = ownerRefusal(session, locale, 'listError');
    if (refused || !session) return refused;

    try {
      await overlayDelete(session, refId(await request.formData()));
      auditDashboardImpersonation(session, 'overlays:delete');
      return { deleted: true };
    } catch {
      return fail(503, { listError: translate(locale, 'overlays.listFailed') });
    }
  }
} satisfies Actions;
