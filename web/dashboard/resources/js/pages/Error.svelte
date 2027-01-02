<!-- Copyright (c) 2026 Adam Ousmer. All rights reserved. Proprietary. No license granted. See LICENSE.md. -->
<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import '@bagel/kit/styles/ui-console.css';
  import { goto } from '$app/navigation';
  import { page } from '$app/state';
  import { ErrorView } from '@bagel/kit';
  import DashboardAurora from '@bagel/ui/drawings/DashboardAurora.svelte';
  import { errorTarget } from '#lib/error-routes';

  $effect(() => {
    const target = errorTarget(page.url, page.status);
    if (target) void goto(target, { replaceState: true });
  });
</script>

<ErrorView appName="Dashboard" loginHref="/login">
  {#snippet backdrop()}<DashboardAurora full />{/snippet}
</ErrorView>
