<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { getI18n } from '@bagel/kit';
  import CopySurface from '@bagel/ui/svelte/CopySurface.svelte';
  import Tag from '@bagel/ui/svelte/Tag.svelte';
  import type { TagTone } from '@bagel/ui/lib/tone';
  import type { QueuePlayer, QueueRole } from '#lib/wire/playqueue';

  let { player, large = false }: { player: QueuePlayer; large?: boolean } = $props();

  const { t } = getI18n();
  const ROLE_TONE: Readonly<Record<QueueRole, TagTone>> = { follower: 'quiet', sub: 'paid', vip: 'vip', mod: 'free' };
</script>

<span class="identity">
  <span class="name" class:large>
    <span>{player.name}</span>
    {#if player.role}<Tag tone={ROLE_TONE[player.role]}>{t(`playQueue.role.${player.role}`)}</Tag>{/if}
    {#if player.guest}<Tag tone="quiet">{t('playQueue.guest')}</Tag>{/if}
  </span>
  {#if player.note}
    <span class="note">
      <CopySurface variant="chip" wrap text={player.note} aria-label={t('playQueue.copyNote', { name: player.name })}>
        {#snippet children(copied)}{copied ? t('common.copied') : player.note}{/snippet}
      </CopySurface>
    </span>
  {/if}
</span>

<style>
  .identity { display: grid; gap: 6px; justify-items: start; min-width: 0; overflow-wrap: anywhere; }
  .name { display: inline-flex; flex-wrap: wrap; align-items: baseline; gap: 4px 10px; font: 600 15px/1.35 var(--bb-font-body); }
  .large { font: 500 clamp(20px, 2cqw, 26px)/1.16 var(--bb-font-display); }
  .note { margin-inline-start: -13px; }
</style>
