// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { createContext } from 'svelte';
import type { SongsConfig } from '@bagel/kit/overlays';
import type { SvelteMap } from 'svelte/reactivity';

export const [getOverlayLinks, setOverlayLinks] = createContext<() => SvelteMap<number, string> | null>();

type SongDraft = { id: number; revision: number; config: SongsConfig };
export const [getSongDraft, setSongDraft] = createContext<{ current?: SongDraft }>();
