// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { createContext } from 'svelte';
import { poweredPreviewUrl, songsPreviewUrl, type PoweredConfig, type SongsConfig } from '@bagel/kit/overlays';
import type { SvelteMap } from 'svelte/reactivity';

export const [getOverlayLinks, setOverlayLinks] = createContext<() => SvelteMap<number, string> | null>();

export type StudioConfig = PoweredConfig | SongsConfig;
type OverlayDraft = { id: number; revision: number; config: StudioConfig };
export const [getOverlayDraft, setOverlayDraft] = createContext<{ current?: OverlayDraft }>();

export function matchingDraft(draft: OverlayDraft | undefined, target: { id: number; revision: number }) {
  if (draft?.id === target.id && draft.revision === target.revision) return draft.config;
}

export function studioPreviewUrl(config: StudioConfig, origin: string, premium: boolean, catalog = false) {
  const url = 'directions' in config
    ? poweredPreviewUrl(config, premium, origin)
    : songsPreviewUrl(config, origin) + '&studio=1';
  return catalog ? url + '&catalog=1' : url;
}
