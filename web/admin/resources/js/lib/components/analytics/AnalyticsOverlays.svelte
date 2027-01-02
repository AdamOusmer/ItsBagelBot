<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import Grid from '@bagel/ui/svelte/Grid.svelte';
  import AnalyticsSection from './AnalyticsSection.svelte';
  import AnalyticsTable from './AnalyticsTable.svelte';
  import AnalyticsRanking from './AnalyticsRanking.svelte';
  import type { AnalyticsView } from '#lib/analytics-page';

  let { overlays }: { overlays?: AnalyticsView['overlays']; } = $props();
</script>

<AnalyticsSection id="overlays">
  <AnalyticsTable id="overlayUsage" table={overlays?.usage} firstColumn="overlay" />
  <Grid cols={3} stackAt="md">
    <AnalyticsRanking id="overlaySections" bars={overlays?.sections} />
    <AnalyticsRanking id="overlayKinds" bars={overlays?.kinds} />
    <AnalyticsRanking id="overlayVariants" bars={overlays?.variants} />
  </Grid>
</AnalyticsSection>
