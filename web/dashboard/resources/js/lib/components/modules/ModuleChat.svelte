<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { beforeNavigate, goto } from '$app/navigation';
  import {
    commandReplies, DISABLED_TRIGGERS_KEY, getI18n, namespaceReplyTemplate, tModuleLabel, tModuleReplyPart,
    type ModuleCommandInfo, type ModuleDef, type ModuleReply
  } from '@bagel/kit';
  import ConfirmDialog from '@bagel/ui/svelte/ConfirmDialog.svelte';
  import DeckLayout from '@bagel/ui/svelte/DeckLayout.svelte';
  import DeckList from '@bagel/ui/svelte/DeckList.svelte';
  import InspectorSurface from '@bagel/ui/svelte/InspectorSurface.svelte';
  import Scroller from '@bagel/ui/svelte/Scroller.svelte';
  import { createDiscardGuard } from '@bagel/ui/svelte/discard-guard';
  import { toast } from '@bagel/ui/svelte/toast';
  import ModuleCommandList from './ModuleCommandList.svelte';
  import type { ModuleDraft } from './module-draft.svelte';
  import ReplyEditor from './ReplyEditor.svelte';
  import ReplyList from './ReplyList.svelte';

  let { def, draft, disabled }: { def: ModuleDef; draft: ModuleDraft; disabled: boolean } = $props();

  const { t } = getI18n();

  let selected = $state<ModuleReply | null>(null);
  let message = $state('');

  const locked = $derived(disabled || draft.busy);
  const saved = (reply: ModuleReply) => namespaceReplyTemplate(def.id, reply, draft.config[reply.messageKey] ?? '');
  const linked = $derived(def.commands?.find((command) => commandReplies(def, command).some(({ key }) => key === selected?.key)));

  const close = () => { selected = null; };
  const discard = createDiscardGuard(() => selected !== null && message !== saved(selected));

  function open(reply: ModuleReply) {
    if (disabled) return;
    discard.guard(() => {
      message = saved(reply);
      selected = selected?.key === reply.key ? null : reply;
    });
  }

  function openCommand(command: ModuleCommandInfo) {
    if (linked === command) discard.guard(close);
    else open(commandReplies(def, command)[0]);
  }

  beforeNavigate((nav) => {
    if (!nav.to || selected === null || message === saved(selected)) return;
    nav.cancel();
    const { href } = nav.to.url;
    discard.guard(() => {
      close();
      void goto(href);
    });
  });

  async function save(reply: ModuleReply) {
    message = namespaceReplyTemplate(def.id, reply, message);
    if (await draft.save(reply.key, { [reply.messageKey]: message })) {
      toast('success', t('modules.saved', { label: tModuleLabel(t, def) }));
    }
  }
</script>

<DeckLayout easeOpen inspecting={selected !== null}>
  <DeckList plain>
    <ReplyList
      {def}
      config={draft.config}
      statuses={draft.statuses}
      selected={selected?.key ?? null}
      {locked}
      replyOn={draft.replyOn}
      onOpen={open}
      onToggle={(reply) => reply.enableKey && void draft.save(reply.key, { [reply.enableKey]: draft.replyOn(reply) ? 'off' : 'on' })}
    />
    <ModuleCommandList
      separated
      moduleId={def.id}
      commands={def.commands ?? []}
      headingId={`${def.id}-cmds-h`}
      expanded={linked?.trigger ?? null}
      expandable={(command) => commandReplies(def, command).length > 0}
      onExpand={openCommand}
      disabledTriggers={draft.config[DISABLED_TRIGGERS_KEY] ?? ''}
      {locked}
      status={draft.statuses['triggers'] ?? 'idle'}
      onDisabledTriggersChange={(next) => void draft.save('triggers', { [DISABLED_TRIGGERS_KEY]: next })}
      replyOn={draft.replyOn}
    />
  </DeckList>

  {#if selected}
    {@const reply = selected}
    <InspectorSurface
      open
      title={tModuleReplyPart(t, def.id, reply, 'label')}
      controls={`${def.id}-reply-editor`}
      style="--bb-chat-entry: none"
      closeLabel={t('modules.closeEditor')}
      onClose={() => discard.guard(close)}
    >
      <Scroller fill padding="16px" smooth>
        {#key reply.key}
          <ReplyEditor moduleId={def.id} {reply} bind:message busy={draft.busy}
            onCancel={() => discard.guard(close)} onSave={() => save(reply)} />
        {/key}
      </Scroller>
    </InspectorSurface>
  {/if}
</DeckLayout>

<ConfirmDialog
  open={discard.open}
  title={t('modules.discardTitle')}
  body={t('modules.discardBody')}
  confirmLabel={t('modules.discard')}
  cancelLabel={t('modules.keepEditing')}
  onCancel={discard.cancel}
  onConfirm={discard.confirm}
  tone="danger"
/>
