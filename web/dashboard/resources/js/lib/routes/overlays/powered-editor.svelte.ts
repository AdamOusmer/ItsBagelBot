// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { untrack } from 'svelte';
import { beforeNavigate, invalidateAll } from '$app/navigation';
import { getI18n } from '@bagel/kit/i18n/context';
import { defaultPoweredConfig, poweredPreviewUrl, type PoweredConfig } from '@bagel/kit/overlays';
import type { SaveState } from '@bagel/ui/svelte/SaveStatus.svelte';
import { Autosave } from '#lib/autosave.svelte';
import type { OverlaysPageData } from '#lib/wire/overlays';
import { poweredFields } from './powered-form';

type PoweredData = Pick<OverlaysPageData, 'powered' | 'isPremium' | 'previewOrigin'>;
const SAVE_PRIORITY: SaveState[] = ['error', 'saving', 'saved'];

export function createPoweredEditor(data: () => PoweredData) {
  const { t } = getI18n();
  const loadedConfig = (): PoweredConfig => structuredClone(data().powered?.config ?? defaultPoweredConfig());
  let config = $state(untrack(loadedConfig));
  const autosave = new Autosave({
    revision: untrack(() => data().powered?.revision ?? 0),
    onConflict: async () => {
      await invalidateAll();
      syncPowered();
    },
    text: { failed: () => t('overlays.saveFailed'), conflict: () => t('overlays.conflict') }
  });

  const previewSrc = $derived(poweredPreviewUrl(config, data().isPremium === true, data().previewOrigin));
  const saveState = $derived.by(() => {
    const states = Object.values(autosave.status);
    return SAVE_PRIORITY.find((state) => states.includes(state)) ?? 'idle';
  });

  function syncPowered() {
    config = loadedConfig();
    autosave.reset(data().powered?.revision ?? 0);
  }

  $effect(() => {
    void data().powered;
    untrack(syncPowered);
  });

  beforeNavigate(() => void autosave.flush());

  return {
    get config() { return config; },
    get previewSrc() { return previewSrc; },
    get saveState() { return saveState; },
    change(_: keyof PoweredConfig, next: PoweredConfig) {
      config = next;
      autosave.schedule('powered', { ...poweredFields(next), id: String(data().powered?.id ?? 0) });
    },
    flush: () => autosave.flush()
  };
}
