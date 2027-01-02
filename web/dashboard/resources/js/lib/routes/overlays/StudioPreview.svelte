<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { untrack, type Snippet } from 'svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import Select from '@bagel/ui/svelte/Select.svelte';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import IconButton from '@bagel/ui/svelte/IconButton.svelte';
  import SegmentedControl from '@bagel/ui/svelte/SegmentedControl.svelte';
  import { studioPreviewUrl, type PreviewConfig } from './links';
  import PetActs from './PetActs.svelte';
  import PreviewStage from './PreviewStage.svelte';

  let { tools, page, config, previewOrigin, premium, comparing, label }: {
    tools?: Snippet;
    page: boolean;
    config: PreviewConfig;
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
  const storedTier = $derived(premium);
  let tier = $derived(storedTier);
  let replay = $state(0);
  let playing = $state(true);
  let loaded = $state('');
  let frame = $state<HTMLIFrameElement>();
  const ranks = ['Coal', 'Iron', 'Gold', 'Emerald', 'Diamond', 'Netherite'].map(label => ({ label, value: label }));
  let rank = $state('Diamond');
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
    if ('kind' in config) send({ type: `${config.kind}-config`, settings: $state.snapshot(config.settings) });
    else send({ type: 'songs-config', songs: $state.snapshot(config) });
  });
</script>

<PreviewStage {page} {comparing} wide={'style' in config && config.style === 'stripwide'} {backdrop}>
  {#key replay}
    <iframe bind:this={frame} class="frame" onload={() => loaded = url} title={label} src={url}
      referrerpolicy="no-referrer" sandbox="allow-scripts allow-same-origin" tabindex="-1"></iframe>
  {/key}
</PreviewStage>
<div class="dock" class:floating={page}>
  {#if tools}
    <div class="editor-tools">{@render tools()}</div>
  {/if}
  <SegmentedControl plain {options} value={backdrop} label={t('overlays.songBackground')}
    onValueChange={value => backdrop = value} />
  <div class="transport">
    {#if 'kind' in config && config.kind === 'mcsr'}
      <Select label={t('overlays.mcsr.rank')} options={ranks} value={rank} disabled={!loaded} onchange={event => {
        rank = event.currentTarget.value;
        if ('kind' in config) send({ type: 'mcsr-config', rank, settings: $state.snapshot(config.settings) });
      }} />
      {#each ['win', 'loss'] as result}
        <Button variant="secondary" size="sm" disabled={!loaded} onclick={() => {
          if ('kind' in config) send({ type: 'mcsr-config', result, settings: $state.snapshot(config.settings) });
        }}><bb-fit>{t('overlays.mcsr.' + result)}</bb-fit></Button>
      {/each}
    {:else if powered}
      <Button variant="ghost" size="sm" onclick={() => replay++}><Icon name="play" size={14} />{t('overlays.studio.replay')}</Button>
      <Button variant="ghost" size="sm" pressed={tier} onclick={() => tier = !tier}>{t('overlays.studio.premium')}</Button>
    {:else if 'kind' in config && config.kind === 'pet'}
      <PetActs {previewOrigin} disabled={!loaded} onAct={act => send({ type: 'pet-act', act })} />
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
  .editor-tools > :global(:only-child) { grid-column: 1 / -1; }
  .dock, .transport { display: flex; align-items: center; justify-content: center; flex-wrap: wrap; gap: var(--bb-space-1); }
  .floating {
    justify-self: center;
    width: fit-content;
    max-width: 100%;
    padding: var(--bb-space-2);
    border-radius: var(--bb-radius-md);
    background: var(--bb-bg-1);
    box-shadow: var(--bb-depth-1);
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
    .floating { width: min(100%, 480px); }
    .editor-tools { width: 100%; }
  }
  .dock { gap: var(--bb-space-2); }
  @media (min-width: 531px) { .transport { padding-inline: var(--bb-space-2); } }
</style>
