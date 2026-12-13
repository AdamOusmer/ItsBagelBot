<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { getI18n } from '@bagel/kit/i18n/context';
  import { SONG_GRADIENTS, SONG_STYLES, type SongStop, type SongBackground, type SongStyle, type SongsConfig } from '@bagel/kit/overlays';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import GradientStops from '@bagel/ui/svelte/GradientStops.svelte';
  import Card from '@bagel/ui/svelte/Card.svelte';
  import ColorPicker from '@bagel/ui/svelte/ColorPicker.svelte';
  import Field from '@bagel/ui/svelte/Field.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import SegmentedControl from '@bagel/ui/svelte/SegmentedControl.svelte';
  import Select from '@bagel/ui/svelte/Select.svelte';
  import Slider from '@bagel/ui/svelte/Slider.svelte';
  import SwitchRow from '@bagel/ui/svelte/SwitchRow.svelte';

  let { config, onChange }: {
    config: SongsConfig;
    onChange: (next: SongsConfig) => void;
  } = $props();

  const { t } = getI18n();
  const styles = $derived(SONG_STYLES.map((value) => ({ value, label: t(`overlays.songStyleOption.${value}`) })));
  const modes = $derived([
    { value: 'default', label: t('overlays.songDefault') },
    { value: 'solid', label: t('overlays.songSolid') },
    { value: 'gradient', label: t('overlays.songGradient') }
  ]);
  const swatches = ['#1A1A1D', '#173B3A', '#535286', '#853D55', '#F3E6CB'] as const;
  const initial: SongBackground = { kind: 'solid', stops: [{ color: swatches[0], position: 0 }], angle: 135, opacity: 100, seed: 0, fade: 70 };
  const bg = $derived(config.background ?? initial);
  const gradient = $derived(bg.kind !== 'solid');
  const random = $derived(bg.kind === 'random');
  const mode = $derived(!config.background ? 'default' : gradient ? 'gradient' : 'solid');
  const kinds = $derived(SONG_GRADIENTS.map(value => ({ value, label: t(`overlays.songGradientKind.${value}`) })));
  let index = $state(0);
  const selected = $derived(Math.min(index, bg.stops.length - 1));
  const sliders = $derived([
    { key: 'opacity', label: t('overlays.songOpacity'), max: 100, unit: '%', disabled: false },
    random
      ? { key: 'fade', label: t('overlays.songFade'), max: 100, unit: '%', disabled: false }
      : { key: 'angle', label: t('overlays.songAngle'), max: 360, unit: '°', disabled: !gradient }
  ] as const);

  function paint(change: Partial<SongBackground>) {
    onChange({ ...config, background: { ...bg, ...change } });
  }

  function setMode(next: string) {
    if (mode === next) return;
    const color = bg.stops[selected]!.color;
    index = 0;
    if (next === 'default') return onChange({ style: config.style, up_next: config.up_next });
    const stops: SongStop[] = [{ color, position: 0 }];
    if (next === 'gradient') stops.push({ color: swatches[1], position: 100 });
    paint({ kind: next === 'gradient' ? 'linear' : 'solid', stops });
  }

  function editStop(i: number, change: Partial<SongStop>) {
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
    const stops = bg.stops.filter((_, i) => i !== selected);
    index = Math.min(selected, stops.length - 1);
    paint({ stops });
  }
</script>

<Card as="section" class="dock" aria-labelledby="songs-style">
  <Heading level={6} as="h2" id="songs-style">
    <bb-fit><span data-fit="">{t('overlays.songStyle')}</span></bb-fit>
  </Heading>
  <div class="fields">
    <Select name="song-style" options={styles} value={config.style} label={t('overlays.songStyle')} fill
      onchange={(event) => onChange({ ...config, style: event.currentTarget.value as SongStyle })} />
    <SwitchRow control="end" checked={config.up_next} label={t('overlays.songUpNext')}
      hint={t('overlays.songUpNextHint')} hintId="songs-up-next-hint" fitCopy
      onCheckedChange={(checked) => onChange({ ...config, up_next: checked })} />
  </div>
</Card>

<Card as="section" class="dock" aria-labelledby="songs-background">
  <Heading level={6} as="h2" id="songs-background">
    <bb-fit><span data-fit="">{t('overlays.songBackground')}</span></bb-fit>
  </Heading>
  <div class="fields">
    <SegmentedControl class="bb-tabs--plain" options={modes} value={mode} label={t('overlays.songBackground')} even onValueChange={setMode} />
    <div class="colors">
      <Field label={t('overlays.songColor')} fitCopy>
        <ColorPicker value={bg.stops[selected]!.color} {swatches} onValueChange={(color) => editStop(selected, { color })} />
      </Field>
      <Field label={t('overlays.songType')} fitCopy>
        <Select options={kinds} value={gradient ? bg.kind : 'linear'} disabled={!gradient} fill
          onchange={(event) => paint({ kind: event.currentTarget.value as SongBackground['kind'] })} />
      </Field>
    </div>
    <div class="palette" class:inactive={!gradient} inert={!gradient}>
      <GradientStops stops={bg.stops} {selected} label={t('overlays.songColor')} addLabel={t('overlays.songAdd')}
        onSelect={(i) => index = i} onMove={(i, position) => editStop(i, { position })} onAdd={addStop} />
      <div class="actions">
        <Button size="sm" variant="secondary" disabled={gap < 0} onclick={() => addStop()}>
          <bb-fit><span data-fit="">{t('overlays.songAdd')}</span></bb-fit>
        </Button>
        <Button size="sm" variant="secondary" disabled={bg.stops.length <= 2} onclick={removeStop}>
          <bb-fit><span data-fit="">{t('overlays.songRemove')}</span></bb-fit>
        </Button>
        <Button size="sm" variant="secondary" disabled={!random} onclick={() => paint({ seed: crypto.getRandomValues(new Uint32Array(1))[0]! })}>
          <bb-fit><span data-fit="">{t('overlays.songShuffle')}</span></bb-fit>
        </Button>
      </div>
    </div>
    {#each sliders as slider (slider.key)}
      <Field label={slider.label} tag={bg[slider.key] + slider.unit} fitCopy>
        <Slider id="songs-{slider.key}" value={bg[slider.key]} max={slider.max} disabled={slider.disabled}
          aria-label={slider.label} aria-valuetext={bg[slider.key] + slider.unit} oninput={(value) => paint({ [slider.key]: value })} />
      </Field>
    {/each}
  </div>
</Card>

<style>
  .fields {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    flex: 1;
    align-content: space-evenly;
    gap: var(--bb-space-4);
    margin-block-start: var(--bb-space-4);
  }
  .colors {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: var(--bb-space-3);
  }
  .palette { display: grid; gap: var(--bb-space-3); }
  .inactive { visibility: hidden; }
  .actions { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: var(--bb-space-2); }
</style>
