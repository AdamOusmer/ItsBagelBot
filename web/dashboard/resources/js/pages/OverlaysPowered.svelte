<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { untrack } from 'svelte';
  import { beforeNavigate, invalidateAll } from '$app/navigation';
  import { page } from '$app/state';
  import { getI18n } from '@bagel/kit/i18n/context';
  import { defaultPoweredConfig, poweredPreviewUrl, type PoweredConfig } from '@bagel/kit/overlays';
  import type { SaveState } from '@bagel/ui/svelte/SaveStatus.svelte';
  import PageNotice from '#lib/components/shared/PageNotice.svelte';
  import { Autosave } from '#lib/autosave.svelte';
  import { poweredFields } from '#lib/routes/overlays/powered-form';
  import PoweredControls from '#lib/routes/overlays/PoweredControls.svelte';
  import PoweredPreview from '#lib/routes/overlays/PoweredPreview.svelte';
  import StudioFrame from '#lib/routes/overlays/StudioFrame.svelte';
  import SystemLink from '#lib/routes/overlays/SystemLink.svelte';
  import type { OverlaysPoweredPageData } from '#lib/wire/overlays';

  let data: OverlaysPoweredPageData = $props();
  const { t } = getI18n();

  const loadedConfig = (): PoweredConfig => structuredClone(data.powered?.config ?? defaultPoweredConfig());

  let config = $state(untrack(loadedConfig));

  const autosave = new Autosave({
    revision: untrack(() => data.powered?.revision ?? 0),
    onConflict: async () => {
      await invalidateAll();
      syncPowered();
    },
    text: { failed: () => t('overlays.saveFailed'), conflict: () => t('overlays.conflict') }
  });

  const previewSrc = $derived(poweredPreviewUrl(config, data.isPremium === true, data.previewOrigin));
  const SAVE_PRIORITY: SaveState[] = ['error', 'saving', 'saved'];
  const saveState = $derived(SAVE_PRIORITY.find((state) => Object.values(autosave.status).includes(state)) ?? 'idle');

  function syncPowered() {
    config = loadedConfig();
    autosave.reset(data.powered?.revision ?? 0);
  }

  $effect(() => {
    void data.powered;
    untrack(syncPowered);
  });

  function change(key: keyof PoweredConfig, next: PoweredConfig) {
    config = next;
    autosave.schedule(key, { ...poweredFields(next), id: String(data.powered?.id ?? 0) });
  }

  beforeNavigate(() => void autosave.flush());
</script>

<svelte:head><title>{t('overlays.poweredTitle')}</title></svelte:head>

<StudioFrame page titleId="powered-title" title={t('overlays.poweredTitle')} intro={t('overlays.poweredIntro')} {saveState}>
  {#if data.powered}
    <div class="studio-grid">
      <div class="studio-main">
        <PoweredPreview src={previewSrc} />
      </div>
      <div class="studio-side">
        <PoweredControls {config} onChange={change} />
        <SystemLink id={data.powered.id} initial={page.state?.poweredLink ?? ''} />
      </div>
    </div>
  {:else}
    <PageNotice tone="warning">{t('overlays.unavailable')}</PageNotice>
  {/if}
</StudioFrame>

<style>
  .studio-grid {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: var(--bb-space-4);
  }
  .studio-main {
    display: flex;
    flex-direction: column;
    gap: var(--bb-space-4);
    min-inline-size: 0;
  }
  .studio-side { display: grid; gap: var(--bb-space-4); align-content: start; }
  @media (min-width: 1024px) {
    .studio-grid {
      flex: 1;
      min-block-size: 0;
      grid-template-columns: minmax(0, 2fr) minmax(20rem, 1fr);
    }
    .studio-main { min-block-size: 0; }
    .studio-main > :global(.scene) { flex: 1; min-block-size: 0; }
  }
</style>
