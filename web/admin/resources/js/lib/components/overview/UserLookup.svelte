<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import Button from '@bagel/ui/svelte/Button.svelte';
  import SearchInput from '@bagel/ui/svelte/SearchInput.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';

  const { t } = getI18n();

  let query = $state('');
</script>

<form method="GET" action="/users" aria-label={t('admin.overview.lookupLabel')}>
  <SearchInput fill name="q" bind:value={query} placeholder={t('admin.overview.lookupPlaceholder')} aria-label={t('admin.overview.lookupLabel')} />
  <Button variant="primary" type="submit"><bb-fit>{t('admin.overview.lookupCta')}</bb-fit></Button>
</form>

<style>
  form {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 7rem;
    gap: var(--bb-space-2);
    inline-size: min(100%, 30rem);
  }
</style>
