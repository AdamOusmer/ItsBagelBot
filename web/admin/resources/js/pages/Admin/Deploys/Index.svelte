<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import Divider from '@bagel/ui/svelte/Divider.svelte';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import ScenicHeading from '#lib/components/ScenicHeading.svelte';
  import Skeleton from '@bagel/ui/svelte/Skeleton.svelte';
  import Stack from '@bagel/ui/svelte/Stack.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import { deferred } from '@bagel/kit/inertia';
  import StatusStrip from '#lib/components/deploys/StatusStrip.svelte';
  import RunHistory from '#lib/components/deploys/RunHistory.svelte';
  import FluxPanel from '#lib/components/deploys/FluxPanel.svelte';

  let data = $props();
  const { t } = getI18n();
</script>

<section class="screen active">
  <ScenicHeading scene="coast" description={t('admin.deploys.description')}>
    {t('admin.deploys.titlePre')}<em>{t('admin.deploys.titleEm')}</em>
  </ScenicHeading>

  <Stack gap={5}>
    <StatusStrip planned={deferred(data.planned)} runs={deferred(data.runs)} />
    <Divider flush />
    <RunHistory result={deferred(data.runs)} />

    <Divider flush />
    <div class="cluster-slot">
      {#await deferred(data.flux)}
        <div class="cluster-loading" aria-busy="true" aria-label={t('admin.deploys.flux.title')} role="region">
          <Skeleton variant="block" height="100%" />
        </div>
      {:then flux}
        <FluxPanel {flux} />
      {:catch}
        <AlertBanner tone="danger">{t('admin.deploys.flux.unavailable')}</AlertBanner>
      {/await}
    </div>
  </Stack>
</section>

<style>
  .cluster-slot {
    display: grid;
    grid-template: minmax(0, 1fr) / minmax(0, 1fr);
    min-block-size: 35rem;
  }

  .cluster-loading {
    display: grid;
  }

  @media (max-width: 42rem) {
    .cluster-slot {
      min-block-size: 30rem;
    }
  }
</style>
