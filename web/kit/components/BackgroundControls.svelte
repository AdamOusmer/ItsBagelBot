<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { getI18n } from '../lib/i18n/context';
  import { GRADIENTS, swatches, type ColorStop, type OverlayBackground } from '../lib/overlay-background';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import GradientStops from '@bagel/ui/svelte/GradientStops.svelte';
  import ColorPicker from '@bagel/ui/svelte/ColorPicker.svelte';
  import Field from '@bagel/ui/svelte/Field.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Cluster from '@bagel/ui/svelte/Cluster.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import IconButton from '@bagel/ui/svelte/IconButton.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import Stack from '@bagel/ui/svelte/Stack.svelte';
  import SegmentedControl from '@bagel/ui/svelte/SegmentedControl.svelte';
  import Select from '@bagel/ui/svelte/Select.svelte';
  import Slider from '@bagel/ui/svelte/Slider.svelte';

  let { background, fallback, allowCover = false, rank, onChange }: {
    background?: OverlayBackground;
    fallback?: OverlayBackground;
    allowCover?: boolean;
    rank?: boolean;
    onChange: (next?: OverlayBackground, rank?: boolean) => void;
  } = $props();

  const id = $props.id();
  const { t } = getI18n();
  const modes = $derived([
    { value: 'default', label: t('overlays.songDefault') },
    { value: 'solid', label: t('overlays.songSolid') },
    { value: 'gradient', label: t('overlays.songGradient') },
    ...(allowCover ? [{ value: 'cover', label: t('overlays.songCover') }] : []),
    ...(rank !== undefined ? [{ value: 'rank', label: t('overlays.mcsr.rank') }] : [])
  ]);
  const initial: OverlayBackground = { kind: 'solid', stops: [{ color: swatches[0], position: 0 }], angle: 135, opacity: 100, seed: 0, fade: 70 };
  const active = $derived(rank ? undefined : background ?? fallback);
  const bg = $derived(active ?? initial);
  const cover = $derived(bg.kind === 'cover');
  const gradient = $derived(bg.kind !== 'solid' && !cover);
  const random = $derived(bg.kind === 'random' || cover);
  const mode = $derived(rank ? 'rank' : !background ? 'default' : cover ? 'cover' : gradient ? 'gradient' : 'solid');
  const kinds = $derived(GRADIENTS.map(value => ({ value, label: t(`overlays.songGradientKind.${value}`) })));
  let index = $state(0);
  $effect(() => { if (!background) index = 0; });
  let stopAnchor = $state<HTMLElement>();
  let stopOpen = $state(false);
  const selected = $derived(Math.max(0, Math.min(index, bg.stops.length - 1)));
  const sliders = $derived([
    { key: 'opacity', label: t('overlays.songOpacity'), max: 100, unit: '%', visible: true },
    random
      ? { key: 'fade' as const, label: t('overlays.songFade'), max: 100, unit: '%', visible: true }
      : { key: 'angle' as const, label: t('overlays.songAngle'), max: 360, unit: '°', visible: gradient }
  ] as const);

  function paint(change: Partial<OverlayBackground>) {
    onChange({ ...bg, ...change });
  }

  function setMode(next: string) {
    if (mode === next) return;
    if (next === 'rank') return onChange(undefined, true);
    if (next === 'default') {
      index = 0;
      return onChange();
    }
    if (next === 'gradient' && gradient) return paint({});
    index = 0;
    if (next === 'cover') return paint({ kind: 'cover', stops: [] });
    const color = bg.stops[selected]?.color ?? swatches[0];
    const stops: ColorStop[] = [{ color, position: 0 }];
    if (next === 'gradient') stops.push({ color: swatches[1], position: 100 });
    paint({ kind: next === 'gradient' ? 'linear' : 'solid', stops });
  }

  function editStop(i: number, change: Partial<ColorStop>) {
    paint({ stops: bg.stops.map((stop, n) => n === i ? { ...stop, ...change } : stop) });
  }

  function addStop(position = gap) {
    if (position < 0 || bg.stops.some(stop => stop.position === position)) return;
    const next = { color: swatches[bg.stops.length % swatches.length]!, position };
    const stops = [...bg.stops, next].sort((a, b) => a.position - b.position);
    index = stops.indexOf(next);
    paint({ stops });
  }

  const gap = $derived.by(() => {
    const points = [0, ...bg.stops.map(stop => stop.position), 100];
    let width = 1;
    let middle = -1;
    for (const [i, point] of points.entries()) {
      const distance = point - (points[i - 1] ?? 0);
      if (distance <= width) continue;
      width = distance;
      middle = point - Math.ceil(width / 2);
    }
    return middle;
  });

  function removeStop() {
    if (bg.stops.length <= 2) return;
    const stops = bg.stops.filter((_, i) => i !== selected);
    index = Math.min(selected, stops.length - 1);
    paint({ stops });
  }
</script>

<Stack gap={2}>
  <Heading level={6} as="h3">{t('overlays.songBackground')}</Heading>
  <SegmentedControl class="bb-tabs--plain" options={modes} value={mode} label={t('overlays.songBackground')} even onValueChange={setMode} />
</Stack>
<Stack hideWhenInert="collapse" inert={!active}>
  {#if gradient}
    <Field label={t('overlays.songType')} fit>
      <Select options={kinds} value={bg.kind} fill
        onchange={(event) => paint({ kind: event.currentTarget.value as OverlayBackground['kind'] })} />
    </Field>
  {:else}
    <Stack gap={0} hideWhenInert="collapse" inert={cover}>
      <ColorPicker row {swatches} label={t('overlays.songColor')} id="{id}-color"
        value={bg.stops[0]?.color ?? swatches[0]} disabled={!active || cover}
        onValueChange={(color) => editStop(0, { color })} />
    </Stack>
  {/if}
  <Stack gap={1} hideWhenInert="collapse" inert={!gradient}>
    <Cluster justify="between" nowrap>
      <Text as="span" size="sm" tone="muted">{t('overlays.songColors')}</Text>
      <Cluster gap={1} nowrap>
        <Stack gap={0} hideWhenInert="reserve" inert={!random}>
          <Button size="sm" variant="ghost" onclick={() => paint({ seed: crypto.getRandomValues(new Uint32Array(1))[0]! })}>
            {t('overlays.songShuffle')}
          </Button>
        </Stack>
        <IconButton size="sm" title={t('overlays.songRemove')} label={t('overlays.songRemove')} disabled={bg.stops.length <= 2} onclick={removeStop}>
          <Icon name="minus" />
        </IconButton>
        <IconButton size="sm" title={t('overlays.songAdd')} label={t('overlays.songAdd')} disabled={gap < 0} onclick={() => addStop()}>
          <Icon name="plus" />
        </IconButton>
      </Cluster>
    </Cluster>
    <GradientStops stops={bg.stops} {selected} label={t('overlays.songColor')} addLabel={t('overlays.songAdd')}
      onSelect={(i) => index = i} onMove={(i, position) => editStop(i, { position })} onAdd={addStop}
      onRemove={removeStop} onEdit={(anchor) => { stopAnchor = anchor; stopOpen = !stopOpen; }} />
    {#if gradient && stopAnchor}
      <ColorPicker anchor={stopAnchor} bind:open={stopOpen} {swatches} label={t('overlays.songColor')}
        value={bg.stops[selected]!.color} onValueChange={(color) => editStop(selected, { color })} />
    {/if}
  </Stack>
  {#each sliders as slider (slider.key)}
    <Stack gap={0} hideWhenInert="collapse" inert={!slider.visible}>
      <Field label={slider.label} tag={bg[slider.key] + slider.unit} fitCopy>
        <Slider id="{id}-{slider.key}" value={bg[slider.key]} max={slider.max}
          aria-label={slider.label} aria-valuetext={bg[slider.key] + slider.unit} oninput={(value) => paint({ [slider.key]: value })} />
      </Field>
    </Stack>
  {/each}
</Stack>
