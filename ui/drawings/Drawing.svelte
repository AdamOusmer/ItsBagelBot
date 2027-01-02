<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { scopedSvg, type Drawing } from './drawing';

  const scope = $props.id();
  let { art, class: klass, style }: { art: Drawing; class?: string; style?: string } = $props();
</script>

<svg class={klass} {style} viewBox={art.viewBox} fill="none" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
  {@html scopedSvg(art, scope)}
</svg>
