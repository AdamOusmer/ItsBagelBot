// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { createContext } from 'svelte';
import type { SvelteMap } from 'svelte/reactivity';

export const [getOverlayLinks, setOverlayLinks] = createContext<() => SvelteMap<number, string> | null>();
