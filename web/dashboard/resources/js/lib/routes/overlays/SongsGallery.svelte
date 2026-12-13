<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { getI18n } from '@bagel/kit/i18n/context';
  import { SONG_STYLES, type SongStyle } from '@bagel/kit/overlays';
  import { rovingFocus } from '@bagel/ui/svelte/actions';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Card from '@bagel/ui/svelte/Card.svelte';
  import CardHead from '@bagel/ui/svelte/CardHead.svelte';
  import Grid from '@bagel/ui/svelte/Grid.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import IconButton from '@bagel/ui/svelte/IconButton.svelte';
  import Modal from '@bagel/ui/svelte/Modal.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';

  let { value, onPick }: { value: SongStyle; onPick: (style: SongStyle) => void } = $props();
  const { t } = getI18n();
  let open = $state(false);

  function choose(style: SongStyle) {
    open = false;
    if (style !== value) onPick(style);
  }
</script>

<div class="style-row">
  <div>
    <Text as="span" size="xs" tone="muted">{t('overlays.songStyle')}</Text>
    <Heading level={6} as="h2">{t(`overlays.songStyleOption.${value}`)}</Heading>
  </div>
  <Button variant="secondary" aria-haspopup="dialog" aria-expanded={open} onclick={() => open = true}>
    <Icon name="modules" size={16} />
    {t('overlays.songBrowse')}
  </Button>
</div>

<Modal bind:open class="bb-modal--wide" label={t('overlays.songCatalog')}>
  <CardHead title={t('overlays.songCatalog')} headingLevel={2}>
    {#snippet actions()}
      <IconButton label={t('common.cancel')} onclick={() => open = false}><Icon name="x" size={16} /></IconButton>
    {/snippet}
  </CardHead>
  <div class="catalog" use:rovingFocus={{ selector: '[data-style-option]', orientation: 'both' }}>
    <Grid min="clamp(8rem, 32vw, 10rem)" gap={3}>
      {#each SONG_STYLES as style (style)}
        <Card as="button" type="button" hover selected={value === style} aria-pressed={value === style}
          data-style-option={style} onclick={() => choose(style)}>
          <span class="sample" aria-hidden="true">
            <span class="mini" data-layout={style}>
              <span class="sleeve"></span>
              <span class="copy"></span>
              <span class="progress"></span>
            </span>
          </span>
          <span class="caption">
            <Heading level={6} as="span">{t(`overlays.songStyleOption.${style}`)}</Heading>
            {#if value === style}<Icon name="check" size={16} />{/if}
          </span>
        </Card>
      {/each}
    </Grid>
  </div>
</Modal>

<style>
  .style-row, .caption { display: flex; align-items: center; justify-content: space-between; gap: var(--bb-space-2); }
  .style-row { margin-block-end: var(--bb-space-5); }
  .sample { display: grid; place-items: center; block-size: 4rem; margin-block-end: var(--bb-space-4); }
  .mini {
    display: block;
    position: relative;
    inline-size: min(100%, 9rem);
    aspect-ratio: 3;
    border-radius: var(--bb-radius-xs);
    background: linear-gradient(135deg, #565764, #32323c);
    box-shadow: 0 2px 6px #0003;
  }
  .sleeve {
    position: absolute;
    inset: 15% auto auto 6%;
    block-size: 60%;
    aspect-ratio: 1;
    border-radius: 12%;
    background: linear-gradient(145deg, #ffe0b2, #e8896b 45%, #693956 46%, #393059);
  }
  .copy {
    position: absolute;
    inset: 24% 12% auto 36%;
    height: 35%;
    background: linear-gradient(#fffe 0 0) top left / 100% 32% no-repeat,
      linear-gradient(#fff8 0 0) bottom left / 60% 22% no-repeat;
  }
  .progress {
    position: absolute;
    inset: auto 6% 10%;
    height: 6%;
    background: linear-gradient(to right, #86ead3 44%, #fff3 44%);
  }
  [data-layout="poster"] { inline-size: 3rem; aspect-ratio: 3 / 4; }
  [data-layout="poster"] .sleeve { top: 6%; left: 10%; }
  [data-layout="poster"] .copy { inset: 71% 10% auto; height: 8%; background: #fffc; }
  [data-layout="deck"] { box-shadow: 0 -4px 0 -1px #808091, 0 -8px 0 -2px #50505d; transform: translateY(3px); }
  [data-layout="strip"], [data-layout="line"] { aspect-ratio: 5; }
  [data-layout="strip"] .copy { left: 23%; background-size: 40% 32%, 24% 22%; box-shadow: 10px 0 0 -1px #fff4; }
  [data-layout="line"] .copy { left: 23%; height: 20%; top: 39%; background: #fffd; }
  [data-layout="line"] .progress { background: #86ead3; bottom: 0; }
  [data-layout="air"] { background: none; box-shadow: none; }
  [data-layout="air"] .copy { height: 48%; }
  [data-layout="pulse"] { background: #503734; }
  [data-layout="pulse"] .sleeve { top: -8%; height: 78%; }
  [data-layout="pulse"] .progress {
    height: 22%;
    left: 36%;
    background: repeating-linear-gradient(90deg, #ffd772 0 2px, transparent 2px 4px);
    clip-path: polygon(0 45%, 20% 0, 40% 40%, 75% 0, 100% 35%, 100% 65%, 75% 100%, 40% 60%, 20% 100%, 0 55%);
  }
  [data-layout="halo"] { background: linear-gradient(130deg, #217c77, #303745 58%, #76548c); }
  [data-layout="spectrum"] .progress { height: 10%; background: linear-gradient(90deg, #fd8399, #ffdf8b, #86ead3, #989bfa); }
  @media (max-width: 540px) {
    .catalog { --card-pad: var(--bb-space-3); }
    .sample { margin-block-end: var(--bb-space-2); }
  }
</style>
