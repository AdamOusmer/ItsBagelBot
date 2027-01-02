<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import { getI18n } from '@bagel/kit/i18n/context';
  import AreaSeries from '@bagel/ui/svelte/AreaSeries.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import type { ChatVolume } from '#lib/overview-live';

  const { t, locale } = getI18n();

  let { volume, now }: { volume: ChatVolume; now: number } = $props();

  const hasCurve = $derived(volume.ok && volume.buckets.length > 1);
  const time = $derived(new Intl.DateTimeFormat(locale, {hour:'numeric', minute:'2-digit'}));
  const labels = $derived(volume.buckets.map((_, i) => time.format(now - (volume.buckets.length - 1 - i) * 60000)));
</script>

<div class="ov-vol">
  <div class="ov-vol__head">
    <Text as="span" size="sm">{t('overview.chatVolume')}</Text>
    {#if volume.ok}
      <Text as="span" tone="muted" size="sm">{t('overview.chatVolumeNowPeak', { now: volume.now, peak: volume.peak })}</Text>
    {/if}
  </div>

  {#if hasCurve}
    <AreaSeries
      bars
      {labels}
      height={52}
      values={volume.buckets}
      label={t('overview.chatVolumeChartLabel')}
    />
  {:else}
    <div class="ov-vol__empty"><Text size="sm" tone="muted">{t('overview.chatVolumeUnavailable')}</Text></div>
  {/if}
</div>

<style>
  .ov-vol {
    display: flex;
    flex-direction: column;
    min-width: 0;
  }
  .ov-vol__head {
    display: flex;
    align-items: baseline;
    flex-wrap:wrap;
    justify-content: space-between;
    gap: 12px;
    margin-bottom: 6px;
  }
  .ov-vol__empty {
    margin-top: 18px;
  }
</style>
