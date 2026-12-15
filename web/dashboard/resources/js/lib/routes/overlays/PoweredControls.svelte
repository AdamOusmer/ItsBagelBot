<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { getI18n } from '@bagel/kit/i18n/context';
  import {
    MAX_EVERY_MINUTES, MAX_SHOW_SECONDS, MIN_EVERY_MINUTES, MIN_SHOW_SECONDS, POWERED_ALIGNS, POWERED_DIRECTIONS,
    type PoweredConfig
  } from '@bagel/kit/overlays';
  import Card from '@bagel/ui/svelte/Card.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import IconButton from '@bagel/ui/svelte/IconButton.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import Slider from '@bagel/ui/svelte/Slider.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';

  let { config, onChange }: {
    config: PoweredConfig;
    onChange: (next: PoweredConfig) => void;
  } = $props();

  const { t } = getI18n();
  let every = $derived(config.every_minutes);
  let show = $derived(config.show_seconds);

  const sliders = $derived([
    {
      key: 'every_minutes', label: t('overlays.every'), value: t('overlays.everyValue', { minutes: every }),
      draft: every, min: MIN_EVERY_MINUTES, max: MAX_EVERY_MINUTES
    },
    {
      key: 'show_seconds', label: t('overlays.show'), value: t('overlays.showValue', { seconds: show }),
      draft: show, min: MIN_SHOW_SECONDS, max: MAX_SHOW_SECONDS
    }
  ] as const);
  const aligns = $derived(POWERED_ALIGNS.map((value) => ({ value, label: t(`overlays.alignOption.${value}`) })));
  const edges = $derived(POWERED_DIRECTIONS.map((value) => ({ value, label: t(`overlays.edge.${value}`) })));

  function slide(key: 'every_minutes' | 'show_seconds', value: number) {
    if (key === 'every_minutes') every = value;
    else show = value;
  }

  function commit(key: 'every_minutes' | 'show_seconds', value: number) {
    if (config[key] !== value) onChange({ ...config, [key]: value });
  }
</script>

<Card as="section" aria-labelledby="powered-placement">
  <Heading level={6} as="h2" id="powered-placement">{t('overlays.placement')}</Heading>
  <div class="placement" role="group" aria-labelledby="powered-placement">
    {#each edges as edge (edge.value)}
      <div class={['edge', edge.value]}>
        {#each aligns as align (align.value)}
          {@const selected = edge.value === config.directions[0] && align.value === config.align}
          <IconButton size="sm" label={edge.label + ' · ' + align.label} aria-pressed={selected}
            onclick={() => onChange({ ...config, directions: [edge.value], align: align.value })}>
            {#if selected}<Icon name="check" size={16} />{:else}<span class="point"></span>{/if}
          </IconButton>
        {/each}
      </div>
    {/each}
    <Text size="xs" mono>{t(`overlays.edge.${config.directions[0]!}`)} · {t(`overlays.alignOption.${config.align}`)}</Text>
  </div>
</Card>

<Card as="section" class="dock" aria-labelledby="powered-timing">
  <Heading level={6} as="h2" id="powered-timing">
    <bb-fit><span data-fit="">{t('overlays.timing')}</span></bb-fit>
  </Heading>
  <div class="fields">
    {#each sliders as slider (slider.key)}
      <div class="field">
        <div class="field-head">
          <label class="field-label bb-fit-box" for="powered-{slider.key}">
            <Text as="span" size="sm"><bb-fit group="powered-timing">{slider.label}</bb-fit></Text>
          </label>
          <span class="field-value" aria-hidden="true"><Text as="span" size="sm" tone="muted">{slider.value}</Text></span>
        </div>
        <Slider id="powered-{slider.key}" name={slider.key} min={slider.min} max={slider.max} step={1} value={slider.draft}
          aria-valuetext={slider.value} oninput={(next) => slide(slider.key, next)}
          onchange={(next) => commit(slider.key, next)} />
      </div>
    {/each}
  </div>
  <Text size="xs" tone="muted">{t('overlays.studio.cadence', { count: Math.round(600 / every) / 10 })}</Text>
</Card>

<style>
  .placement {
    position: relative;
    display: grid;
    place-items: center;
    inline-size: 100%;
    aspect-ratio: 16 / 9;
    min-block-size: 11rem;
    margin-block-start: var(--bb-space-3);
    background: var(--bb-bg-1);
    border-radius: var(--bb-radius-sm);
    box-shadow: inset 0 0 0 1px var(--bb-border);
  }
  .point { inline-size: 8px; block-size: 8px; border-radius: 50%; background: var(--bb-muted); }
  .edge { position: absolute; display: flex; justify-content: space-between; }
  .top, .bottom { inset-inline: 12%; }
  .left, .right { inset-block: 19%; flex-direction: column; }
  .top { top: 0; }
  .bottom { bottom: 0; }
  .left { left: 0; }
  .right { right: 0; }
  .fields {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    flex: 1;
    align-content: space-evenly;
    gap: var(--bb-space-5);
    margin-block: var(--bb-space-4);
  }
  .field {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: var(--bb-space-2);
  }
  .field-head {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    align-items: baseline;
    gap: var(--bb-space-3);
  }
  .field-label {
    min-inline-size: 0;
    white-space: nowrap;
  }
  .field-value {
    font-variant-numeric: tabular-nums;
    white-space: nowrap;
  }
</style>
