<script module lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import RootLayout from '../../../layouts/RootLayout.svelte';

  export const layout = RootLayout;
</script>

<script lang="ts">
  import { deferred } from '@bagel/kit/inertia';
  import ShipFlow from '#lib/components/deploys/ShipFlow.svelte';
  import type { DeployPlanResult } from '#lib/deploys/types';

  let data: { locale: string; planned?: DeployPlanResult } = $props();

  $effect(() => {
    document.documentElement.lang = data.locale;
  });
</script>

<ShipFlow initialPlan={deferred(data.planned)} />
