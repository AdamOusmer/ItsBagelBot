// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { untrack } from 'svelte';
import { beforeNavigate, invalidateAll } from '$app/navigation';
import { getI18n } from '@bagel/kit/i18n/context';
import { defaultPoweredConfig, poweredPreviewUrl, type PoweredConfig } from '@bagel/kit/overlays';
import { Autosave } from '#lib/autosave.svelte';
import type { OverlaysPageData } from '#lib/wire/overlays';
import { poweredFields } from './powered-form';

type PoweredData = Pick<OverlaysPageData, 'powered' | 'isPremium' | 'previewOrigin'>;

export function createPoweredEditor(data: () => PoweredData) {
  const { t } = getI18n();
  const loadedConfig = (): PoweredConfig => structuredClone(data().powered?.config ?? defaultPoweredConfig());
  let saved = untrack(loadedConfig);
  let config = $state.raw(saved);
  const autosave = new Autosave({
    revision: untrack(() => data().powered?.revision ?? 0),
    onConflict: async () => {
      await invalidateAll();
      syncPowered();
    },
    text: { failed: () => t('overlays.saveFailed'), conflict: () => t('overlays.conflict') }
  });

  const previewSrc = $derived(poweredPreviewUrl(config, data().isPremium === true, data().previewOrigin));

  function syncPowered() {
    saved = loadedConfig();
    config = saved;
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
    get saveState() { return autosave.status.powered ?? 'idle'; },
    change(_: keyof PoweredConfig, next: PoweredConfig) {
      config = next;
      autosave.schedule('powered', { ...poweredFields(next), id: String(data().powered?.id ?? 0) }, undefined, (outcome) => {
        if (outcome === 'saved') saved = next;
        if (outcome === 'failed' && config === next) config = saved;
      });
    },
    flush: () => autosave.flush()
  };
}
