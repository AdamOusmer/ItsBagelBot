<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { getI18n, tModuleFieldOption, type ModuleDef } from '@bagel/kit';
  import StreamScene from '@bagel/ui/drawings/StreamScene.svelte';
  import { stream } from '@bagel/ui/drawings/stream.ts';
  import ConfirmDialog from '@bagel/ui/svelte/ConfirmDialog.svelte';
  import EmptyState from '@bagel/ui/svelte/EmptyState.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Input from '@bagel/ui/svelte/Input.svelte';
  import StatusDot from '@bagel/ui/svelte/StatusDot.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import { giveawayCountdown } from '#lib/channel-giveaway';
  import PublicPageChip from '#lib/components/commands/PublicPageChip.svelte';
  import SettingsRow from '#lib/components/modules/SettingsRow.svelte';
  import AddForm from '#lib/components/shared/AddForm.svelte';
  import type { QueuePlayer } from '#lib/wire/playqueue';
  import type { LiveLine } from './live-line.svelte';
  import PlayingNow from './PlayingNow.svelte';
  import QueueDoors from './QueueDoors.svelte';
  import WaitingList from './WaitingList.svelte';

  let { live, def, random, locked, pageUrl, onBlock }: {
    live: LiveLine;
    def: ModuleDef;
    random: boolean;
    locked: boolean;
    pageUrl: string;
    onBlock: (players: QueuePlayer[]) => void;
  } = $props();

  const { t } = getI18n();
  const line = $derived(live.current);
  const accessField = $derived(def.settings!.find((field) => field.key === 'access')!);
  const choices = $derived((accessField.options ?? []).map((option) => ({
    value: option.value,
    label: tModuleFieldOption(t, def.id, accessField.key, option)
  })));
  const accessLabel = $derived(choices.find((choice) => choice.value === line.access)?.label ?? line.access);
  const closing = $derived(live.open && line.closesAt > 0);
  const status = $derived.by(() => {
    if (!live.open) return t('playQueue.closed');
    if (closing) return t('playQueue.closesIn', { time: giveawayCountdown(line.closesAt, live.now) });
    return t('playQueue.openTo', { group: accessLabel });
  });

  let name = $state('');
  let adding = $state(false);
  let asked = $state<'clear' | 'shuffle'>('clear');
  let asking = $state(false);

  async function add() {
    const typed = name;
    adding = true;
    if (await live.run('add', { name: typed.trim() }) && name === typed) name = '';
    adding = false;
  }

  function ask(command: typeof asked) {
    asked = command;
    asking = true;
  }

  async function confirm() {
    await live.run(asked);
    asking = false;
  }
</script>

<div class="board">
  <section aria-label={t('playQueue.sections.queue')}>
    <div class="queue-head">
      <Heading level={5} as="h2">{t('playQueue.sections.queue')}</Heading>
      <span class="status" role="status" aria-live={closing ? 'off' : 'polite'}>
        <StatusDot tone={live.open ? 'success' : 'neutral'} flat />
        <Text as="span" size="sm">{status}</Text>
      </span>
      <div class="page" class:faded={locked} inert={locked}><PublicPageChip on url={pageUrl} /></div>
      <QueueDoors {live} {choices} {locked} />
    </div>
    {#if line.playing.length || line.total}
      <div class="lineup">
        <PlayingNow {live} {random} {locked} />
        <WaitingList {live} {random} {locked} {onBlock} onAsk={ask} />
      </div>
    {:else}
      <div class="empty">
        <div class="art"><StreamScene art={stream.queue} /></div>
        <EmptyState title={t('playQueue.emptyTitle')} body={t(live.open ? 'playQueue.masterHint' : 'playQueue.emptyBody')} />
      </div>
    {/if}
  </section>

  <SettingsRow title={t('playQueue.addTitle')} help={t('playQueue.addHint')}>
    <AddForm action={t('playQueue.add')} busy={adding} disabled={locked || live.busy || !name.trim()} submit={add}>
      <Input fill bind:value={name} maxlength={40} autocomplete="off" aria-label={t('playQueue.addName')} placeholder={t('playQueue.addName')} />
    </AddForm>
  </SettingsRow>
</div>

<ConfirmDialog
  open={asking}
  title={t(`playQueue.${asked}Title`)}
  body={t(`playQueue.${asked}Body`)}
  confirmLabel={t(`playQueue.${asked}`)}
  cancelLabel={t('common.cancel')}
  tone={asked === 'clear' ? 'danger' : 'neutral'}
  busy={live.running === asked}
  onConfirm={confirm}
  onCancel={() => (asking = false)}
/>

<style>
  .board { container-type: inline-size; min-width: 0; }
  .queue-head { display: flex; flex-wrap: wrap; align-items: center; gap: 14px; }
  .status { display: inline-flex; gap: 8px; align-items: center; }
  .page { margin-inline-start: auto; transition: opacity var(--bb-dur-fast); }
  .faded { opacity: 0; pointer-events: none; }
  .lineup { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); gap: var(--shell-gap); align-items: start; margin-top: 22px; }
  .empty { display: flex; flex-wrap: wrap; align-items: center; justify-content: center; gap: 14px; margin-top: 22px; }
  .art { width: 156px; }
  @container (max-width: 930px) {
    .lineup { grid-template-columns: minmax(0, 1fr); gap: 28px; }
  }
  @container (max-width: 560px) {
    .page { margin-inline-start: 0; }
  }
</style>
