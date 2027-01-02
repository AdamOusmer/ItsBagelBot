<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import StudioScene from '@bagel/ui/svelte/StudioScene.svelte';

  import lake from '@bagel/kit/components/billing/lake.svg?url';
</script>

<div class="night aurora-lake" aria-hidden="true">
  <div class="lights"><StudioScene auroraOnly /></div>
  <img class="lake" src={lake} alt="" />
</div>

<style>
  :global(#main-content:has(.aurora-lake)) { container-type: inline-size; }
  .night {
    position: absolute;
    top: calc(-1 * var(--bb-topbar-height) - 12px);
    height: var(--lake-height, clamp(350px, 61svh, 700px));
    left: 50%;
    width: 100cqw;
    transform: translateX(-50%);
    overflow: hidden;
    pointer-events: none;
    z-index: -1;
    background: linear-gradient(#0e131c, #1b353e 72%, var(--bb-bg-0));
    mask-image: linear-gradient(black 53%,transparent 100%);
  }
  .lights { position: absolute; inset: -5% 13% 9% 38%; isolation: isolate; }
  .lake { position: absolute; inset: 0; width: 100%; height: 100%; }
  .night::after {
    content: '';
    position: absolute;
    inset: 0;
    background:
      linear-gradient(0deg, rgba(var(--bb-black-rgb), .85), transparent 44%),
      linear-gradient(90deg, #101219e6, #11151d70 30%, transparent 62%),
      radial-gradient(ellipse 22% 42% at 53% 62%, #10131bf2 8%, #10131b94 46%, transparent);
  }
  @media (max-width: 760px) {
    .lights { inset: -5% 5% 22% 16%; }
    .night { height: 49svh; }
    .lake { width: 170%; left: -47%; }
    .night::after { background: linear-gradient(0deg, #101219eb 14%, transparent 51%, #11141c91 72%, transparent); }
  }
</style>
