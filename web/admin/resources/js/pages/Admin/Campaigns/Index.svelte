<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import PageHead from '@bagel/ui/svelte/PageHead.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import CampaignDraft from '#lib/components/campaigns/CampaignDraft.svelte';
  import CampaignHistory from '#lib/components/campaigns/CampaignHistory.svelte';

  import { page } from '$app/state';
  import { deferred } from '@bagel/kit/inertia';

  let data = $props();
  const form = $derived(page.form);
  const { t } = getI18n();
</script>

<section class="screen active">
  <PageHead compact description={t('admin.campaigns.description')}>
    {t('admin.campaigns.titlePre')}<em>{t('admin.campaigns.titleEm')}</em>
  </PageHead>

  <div class="campaigns">
    <CampaignHistory history={deferred(data.history)} />
    <CampaignDraft result={form} />
  </div>
</section>

<style>
  .campaigns {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(18rem, 32%);
    gap: var(--bb-space-6);
    align-items: start;
  }

  @media (max-width: 1024px) {
    .campaigns { grid-template-columns: minmax(0, 1fr); }
  }
</style>
