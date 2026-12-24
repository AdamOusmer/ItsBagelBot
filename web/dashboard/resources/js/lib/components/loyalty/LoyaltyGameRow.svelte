<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { invalidateAll } from '$app/navigation';
  import { untrack } from 'svelte';
  import Disclosure from '@bagel/ui/svelte/Disclosure.svelte';
  import SwitchRow from '@bagel/ui/svelte/SwitchRow.svelte';
  import { DISABLED_TRIGGERS_KEY, getI18n, namespaceReplyTemplate, tModuleLabel, tModuleTagline, type ModuleDef, type ModuleReply } from '@bagel/kit';
  import DeckList from '@bagel/ui/svelte/DeckList.svelte';
  import ModuleCommandList from '#lib/components/modules/ModuleCommandList.svelte';
  import ModuleSettingsForm from '#lib/components/modules/ModuleSettingsForm.svelte';
  import ReplyEditor from '#lib/components/modules/ReplyEditor.svelte';
  import ReplyRow from '#lib/components/modules/ReplyRow.svelte';
  import { ModuleDraft, type ModuleSettings } from '#lib/components/modules/module-draft.svelte';

  let { def, settings, loyaltyOn }: { def: ModuleDef; settings: ModuleSettings; loyaltyOn: boolean } = $props();

  const { t } = getI18n();
  const label = $derived(tModuleLabel(t, def));
  const draft = new ModuleDraft({
    id: untrack(() => def.id),
    action: 'gameSettings',
    settings: () => settings,
    allowed: () => loyaltyOn,
    refresh: invalidateAll
  });
  let selectedReply = $state<string | null>(null);
  let message = $state('');

  function openReply(reply: ModuleReply) {
    if (draft.busy) return;
    message = namespaceReplyTemplate(def.id, reply, draft.config[reply.messageKey] ?? '');
    selectedReply = selectedReply === reply.key ? null : reply.key;
  }

  async function saveReply(reply: ModuleReply) {
    const value = namespaceReplyTemplate(def.id, reply, message);
    if (await draft.save(reply.key, { [reply.messageKey]: value })) selectedReply = null;
  }
</script>

<Disclosure summary={label} id={def.id}>
  <SwitchRow
    control="end"
    fitCopy
    label={draft.on ? t('modules.disableAria', { label }) : t('modules.enableAria', { label })}
    hint={tModuleTagline(t, def)}
    hintId={`${def.id}-game-hint`}
    checked={draft.on}
    disabled={!loyaltyOn || draft.busy}
    busy={draft.activeSave === 'module'}
    onCheckedChange={(checked) => draft.save('module', {}, checked)}
  />
  <DeckList plain>
    <ModuleSettingsForm
      {def} config={draft.config}
      modStatus={draft.statuses}
      locked={draft.busy}
      saveSetting={draft.saveSetting}
    />
    {#each def.replies as reply (reply.key)}
      <ReplyRow
        moduleId={def.id}
        {reply}
        message={draft.config[reply.messageKey] ?? ''}
        status={draft.statuses[reply.key] ?? 'idle'}
        expanded={selectedReply === reply.key}
        enabled={reply.enableKey ? draft.replyOn(reply) : undefined}
        disabled={draft.busy}
        onExpand={() => openReply(reply)}
        onToggle={() => reply.enableKey && draft.save(reply.key, { [reply.enableKey]: draft.replyOn(reply) ? 'off' : 'on' })}
      />
      {#if selectedReply === reply.key}
        <ReplyEditor moduleId={def.id} {reply} bind:message busy={draft.activeSave === reply.key}
          onCancel={() => (selectedReply = null)} onSave={() => saveReply(reply)} />
      {/if}
    {/each}
    <ModuleCommandList
      separated
      moduleId={def.id}
      commands={def.commands ?? []}
      headingId={`${def.id}-cmds-h`}
      disabledTriggers={draft.config[DISABLED_TRIGGERS_KEY] ?? ''}
      locked={draft.busy}
      status={draft.statuses['triggers'] ?? 'idle'}
      onDisabledTriggersChange={(next) => void draft.save('triggers', { [DISABLED_TRIGGERS_KEY]: next })}
      replyOn={draft.replyOn}
    />
  </DeckList>
</Disclosure>
