<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import Drawing from './Drawing.svelte';
  import { panoramas, type Landscape } from './panoramas';

  let { scene }: { scene: Landscape } = $props();
</script>

<div class="panorama" aria-hidden="true">
  <div class="frame">
    <Drawing art={panoramas[scene]} style="display:block;width:100%" />
  </div>
</div>

<style>
  .panorama {
    position: absolute;
    inset: calc(-84px - var(--gutter, 28px) - env(safe-area-inset-top, 0px)) auto 0 50%;
    transform: translateX(-50%);
    width: 100cqw;
    z-index: -1;
    overflow: hidden;
    pointer-events: none;
    background: var(--bb-black);
    mask-image: linear-gradient(black 76%, transparent);
  }
  .frame {
    position: absolute;
    width: clamp(68rem, 100%, 100rem);
    bottom: 0;
    left: 77%;
    transform: translateX(-77%);
    mask-image: linear-gradient(90deg, transparent, black 12% 92%, transparent);
  }
  .panorama::after {
    content: '';
    position: absolute;
    inset: 0;
    background: linear-gradient(90deg, var(--bb-sunset-shade) 32%, transparent 69%),
      linear-gradient(var(--bb-black), transparent 42%);
  }
  @container (max-width: 42rem) {
    .frame { left: 83%; width: 60rem; }
    .panorama::after {
      background: linear-gradient(90deg, var(--bb-black), color-mix(in srgb, var(--bb-black) 84%, transparent) 60%, transparent 77%),
        linear-gradient(var(--bb-black) 22%, transparent 46%);
    }
  }
</style>
