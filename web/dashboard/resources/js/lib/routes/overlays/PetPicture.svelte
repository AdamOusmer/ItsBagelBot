<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  let { src, size }: { src: string; size: string } = $props();
  let failed = $state('');
</script>

<img {src} alt="" width="320" height="320" style:inline-size={size} class:missing={failed === src}
  onerror={() => failed = src} />

<style>
  img { display: block; block-size: auto; aspect-ratio: 1; object-fit: contain; }
  .missing { visibility: hidden; }
</style>
