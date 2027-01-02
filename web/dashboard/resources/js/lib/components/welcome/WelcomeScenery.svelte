<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import DashboardAurora from '@bagel/ui/drawings/DashboardAurora.svelte';
  import hills from '@bagel/ui/assets/hills.svg';
</script>

<div class="setup-sky" aria-hidden="true">
  <DashboardAurora full />
  <img class="setup-horizon" src={hills} alt="" />
</div>
