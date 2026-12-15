<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { getI18n } from '@bagel/kit/i18n/context';
  import { HALO_BACKGROUND, SONG_GRADIENTS, type SongStop, type SongBackground, type SongsConfig } from '@bagel/kit/overlays';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import GradientStops from '@bagel/ui/svelte/GradientStops.svelte';
  import Card from '@bagel/ui/svelte/Card.svelte';
  import ColorPicker from '@bagel/ui/svelte/ColorPicker.svelte';
  import Field from '@bagel/ui/svelte/Field.svelte';
  import CardHead from '@bagel/ui/svelte/CardHead.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Grid from '@bagel/ui/svelte/Grid.svelte';
  import Stack from '@bagel/ui/svelte/Stack.svelte';
  import SegmentedControl from '@bagel/ui/svelte/SegmentedControl.svelte';
  import Select from '@bagel/ui/svelte/Select.svelte';
  import Slider from '@bagel/ui/svelte/Slider.svelte';
  import SwitchRow from '@bagel/ui/svelte/SwitchRow.svelte';

  let { config, onChange }: {
    config: SongsConfig;
    onChange: (next: SongsConfig) => void;
  } = $props();

  const { t } = getI18n();
  const modes = $derived([
    { value: 'default', label: t('overlays.songDefault') },
    { value: 'solid', label: t('overlays.songSolid') },
    { value: 'gradient', label: t('overlays.songGradient') },
    { value: 'cover', label: t('overlays.songCover') }
  ]);
  const swatches = ['#1A1A1D', '#173B3A', '#535286', '#853D55', '#F3E6CB'] as const;
  const initial: SongBackground = { kind: 'solid', stops: [{ color: swatches[0], position: 0 }], angle: 135, opacity: 100, seed: 0, fade: 70 };
  const background = $derived(config.background ?? (config.style === 'halo' ? HALO_BACKGROUND : undefined));
  const bg = $derived(background ?? initial);
  const cover = $derived(bg.kind === 'cover');
  const gradient = $derived(bg.kind !== 'solid' && !cover);
  const random = $derived(bg.kind === 'random' || cover);
  const mode = $derived(!config.background ? 'default' : cover ? 'cover' : gradient ? 'gradient' : 'solid');
  const kinds = $derived(SONG_GRADIENTS.map(value => ({ value, label: t(`overlays.songGradientKind.${value}`) })));
  let index = $state(0);
  let stopAnchor = $state<HTMLElement>();
  let stopOpen = $state(false);
  const selected = $derived(Math.max(0, Math.min(index, bg.stops.length - 1)));
  const sliders = $derived([
    { key: 'opacity', label: t('overlays.songOpacity'), max: 100, unit: '%', visible: true },
    random
      ? { key: 'fade' as const, label: t('overlays.songFade'), max: 100, unit: '%', visible: true }
      : { key: 'angle' as const, label: t('overlays.songAngle'), max: 360, unit: '°', visible: gradient }
  ] as const);

  function paint(change: Partial<SongBackground>) {
    onChange({ ...config, background: { ...bg, ...change } });
  }

  function setProgress(color?: string) {
    const next = { ...config };
    if (color) next.progress_color = color;
    else delete next.progress_color;
    onChange(next);
  }

  const looks = $derived([
    { label: t('overlays.songCover'), background: { ...initial, kind: 'cover', stops: [], opacity: 92, fade: 72 } },
    { label: t('overlays.studio.midnight'), background: blend('#121826', '#1d3240', 135), progress_color: '#62A593' },
    { label: t('overlays.studio.warm'), background: blend('#26221b', '#4a3f2e', 125), progress_color: '#D8BF91' }
  ] satisfies (Pick<SongsConfig, 'background' | 'progress_color'> & { label: string })[]);

  function blend(start: string, end: string, angle: number): SongBackground {
    return { ...initial, kind: 'linear', opacity: 94, angle, stops: [{ color: start, position: 0 }, { color: end, position: 100 }] };
  }

  function resetStyle() {
    index = 0;
    onChange({ style: config.style, up_next: config.up_next });
  }

  function setMode(next: string) {
    if (mode === next) return;
    if (next === 'default') {
      const settings = { ...config };
      delete settings.background;
      index = 0;
      return onChange(settings);
    }
    if (next === 'gradient' && gradient) return paint({});
    index = 0;
    if (next === 'cover') return paint({ kind: 'cover', stops: [] });
    const color = bg.stops[selected]?.color ?? swatches[0];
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
    if (bg.stops.length <= 2) return;
    const stops = bg.stops.filter((_, i) => i !== selected);
    index = Math.min(selected, stops.length - 1);
    paint({ stops });
  }
</script>

<Stack gap={5}>
  <Card>
    <Stack gap={3}>
      <Heading level={6} as="h2">{t('overlays.studio.looks')}</Heading>
      <Grid min="44%" gap={2}>
        <Button size="sm" block variant="secondary" onclick={resetStyle}>{t('overlays.songDefault')}</Button>
        {#each looks as { label, ...look } (label)}
          <Button size="sm" block variant="secondary" onclick={() => {
            index = 0;
            onChange({ style: config.style, up_next: config.up_next, ...look });
          }}><bb-fit>{label}</bb-fit></Button>
        {/each}
      </Grid>
      <SwitchRow control="end" checked={config.up_next} label={t('overlays.songUpNext')}
        hint={t('overlays.songUpNextHint')} hintId="songs-up-next-hint" fitCopy
        onCheckedChange={(checked) => onChange({ ...config, up_next: checked })} />
    </Stack>
  </Card>

  <Card as="section" aria-label={t('overlays.songCustomization')}>
    <CardHead headingLevel={2} title={t('overlays.songCustomization')}>
      {#snippet actions()}
        <div class="slot reset" inert={!config.background && !config.progress_color}>
          <Button size="sm" variant="secondary" block onclick={resetStyle}>
            <bb-fit><span data-fit="">{t('overlays.songReset')}</span></bb-fit>
          </Button>
        </div>
      {/snippet}
    </CardHead>
    <Stack>
      <SwitchRow control="end" checked={!!config.progress_color} label={t('overlays.songProgressColor')} fitCopy
        onCheckedChange={(checked) => setProgress(checked ? '#62A593' : undefined)}>
        {#snippet status()}
          <div class="slot" inert={!config.progress_color}>
            <ColorPicker compact {swatches} id="song-progress" label={t('overlays.songProgressColor')} disabled={!config.progress_color}
              value={config.progress_color ?? '#62A593'} onValueChange={setProgress} />
          </div>
        {/snippet}
      </SwitchRow>
      <Stack gap={2}>
        <Heading level={6} as="h3">{t('overlays.songBackground')}</Heading>
        <SegmentedControl class="bb-tabs--plain" options={modes} value={mode} label={t('overlays.songBackground')} even onValueChange={setMode} />
      </Stack>
      <div class="slot expandable" inert={!background}>
        <Stack>
          {#if gradient}
            <Field label={t('overlays.songType')} fit>
              <Select options={kinds} value={bg.kind} fill
                onchange={(event) => paint({ kind: event.currentTarget.value as SongBackground['kind'] })} />
            </Field>
          {:else}
            <div class="slot expandable" inert={cover}>
              <Field label={t('overlays.songColor')} for="song-color" fit>
                <ColorPicker compact {swatches} label={t('overlays.songColor')} id="song-color" value={bg.stops[0]?.color ?? swatches[0]} disabled={!background || cover}
                  onValueChange={(color) => editStop(0, { color })} />
              </Field>
            </div>
          {/if}
          {#each sliders as slider (slider.key)}
            <div class="slot expandable" inert={!slider.visible}>
              <Field label={slider.label} tag={bg[slider.key] + slider.unit} fitCopy>
                <Slider id="songs-{slider.key}" value={bg[slider.key]} max={slider.max}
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
    </Stack>
  </Card>
</Stack>

<style>
  .reset { inline-size: 45%; }
  .slot { min-inline-size: 0; }
  .expandable[inert] { position: absolute; inline-size: 0; block-size: 0; overflow: hidden; }
  .slot[inert] { opacity: 0; visibility: hidden; }
  @media (prefers-reduced-motion: no-preference) {
    .slot { transition: opacity var(--bb-dur-base) var(--bb-ease-out-expo), visibility 0s; }
    .slot[inert] { transition-delay: 0s, var(--bb-dur-base); }
  }
</style>
