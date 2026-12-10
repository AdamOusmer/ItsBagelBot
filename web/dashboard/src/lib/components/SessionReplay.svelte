<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import { beforeNavigate } from '$app/navigation';
  import { isReplayRoute, replayStarted, startReplay, type ReplayConfig } from '#lib/session-replay';

  let { config }: { config: ReplayConfig | null | undefined } = $props();

  const leavesReplay = (routeId: string | null): boolean => replayStarted() && !isReplayRoute(routeId);

  beforeNavigate(({ to, cancel, willUnload }) => {
    if (willUnload || !to) return;
    if (!leavesReplay(to.route.id)) return;
    cancel();
    location.assign(to.url);
  });

  $effect(() => {
    if (config) startReplay(config);
  });
</script>
