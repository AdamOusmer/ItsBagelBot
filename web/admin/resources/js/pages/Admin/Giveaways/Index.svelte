<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import PageHead from '@bagel/ui/svelte/PageHead.svelte';
  import Divider from '@bagel/ui/svelte/Divider.svelte';
  import Stack from '@bagel/ui/svelte/Stack.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import GiveawayDraft from '#lib/components/giveaways/GiveawayDraft.svelte';
  import GiveawayHistory from '#lib/components/giveaways/GiveawayHistory.svelte';

  import { page } from '$app/state';
  import { deferred } from '@bagel/kit/inertia';

  let data = $props();
  const form = $derived(page.form);
  const { t } = getI18n();
</script>

<section class="screen active">
  <PageHead compact description={t('admin.giveaways.description')}>
    {t('admin.giveaways.titlePre')}<em>{t('admin.giveaways.titleEm')}</em>
  </PageHead>

  <Stack gap={5}>
    <GiveawayHistory history={deferred(data.history)} />
    <Divider flush />
    <GiveawayDraft result={form} />
  </Stack>
</section>
