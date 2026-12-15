<script module lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import FlowIcon from '../flow/FlowIcon.svelte';
  import type { FlowIconName } from '#lib/flow/icons';

  const symbols: Record<string, FlowIconName> = {
    cmd: 'commands', automod: 'moderation',
    timers: 'timer', automations: 'branch', triggers: 'bolt', time: 'clock',
    emoteplay: 'start', personality: 'heart', quotes: 'messageSquare',
    channelpoints: 'gem', stream: 'radio', shoutout: 'send', alerts: 'bell',
    loyalty: 'coins', counters: 'hash', gamble: 'dice', duel: 'swords', raffle: 'ticket',
    queue: 'users', giveaway: 'ticket', govee: 'bulb', songqueue: 'music'
  };
</script>

<script lang="ts">
  let { id, size = 21 }: { id: string; size?: number } = $props();
</script>

<FlowIcon name={symbols[id] ?? 'activity'} {size} />
