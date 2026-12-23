<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import PageHead from '@bagel/ui/svelte/PageHead.svelte';
  import DeckLayout from '@bagel/ui/svelte/DeckLayout.svelte';
  import InspectorSurface from '@bagel/ui/svelte/InspectorSurface.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import CampaignDraft from '#lib/components/campaigns/CampaignDraft.svelte';
  import CampaignHistory from '#lib/components/campaigns/CampaignHistory.svelte';

  import { page } from '$app/state';
  import { deferred } from '@bagel/kit/inertia';

  let data = $props();
  const form = $derived(page.form);
  const { t } = getI18n();

  const surfaceId = 'campaign-draft-inspector';
  let creating = $state(false);

  function openCreate() {
    creating = true;
  }

  function closeCreate() {
    creating = false;
  }
</script>

<section class="screen active">
  <PageHead compact description={t('admin.campaigns.description')}>
    {t('admin.campaigns.titlePre')}<em>{t('admin.campaigns.titleEm')}</em>
    {#snippet trailing()}
      <Button onclick={openCreate} aria-expanded={creating} aria-controls={creating ? surfaceId : undefined}>
        <Icon name="plus" size={16} />
        <bb-fit><span data-fit>{t('admin.campaigns.newCta')}</span></bb-fit>
      </Button>
    {/snippet}
  </PageHead>

  <DeckLayout easeOpen inspecting={creating} width="380px">
    <CampaignHistory history={deferred(data.history)} />

    <InspectorSurface
      open={creating}
      title={t('admin.campaigns.newTitle')}
      controls={surfaceId}
      closeLabel={t('admin.close')}
      onClose={closeCreate}
    >
      <CampaignDraft result={form} />
    </InspectorSurface>
  </DeckLayout>
</section>
