<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { getI18n } from '@bagel/kit/i18n/context';
  import { HALO_BACKGROUND, overlaySwatches as swatches, type SongsConfig } from '@bagel/kit/overlays';
  import BackgroundControls from '@bagel/kit/components/BackgroundControls.svelte';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import ColorPicker from '@bagel/ui/svelte/ColorPicker.svelte';
  import CardHead from '@bagel/ui/svelte/CardHead.svelte';
  import Divider from '@bagel/ui/svelte/Divider.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Stack from '@bagel/ui/svelte/Stack.svelte';
  import SwitchRow from '@bagel/ui/svelte/SwitchRow.svelte';

  let { config, onChange }: {
    config: SongsConfig;
    onChange: (next: SongsConfig) => void;
  } = $props();

  const { t } = getI18n();
  function setOverride<K extends 'background' | 'progress_color'>(key: K, value?: SongsConfig[K]) {
    const next = { ...config };
    if (value) next[key] = value;
    else delete next[key];
    onChange(next);
  }

  function resetStyle() {
    onChange({ style: config.style, up_next: config.up_next });
  }
</script>

<Stack gap={4}>
  <Stack gap={3}>
    <CardHead variant="list" headingLevel={2} title={t('overlays.songCustomization')}>
      {#snippet actions()}
        <div class="slot reset" inert={!config.background && !config.progress_color}>
          <Button size="sm" variant="ghost" block onclick={resetStyle}>
            <bb-fit><span data-fit="">{t('overlays.songReset')}</span></bb-fit>
          </Button>
        </div>
      {/snippet}
    </CardHead>
    <BackgroundControls background={config.background} fallback={config.style === 'halo' ? HALO_BACKGROUND : undefined}
      allowCover onChange={value => setOverride('background', value)} />
  </Stack>
  <Divider flush />
  <Stack as="section" gap={3}>
    <Heading level={6} as="h3">{t('overlays.songPlayer')}</Heading>
    <Stack gap={1}>
      <SwitchRow control="end" checked={config.up_next} label={t('overlays.songUpNext')}
        hint={t('overlays.songUpNextHint')} hintId="songs-up-next-hint" fitCopy
        onCheckedChange={(checked) => onChange({ ...config, up_next: checked })} />
      <SwitchRow control="end" checked={!!config.progress_color} label={t('overlays.songProgressColor')} fitCopy
        onCheckedChange={(checked) => setOverride('progress_color', checked ? '#62A593' : undefined)}>
        {#snippet status()}
          <div class="slot" inert={!config.progress_color}>
            <ColorPicker compact {swatches} id="song-progress" label={t('overlays.songProgressColor')} disabled={!config.progress_color}
              value={config.progress_color ?? '#62A593'} onValueChange={value => setOverride('progress_color', value)} />
          </div>
        {/snippet}
      </SwitchRow>
    </Stack>
  </Stack>
</Stack>

<style>
  .reset { inline-size: 45%; }
  .slot { min-inline-size: 0; }
  .slot[inert] { opacity: 0; visibility: hidden; }
  @media (prefers-reduced-motion: no-preference) {
    .slot { transition: opacity var(--bb-dur-base) var(--bb-ease-out-expo), visibility 0s; }
    .slot[inert] { transition-delay: 0s, var(--bb-dur-base); }
  }
</style>
