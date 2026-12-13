<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { untrack } from 'svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import Card from '@bagel/ui/svelte/Card.svelte';
  import PreviewStage from './PreviewStage.svelte';

  let { src }: { src: string } = $props();

  const { t } = getI18n();
  let width = $state(0);
  let loadedSrc = $state('');
  const ready = $derived(width > 0 && loadedSrc === src);
  let frame = $state<HTMLIFrameElement>();

  $effect(() => {
    const el = frame;
    if (!el) return;
    const loaded = () => (loadedSrc = el.getAttribute('src') ?? '');
    el.addEventListener('load', loaded);
    el.src = untrack(() => src);
    return () => el.removeEventListener('load', loaded);
  });
</script>

<Card as="section" class="scene" aria-labelledby="powered-preview">
  <PreviewStage id="powered-preview" label={t('overlays.previewFrame')} bind:width>
    <iframe bind:this={frame} class="frame" class:ready title={t('overlays.previewFrame')}
      {src} loading="lazy" referrerpolicy="no-referrer"
      sandbox="allow-scripts allow-same-origin" tabindex="-1"></iframe>
  </PreviewStage>
</Card>

<style>
  @media (min-width: 1024px) {
    :global(.scene) { container-type: size; }
  }
  .frame {
    position: absolute;
    inset-block-start: 0;
    inset-inline-start: 0;
    inline-size: 100%;
    block-size: 100%;
    border: 0;
    color-scheme: light;
    pointer-events: none;
    opacity: 0;
  }
  .frame.ready { opacity: 1; }
  @media (prefers-reduced-motion: no-preference) {
    .frame { transition: opacity var(--bb-dur-base) var(--bb-ease-out-expo); }
  }
</style>
