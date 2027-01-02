// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { MessageKey } from '@bagel/kit';
import { createContext, type Snippet } from 'svelte';
import { poweredPreviewUrl, songsPreviewUrl, type PoweredConfig, type SongsConfig } from '@bagel/kit/overlays';
import type { mcsrConfig } from './mcsr';
import type { OverlayView } from '#lib/wire/overlays';
import type { SvelteMap, SvelteSet } from 'svelte/reactivity';

export const [getOverlayLinks, setOverlayLinks] = createContext<() => SvelteMap<number, string> | null>();

export const [getStudioActions, setStudioActions] = createContext<{ current?: Snippet; rotationLocks: SvelteSet<number> }>();

export type StudioConfig = PoweredConfig | SongsConfig | ReturnType<typeof mcsrConfig>;
type OverlayDraft = { id: number; revision: number; config: StudioConfig };
export const [getOverlayDraft, setOverlayDraft] = createContext<{ current?: OverlayDraft; createdId?: number }>();

export function matchingDraft(draft: OverlayDraft | undefined, target: { id: number; revision: number }) {
  if (draft?.id === target.id && draft.revision === target.revision) return draft.config;
}

export type PreviewConfig = StudioConfig | NonNullable<OverlayView['widget']>;

export function studioPreviewUrl(config: PreviewConfig, origin: string, premium: boolean) {
  if ('kind' in config) return origin + '/o?' + new URLSearchParams({ preview: config.kind, settings: JSON.stringify(config.settings) });
  return 'directions' in config
    ? poweredPreviewUrl(config, premium, origin)
    : songsPreviewUrl(config, origin) + '&studio=1';
}

export function overlayDestinations(t: (key: MessageKey) => string) {
  return [
    { href: '/overlays/hub', label: t('overlays.yours') },
    { href: '/overlays/browse', label: t('overlays.songBrowse') }
  ];
}

const editorPaths: Record<OverlayView['template'], string> = {
  powered: '/overlays/powered',
  mcsr: '/overlays/mcsr',
  pet: '/overlays/pet',
  songqueue: '/overlays/songqueue'
};

export const studioPaths = Object.values(editorPaths);

export function editorUrl(template: OverlayView['template'], id: number) {
  return editorPaths[template] + '?id=' + id;
}
