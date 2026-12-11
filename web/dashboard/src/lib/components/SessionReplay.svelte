<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import { startReplay, type ReplayConfig } from '#lib/session-replay';

  let { config }: { config: ReplayConfig | null | undefined } = $props();

  $effect(() => {
    if (config) startReplay(config);
  });
</script>
