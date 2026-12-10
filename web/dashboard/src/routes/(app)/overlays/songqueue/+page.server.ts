// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { alphaActions, alphaOnly } from '#lib/server/alpha';
import { rotateOverlay, saveSystemOverlay, SONGS_SAVE, systemLoad } from '../hub/overlay-actions';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = alphaOnly(systemLoad('songs', 'songqueue', '/overlays/songqueue'));

export const actions = alphaActions({
  savesongs: (event) => saveSystemOverlay(event, SONGS_SAVE),
  rotate: rotateOverlay
} satisfies Actions);
