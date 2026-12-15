<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import DashboardAurora from '@bagel/ui/drawings/DashboardAurora.svelte';
  import hills from '@bagel/ui/assets/hills.svg';
</script>

<div class="sky" aria-hidden="true">
  <DashboardAurora full />
  <img class="horizon" src={hills} alt="" />
</div>

<style>
  .sky {
    position: absolute;
    isolation: isolate;
    inset: 0;
    overflow: clip;
    background: var(--bb-black);
  }
  .sky::after {
    content: "";
    position: absolute;
    inset: 0;
    background: linear-gradient(180deg, transparent 8%, rgba(var(--bb-black-rgb), .72) 38%, var(--bb-black) 78%);
    opacity: .36;
  }
  .horizon {
    position: absolute;
    inset: auto 0 0;
    width: 100%;
    height: min(31svh, 27vw);
    mask-image: linear-gradient(transparent, black 42%);
    opacity: .75;
  }
  @media (max-width: 760px) {
    .horizon { width: 164%; left: -32%; height: min(24svh, 46vw); }
  }
</style>
