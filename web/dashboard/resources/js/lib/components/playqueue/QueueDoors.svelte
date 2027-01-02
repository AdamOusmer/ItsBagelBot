<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { getI18n } from '@bagel/kit';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Select from '@bagel/ui/svelte/Select.svelte';
  import type { LiveLine } from './live-line.svelte';

  let { live, choices, locked }: { live: LiveLine; choices: { value: string; label: string }[]; locked: boolean } = $props();

  const { t } = getI18n();
  const open = $derived(live.open);
  const disabled = $derived(locked || live.busy);
  let picked = $state<string | null>(null);
  const access = $derived(picked ?? live.current.access);

  async function openLine() {
    if (await live.run('open', { access: picked ?? '' })) picked = null;
  }
</script>

{#snippet text(label: string)}<bb-fit><span data-fit="">{label}</span></bb-fit>{/snippet}

<div class="doors">
  <div class="door" class:faded={open} inert={open}>
    <Select fill label={t('playQueue.openFor')} aria-label={t('playQueue.openFor')} options={choices} bind:value={() => access, (value) => (picked = value)} disabled={disabled || open} />
    <Button block disabled={disabled || open} busy={live.running === 'open'} onclick={openLine}>{@render text(t('playQueue.openLine'))}</Button>
  </div>
  <div class="door" class:faded={!open} inert={!open}>
    <Button block variant="ghost" disabled={disabled || !open || live.current.closesAt > live.now} onclick={() => live.run('close', { seconds: '60' })}>{@render text(t('playQueue.closeSoon'))}</Button>
    <Button block variant="secondary" disabled={disabled || !open} onclick={() => live.run('close')}>{@render text(t('playQueue.closeNow'))}</Button>
  </div>
</div>

<style>
  .doors { display: grid; width: min(100%, 390px); }
  .door { grid-area: 1 / 1; display: grid; grid-template-columns: minmax(0, 3fr) minmax(0, 2fr); gap: 8px; align-items: center; transition: opacity var(--bb-dur-fast); }
  .faded { opacity: 0; pointer-events: none; }
  @container (max-width: 930px) {
    .doors { width: 100%; }
  }
</style>
