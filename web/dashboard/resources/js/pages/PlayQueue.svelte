<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { invalidate } from '$app/navigation';
  import { page } from '$app/state';
  import { getI18n, MasterToggle, moduleDef, tModuleLabel } from '@bagel/kit';
  import { playQueueHref } from '@bagel/kit/site-links';
  import BlockedViewers from '#lib/components/modules/BlockedViewers.svelte';
  import ModuleChat from '#lib/components/modules/ModuleChat.svelte';
  import ModulePageHead from '#lib/components/modules/ModulePageHead.svelte';
  import ModuleSections from '#lib/components/modules/ModuleSections.svelte';
  import { ModuleDraft } from '#lib/components/modules/module-draft.svelte';
  import QueueBoard from '#lib/components/playqueue/QueueBoard.svelte';
  import QueueReward from '#lib/components/playqueue/QueueReward.svelte';
  import QueueSettings from '#lib/components/playqueue/QueueSettings.svelte';
  import { LiveLine } from '#lib/components/playqueue/live-line.svelte';
  import PageNotice from '#lib/components/shared/PageNotice.svelte';
  import type { PageData } from '#lib/wire/playqueue';

  let data: PageData = $props();

  const { t } = getI18n();
  const def = moduleDef('queue')!;
  const label = $derived(tModuleLabel(t, def));
  const refreshSettings = () => invalidate('playqueue:settings');
  const refreshReward = () => invalidate('playqueue:reward');

  const draft = new ModuleDraft({
    id: def.id,
    action: 'patch',
    settings: () => ({ enabled: data.enabled, config: data.config, revision: data.revision }),
    refresh: refreshSettings
  });
  const live = new LiveLine(() => data.line);

  let section = $state('queue');
  const sections = $derived([
    { value: 'queue', label: t('playQueue.sections.queue'), count: live.current.total },
    { value: 'rules', label: t('playQueue.sections.rules') },
    { value: 'priority', label: t('playQueue.sections.priority') },
    { value: 'blocked', label: t('playQueue.sections.blocked') },
    { value: 'commands', label: t('nav.commands') }
  ]);
  const group = (key: 'access' | 'game' | 'turns' | 'details' | 'order') => ({
    title: t(`playQueue.rules.${key}`),
    help: t(`playQueue.rules.${key}Help`)
  });
  const rules = $derived([
    { ...group('access'), icon: 'users' as const, fields: ['access', 'followDays', 'accountDays'] },
    { ...group('game'), icon: 'gamepad' as const, fields: ['partySize', 'gameMinutes', 'maxSize'] },
    { ...group('turns'), icon: 'repeat' as const, fields: ['maxGames', 'restMinutes'] },
    { ...group('details'), icon: 'messageSquare' as const, fields: ['notes', 'notePrompt'] }
  ]);
  const priority = $derived([{ ...group('order'), icon: 'list' as const, fields: ['order', 'priority'] }]);

  const locked = $derived(!draft.on || data.degraded || live.current.degraded);
  const random = $derived(draft.config.order === 'random');
  const channel = $derived(page.data.delegateOf ? page.data.delegateLogin : page.data.login);
  const notice = $derived(data.degraded ? t('playQueue.settingsUnavailable') : t('playQueue.lineUnavailable'));

  async function editBlocked(action: 'block' | 'unblock', fields: Record<string, string>): Promise<boolean> {
    const done = await live.run(action, fields);
    if (done) await refreshSettings();
    return done;
  }
</script>

<svelte:head><title>{label}</title></svelte:head>

{#snippet master()}
  <div class="master">
    <MasterToggle
      enabled={draft.on}
      onToggle={(on) => draft.save('module', {}, on)}
      busy={draft.busy}
      label={t('playQueue.master')}
      hint={t('playQueue.masterHint')}
    />
  </div>
{/snippet}

<ModuleSections {label} {sections} bind:section>
  {#snippet head()}
    <ModulePageHead id={def.id} trailing={data.degraded ? undefined : master}>{label}</ModulePageHead>
  {/snippet}
  {#snippet notices()}
    <PageNotice tone="warning" visible={data.degraded || live.current.degraded}>{notice}</PageNotice>
  {/snippet}

  <div hidden={section !== 'queue'}>
    <QueueBoard {live} {def} {random} {locked} pageUrl={playQueueHref(channel ?? '')}
      onBlock={(players) => void editBlocked('block', { entries: JSON.stringify(players.map(({ id, name }) => ({ id, n: name }))) })} />
  </div>

  <div hidden={section !== 'rules'}>
    <QueueSettings {def} {draft} saveKey="rules" groups={rules} locked={data.degraded} />
  </div>

  <div hidden={section !== 'priority'}>
    <QueueSettings {def} {draft} saveKey="priority" groups={priority} locked={data.degraded} />
    <QueueReward reward={data.reward} disabled={data.degraded} refresh={refreshReward} />
  </div>

  <div hidden={section !== 'blocked'}>
    <BlockedViewers
      viewers={data.blocked}
      busy={data.degraded || live.busy}
      labels={{
        title: t('playQueue.blockedTitle'),
        help: t('playQueue.blockedHint'),
        name: t('playQueue.blockedName'),
        empty: t('playQueue.blockedEmpty'),
        add: t('playQueue.block'),
        remove: t('playQueue.unblock')
      }}
      onAdd={(name) => editBlocked('block', { name })}
      onRemove={(viewer) => void editBlocked('unblock', { player: viewer.id })}
    />
  </div>

  <div hidden={section !== 'commands'}>
    <ModuleChat {def} {draft} disabled={data.degraded} />
  </div>
</ModuleSections>

<style>
  .master { width: min(100cqw, 390px); }
  @container (max-width: 930px) {
    .master { width: min(100cqw, 320px); }
  }
  @container (max-width: 700px) {
    .master { width: min(100cqw, 390px); }
  }
</style>
