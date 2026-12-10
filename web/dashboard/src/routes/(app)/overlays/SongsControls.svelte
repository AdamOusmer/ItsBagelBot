<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { getI18n } from '@bagel/kit/i18n/context';
  import { SONG_STYLES, type SongsConfig } from '@bagel/kit/overlays';
  import Card from '@bagel/ui/svelte/Card.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import RadioGroup from '@bagel/ui/svelte/RadioGroup.svelte';
  import SwitchRow from '@bagel/ui/svelte/SwitchRow.svelte';

  let { config, onChange }: {
    config: SongsConfig;
    onChange: (key: keyof SongsConfig, next: SongsConfig) => void;
  } = $props();

  const { t } = getI18n();

  const styles = $derived(SONG_STYLES.map((value) => ({ value, label: t(`overlays.songStyleOption.${value}`) })));

  function style(value: string) {
    if (value !== config.style) onChange('style', { ...config, style: value as SongsConfig['style'] });
  }
</script>

<Card as="section" class="dock" aria-labelledby="songs-style">
  <Heading level={6} as="h2" id="songs-style">
    <bb-fit><span data-fit="">{t('overlays.songStyle')}</span></bb-fit>
  </Heading>
  <div class="fields">
    <RadioGroup name="song-style" variant="rows" options={styles} value={config.style} label={t('overlays.songStyle')}
      onValueChange={style} />
    <SwitchRow
      control="end"
      checked={config.up_next}
      label={t('overlays.songUpNext')}
      hint={t('overlays.songUpNextHint')}
      hintId="songs-up-next-hint"
      fitCopy
      onCheckedChange={(checked) => onChange('up_next', { ...config, up_next: checked })}
    />
  </div>
</Card>

<style>
  .fields {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    flex: 1;
    align-content: space-evenly;
    gap: var(--bb-space-5);
    margin-block-start: var(--bb-space-4);
  }
</style>
