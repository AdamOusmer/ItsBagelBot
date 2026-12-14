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
  import Grid from '@bagel/ui/svelte/Grid.svelte';
  import Stack from '@bagel/ui/svelte/Stack.svelte';
  import SegmentedControl from '@bagel/ui/svelte/SegmentedControl.svelte';
  import Select from '@bagel/ui/svelte/Select.svelte';
  import Slider from '@bagel/ui/svelte/Slider.svelte';

  let { background, fallback, allowCover = false, onChange }: {
    background?: OverlayBackground;
    fallback?: OverlayBackground;
    allowCover?: boolean;
    onChange: (next?: OverlayBackground) => void;
  } = $props();

  const id = $props.id();
  const { t } = getI18n();
  const modes = $derived([
    { value: 'default', label: t('overlays.songDefault') },
    { value: 'solid', label: t('overlays.songSolid') },
    { value: 'gradient', label: t('overlays.songGradient') },
    ...(allowCover ? [{ value: 'cover', label: t('overlays.songCover') }] : [])
  ]);
  const initial: OverlayBackground = { kind: 'solid', stops: [{ color: swatches[0], position: 0 }], angle: 135, opacity: 100, seed: 0, fade: 70 };
  const active = $derived(background ?? fallback);
  const bg = $derived(active ?? initial);
  const cover = $derived(bg.kind === 'cover');
  const gradient = $derived(bg.kind !== 'solid' && !cover);
  const random = $derived(bg.kind === 'random' || cover);
  const mode = $derived(!background ? 'default' : cover ? 'cover' : gradient ? 'gradient' : 'solid');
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
<div class="slot expandable" inert={!active}>
  <Stack>
    {#if gradient}
      <Field label={t('overlays.songType')} fit>
        <Select options={kinds} value={bg.kind} fill
          onchange={(event) => paint({ kind: event.currentTarget.value as OverlayBackground['kind'] })} />
      </Field>
    {:else}
      <div class="slot expandable" inert={cover}>
        <Field label={t('overlays.songColor')} for="{id}-color" fit>
          <ColorPicker compact {swatches} label={t('overlays.songColor')} id="{id}-color" value={bg.stops[0]?.color ?? swatches[0]} disabled={!active || cover}
            onValueChange={(color) => editStop(0, { color })} />
        </Field>
      </div>
    {/if}
    {#each sliders as slider (slider.key)}
      <div class="slot expandable" inert={!slider.visible}>
        <Field label={slider.label} tag={bg[slider.key] + slider.unit} fitCopy>
          <Slider id="{id}-{slider.key}" value={bg[slider.key]} max={slider.max}
            aria-label={slider.label} aria-valuetext={bg[slider.key] + slider.unit} oninput={(value) => paint({ [slider.key]: value })} />
        </Field>
      </div>
    {/each}
    <div class="slot expandable" inert={!gradient}>
      <Stack gap={3}>
        <GradientStops stops={bg.stops} {selected} label={t('overlays.songColor')} addLabel={t('overlays.songAdd')}
          onSelect={(i) => index = i} onMove={(i, position) => editStop(i, { position })} onAdd={addStop}
          onRemove={removeStop} onEdit={(anchor) => { stopAnchor = anchor; stopOpen = !stopOpen; }} />
        {#if gradient && stopAnchor}
          <ColorPicker anchor={stopAnchor} bind:open={stopOpen} {swatches} label={t('overlays.songColor')}
            value={bg.stops[selected]!.color} onValueChange={(color) => editStop(selected, { color })} />
        {/if}
        <Grid min="28%" gap={2}>
          <div class="slot" inert={gap < 0}>
            <Button size="sm" variant="secondary" block onclick={() => addStop()}>
              <bb-fit><span data-fit="">{t('overlays.songAdd')}</span></bb-fit>
            </Button>
          </div>
          <div class="slot" inert={bg.stops.length <= 2}>
            <Button size="sm" variant="secondary" block onclick={removeStop}>
              <bb-fit><span data-fit="">{t('overlays.songRemove')}</span></bb-fit>
            </Button>
          </div>
          <div class="slot" inert={!random}>
            <Button size="sm" variant="secondary" block onclick={() => paint({ seed: crypto.getRandomValues(new Uint32Array(1))[0]! })}>
              <bb-fit><span data-fit="">{t('overlays.songShuffle')}</span></bb-fit>
            </Button>
          </div>
        </Grid>
      </Stack>
    </div>
  </Stack>
</div>
<style>
  .slot { min-inline-size: 0; }
  .expandable[inert] { position: absolute; inline-size: 0; block-size: 0; overflow: hidden; }
  .slot[inert] { opacity: 0; visibility: hidden; }
  @media (prefers-reduced-motion: no-preference) {
    .slot { transition: opacity var(--bb-dur-base) var(--bb-ease-out-expo), visibility 0s; }
    .slot[inert] { transition-delay: 0s, var(--bb-dur-base); }
  }
</style>
