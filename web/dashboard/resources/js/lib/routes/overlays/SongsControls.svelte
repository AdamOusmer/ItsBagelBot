<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { getI18n } from '@bagel/kit/i18n/context';
  import { SONG_STYLES, type SongBackground, type SongStyle, type SongsConfig } from '@bagel/kit/overlays';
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
  const bg: SongBackground = $derived(config.background ?? { color: swatches[0], angle: 135, opacity: 100 });
  const mode = $derived(!config.background ? 'default' : config.background.gradient ? 'gradient' : 'solid');
  const sliders = $derived([
    { key: 'opacity', label: t('overlays.songOpacity'), max: 100, unit: '%', disabled: false },
    { key: 'angle', label: t('overlays.songAngle'), max: 360, unit: '°', disabled: mode !== 'gradient' }
  ] as const);

  function paint(change: Partial<SongBackground>) {
    onChange({ ...config, background: { ...bg, ...change } });
  }

  function setMode(next: string) {
    if (next === 'default') onChange({ style: config.style, up_next: config.up_next });
    else paint({ gradient: next === 'gradient' ? swatches[1] : '' });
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
        <ColorPicker value={bg.color} {swatches} onValueChange={(color) => paint({ color })} />
      </Field>
      <Field label={t('overlays.songEndColor')} fitCopy>
        <ColorPicker value={config.background?.gradient || swatches[1]} {swatches} disabled={mode !== 'gradient'}
          onValueChange={(gradient) => paint({ gradient })} />
      </Field>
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
</style>
