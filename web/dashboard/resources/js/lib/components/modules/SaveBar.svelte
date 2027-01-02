<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import { getI18n } from '@bagel/kit';

  let { label, dirty, busy, disabled = false }: { label: string; dirty: boolean; busy: boolean; disabled?: boolean } = $props();

  const { t } = getI18n();
</script>

<div class="save">
  {#if dirty}<Text size="sm" tone="muted">{t('spotify.unsavedChanges')}</Text>{/if}
  <Button variant="secondary" type="submit" {busy} disabled={disabled || !dirty}>{label}</Button>
</div>

<style>
  .save { display: flex; align-items: center; justify-content: end; gap: 16px; margin-top: 24px; }
</style>
