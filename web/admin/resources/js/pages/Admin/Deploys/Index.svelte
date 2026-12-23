<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import ButtonLink from '@bagel/ui/svelte/ButtonLink.svelte';
  import Divider from '@bagel/ui/svelte/Divider.svelte';
  import PageHead from '@bagel/ui/svelte/PageHead.svelte';
  import Skeleton from '@bagel/ui/svelte/Skeleton.svelte';
  import Stack from '@bagel/ui/svelte/Stack.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import { deferred } from '@bagel/kit/inertia';
  import ActiveRun from '#lib/components/deploys/ActiveRun.svelte';
  import FluxPanel from '#lib/components/deploys/FluxPanel.svelte';
  import RunHistory from '#lib/components/deploys/RunHistory.svelte';
  import StatusStrip from '#lib/components/deploys/StatusStrip.svelte';

  let data = $props();
  const { t } = getI18n();
</script>

<section class="screen active">
  <PageHead compact description={t('admin.deploys.description')}>
    {t('admin.deploys.titlePre')}<em>{t('admin.deploys.titleEm')}</em>
    {#snippet trailing()}
      <ButtonLink variant="primary" href="/deploys/new">{t('admin.deploys.start.cta')}</ButtonLink>
    {/snippet}
  </PageHead>

  <Stack gap={6}>
    <StatusStrip planned={deferred(data.planned)} runs={deferred(data.runs)} />
    <ActiveRun result={deferred(data.runs)} />
    <RunHistory result={deferred(data.runs)} />

    <Divider flush />
    {#await deferred(data.flux)}
      <Skeleton variant="block" height="20rem" />
    {:then flux}
      <FluxPanel {flux} />
    {:catch}
      <AlertBanner tone="danger">{t('admin.deploys.flux.unavailable')}</AlertBanner>
    {/await}
  </Stack>
</section>
