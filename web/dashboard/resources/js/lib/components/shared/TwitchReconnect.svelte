<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { page } from '$app/state';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import ButtonLink from '@bagel/ui/svelte/ButtonLink.svelte';

  let { message, label }: { message: string; label: string } = $props();
</script>

<AlertBanner tone="warning">
  {message}
  {#snippet actions()}
    {#if page.data.twitchReconnectHref}
      <ButtonLink variant="primary" href={page.data.twitchReconnectHref} data-sveltekit-reload>{label}</ButtonLink>
    {/if}
  {/snippet}
</AlertBanner>
