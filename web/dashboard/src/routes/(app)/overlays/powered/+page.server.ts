// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { alphaActions, alphaOnly } from '#lib/server/alpha';
import { POWERED_SAVE, rotateOverlay, saveSystemOverlay, systemLoad } from '../hub/overlay-actions';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = alphaOnly(systemLoad('powered', 'powered', '/overlays/powered'));

export const actions = alphaActions({
  save: (event) => saveSystemOverlay(event, POWERED_SAVE),
  rotate: rotateOverlay
} satisfies Actions);
