<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { untrack } from 'svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import IconButton from '@bagel/ui/svelte/IconButton.svelte';
  import SegmentedControl from '@bagel/ui/svelte/SegmentedControl.svelte';
  import { studioPreviewUrl, type StudioConfig } from './links';
  import PreviewStage from './PreviewStage.svelte';

  let { page, stylesOpen, config, previewOrigin, premium, comparing, label }: {
    page: boolean;
    stylesOpen: boolean;
    config: StudioConfig;
    previewOrigin: string;
    premium: boolean;
    comparing: boolean;
    label: string;
  } = $props();

  const { t } = getI18n();
  const options = $derived((['dark', 'bright', 'stream'] as const).map(value => ({
    value, label: t(`overlays.studio.${value}`)
  })));
  let backdrop = $state('dark');
  let safe = $state(false);
  let tier = $derived(premium);
  let replay = $state(0);
  let playing = $state(true);
  let empty = $state(false);
  let loaded = $state('');
  let frame = $state<HTMLIFrameElement>();
  const initial = untrack(() => studioPreviewUrl(config, previewOrigin, premium));
  const powered = $derived('directions' in config);
  const url = $derived(powered ? studioPreviewUrl(config, previewOrigin, tier) : initial + '&controls=1');
  function send(data: object) {
    frame?.contentWindow?.postMessage(data, new URL(url).origin);
  }

  function transport(step: number) {
    if (step) empty = false;
    send({ type: 'songs-transport', step, playing, empty });
  }

  $effect(() => {
    if (powered || loaded !== url) return;
    send({ type: 'songs-config', songs: $state.snapshot(config) });
  });
</script>

<PreviewStage {page} {stylesOpen} {comparing} wide={config.style === 'stripwide'} {backdrop} {safe}>
  {#key replay}
    <iframe bind:this={frame} class="frame" onload={() => loaded = url} title={label} src={url}
      referrerpolicy="no-referrer" sandbox="allow-scripts allow-same-origin" tabindex="-1"></iframe>
  {/key}
</PreviewStage>
<div class="dock" class:floating={page}>
  <SegmentedControl class="bb-tabs--plain" {options} value={backdrop} label={t('overlays.songBackground')}
    onValueChange={value => backdrop = value} />
  <div class="transport">
    {#if powered}
      <Button variant="ghost" size="sm" onclick={() => replay++}><Icon name="play" size={14} />{t('overlays.studio.replay')}</Button>
      <Button variant="ghost" size="sm" pressed={tier} onclick={() => tier = !tier}>{t('overlays.studio.premium')}</Button>
    {:else}
      <IconButton tooltip size="sm" disabled={!loaded} label={t('overlays.studio.previous')} onclick={() => transport(-1)}>
        <Icon name="arrowLeft" size={15} />
      </IconButton>
      <IconButton tooltip size="sm" disabled={!loaded || empty} label={t(playing ? 'overlays.studio.pause' : 'overlays.studio.resume')}
        onclick={() => { playing = !playing; transport(0); }}>
        <Icon name={playing ? 'stop' : 'play'} size={14} />
      </IconButton>
      <IconButton tooltip size="sm" disabled={!loaded} label={t('overlays.studio.next')} onclick={() => transport(1)}>
        <Icon name="arrowLeft" size={15} style="transform: rotate(180deg)" />
      </IconButton>
      <Button variant="ghost" size="sm" disabled={!loaded} pressed={empty}
        onclick={() => { empty = !empty; transport(0); }}>{t('overlays.studio.empty')}</Button>
    {/if}
  </div>
  <Button variant="secondary" size="sm" pressed={safe} onclick={() => safe = !safe}>{t('overlays.studio.safe')}</Button>
</div>

<style>
  .frame { position: absolute; inset: 0; inline-size: 100%; block-size: 100%; border: 0; color-scheme: light; pointer-events: none; }
  .dock, .transport { display: flex; align-items: center; justify-content: center; flex-wrap: wrap; gap: var(--bb-space-1); }
  .floating {
    position: absolute;
    left: 50%;
    bottom: max(16px, env(safe-area-inset-bottom));
    transform: translateX(-50%);
    z-index: 6;
    width: max-content;
    max-width: calc(100% - 32px);
    padding: 6px;
    border-radius: var(--bb-radius-md);
    background: var(--bb-bg-1);
    box-shadow: var(--bb-depth-3);
  }
  .dock { gap: var(--bb-space-2); }
  .transport { padding-inline: 8px; border-inline: 1px solid var(--bb-border); }
</style>
