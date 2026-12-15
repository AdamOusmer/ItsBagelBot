<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { untrack, type Snippet } from 'svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import IconButton from '@bagel/ui/svelte/IconButton.svelte';
  import SegmentedControl from '@bagel/ui/svelte/SegmentedControl.svelte';
  import { studioPreviewUrl, type StudioConfig } from './links';
  import PreviewStage from './PreviewStage.svelte';

  let { tools, page, stylesOpen, config, previewOrigin, premium, comparing, label }: {
    tools?: Snippet;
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
  let tier = $derived(premium);
  let replay = $state(0);
  let playing = $state(true);
  let loaded = $state('');
  let frame = $state<HTMLIFrameElement>();
  const initial = untrack(() => studioPreviewUrl(config, previewOrigin, premium));
  const powered = $derived('directions' in config);
  const url = $derived(powered ? studioPreviewUrl(config, previewOrigin, tier) : initial + '&controls=1');
  function send(data: object) {
    frame?.contentWindow?.postMessage(data, new URL(url).origin);
  }

  function transport(step: number) {
    send({ type: 'songs-transport', step, playing });
  }

  $effect(() => {
    if (powered || loaded !== url) return;
    send({ type: 'songs-config', songs: $state.snapshot(config) });
  });
</script>

<PreviewStage {page} {stylesOpen} {comparing} wide={config.style === 'stripwide'} {backdrop}>
  {#key replay}
    <iframe bind:this={frame} class="frame" onload={() => loaded = url} title={label} src={url}
      referrerpolicy="no-referrer" sandbox="allow-scripts allow-same-origin" tabindex="-1"></iframe>
  {/key}
</PreviewStage>
<div class="dock" class:floating={page} class:has-left={stylesOpen}>
  {#if tools}
    <div class="editor-tools">{@render tools()}</div>
  {/if}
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
      <IconButton tooltip size="sm" disabled={!loaded} label={t(playing ? 'overlays.studio.pause' : 'overlays.studio.resume')}
        onclick={() => { playing = !playing; transport(0); }}>
        <Icon name={playing ? 'stop' : 'play'} size={14} />
      </IconButton>
      <IconButton tooltip size="sm" disabled={!loaded} label={t('overlays.studio.next')} onclick={() => transport(1)}>
        <Icon name="arrowLeft" size={15} style="transform: rotate(180deg)" />
      </IconButton>
    {/if}
  </div>
</div>

<style>
  .frame { position: absolute; inset: 0; inline-size: 100%; block-size: 100%; border: 0; border-radius: inherit; color-scheme: light; pointer-events: none; }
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
  .editor-tools {
    display: grid;
    grid-template-columns: minmax(6rem, 1fr) minmax(9rem, 1.35fr);
    gap: var(--bb-space-2);
    --btn-min-h: 44px;
    --btn-pad: 0 10px;
    --btn-w: 100%;
  }
  @media (max-width: 760px) {
    .floating { width: min(100% - 24px, 480px); padding: 8px; }
    .editor-tools { width: 100%; }
  }
  @media (max-width: 530px) {
    .transport { padding-inline: 0; border: none; }
  }
  @media (min-width: 1280px) {
    .floating {
      inset-inline: 24px calc(var(--editor-panel-right) + 32px);
      margin-inline: auto;
      max-width: none;
      width: auto;
      transform: none;
      box-shadow: none;
      background: transparent;
      transition: inset-inline-start var(--bb-dur-base) var(--bb-ease-out-expo);
    }
    .floating.has-left { inset-inline-start: calc(var(--editor-panel-left) + 24px); }
  }
  .dock { gap: var(--bb-space-2); }
  @media (min-width: 531px) { .transport { padding-inline: 8px; border-inline-start: 1px solid var(--bb-border); } }
  @media (prefers-reduced-motion: reduce) { .floating { transition: none; } }
</style>
