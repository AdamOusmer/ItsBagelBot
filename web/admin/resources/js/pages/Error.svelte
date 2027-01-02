<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import DashboardAurora from '@bagel/ui/drawings/DashboardAurora.svelte';
  import { ErrorView } from '@bagel/kit';
</script>

<ErrorView appName="Admin" loginHref="/login">
  {#snippet backdrop()}<DashboardAurora full />{/snippet}
</ErrorView>
