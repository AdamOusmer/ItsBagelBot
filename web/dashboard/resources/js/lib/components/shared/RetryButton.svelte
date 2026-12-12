<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import { invalidateAll } from '$app/navigation';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';

  const { t } = getI18n();

  let { label }: { label?: string } = $props();

  let busy = $state(false);

  async function retry() {
    if (busy) return;
    busy = true;
    await invalidateAll().catch(() => {});
    busy = false;
  }
</script>

<Button variant="secondary" type="button" {busy} onclick={retry}>{label ?? t('overview.retry')}</Button>
