<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import { untrack } from 'svelte';
  import { enhance, type SubmitFunction } from '$app/forms';
  import { namespaceReplyTemplate } from '@bagel/kit';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Code from '@bagel/ui/svelte/Code.svelte';
  import Field from '@bagel/ui/svelte/Field.svelte';
  import Input from '@bagel/ui/svelte/Input.svelte';
  import Select from '@bagel/ui/svelte/Select.svelte';
  import SwitchRow from '@bagel/ui/svelte/SwitchRow.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import {
    PERMS,
    getI18n,
    tPerm,
    type CommandView,
    type BuiltinCommandDef,
    type Perm
  } from '@bagel/kit';
  import SegmentedControl from '@bagel/ui/svelte/SegmentedControl.svelte';
  import TextLink from '@bagel/ui/svelte/TextLink.svelte';
  import { page } from '$app/state';
  import PremiumMark from '#lib/components/shared/PremiumMark.svelte';
  import { premiumSwitchLocked } from '#lib/components/shared/premium-lock';
  import ChatPreview from './ChatPreview.svelte';
  import ResponseEditor from './ResponseEditor.svelte';

  let {
    command,
    def,
    toggleSubmit,
    replySubmit,
    accessSubmit,
    busy = false
  }: {
    command: CommandView;
    def: BuiltinCommandDef;
    toggleSubmit: SubmitFunction;
    replySubmit?: SubmitFunction;
    accessSubmit: SubmitFunction;
    busy?: boolean;
  } = $props();

  const { t } = getI18n();
  const c = $derived(command);
  const locked = $derived(premiumSwitchLocked(def.premium, command.is_active, page.data));

  let section = $state('response');
  const sections = $derived([
    { value: 'response', label: t('commandEditor.response') },
    { value: 'access', label: t('builtinInspector.access') },
    { value: 'usage', label: t('builtinInspector.usage') }
  ]);

  let message = $state(untrack(() => namespaceReplyTemplate(def.id, def, command.response)));
  const currentAccess = $derived((command.perm ?? def.defaultPerm) as Perm);
  let access = $state(untrack(() => currentAccess));
  let savedAccess = $state(untrack(() => currentAccess));
  $effect(() => {
    if (currentAccess !== savedAccess) adoptServerAccessUnlessEdited(currentAccess);
  });

  function adoptServerAccessUnlessEdited(next: Perm) {
    if (access === savedAccess) access = next;
    savedAccess = next;
  }

  const rehearsalSamples = $derived(Object.fromEntries((def.tokens ?? []).map((tk) => [tk.name, tk.sample])));
  const effectiveMessage = $derived(message.trim() ? message : def.preview);
  const saveReply: SubmitFunction = (input) => {
    message = namespaceReplyTemplate(def.id, def, message);
    input.formData.set('reply', message);
    return replySubmit?.(input);
  };
</script>

<div class="editor builtin">
  <form class="toggle-row" method="POST" action="?/toggleBuiltin" use:enhance={toggleSubmit}>
    <input type="hidden" name="name" value={c.name} />
    <input type="hidden" name="is_active" value={c.is_active ? '' : 'on'} />
    <span class="toggle-main"><SwitchRow
      control="end"
      type="submit"
      checked={c.is_active}
      label={t('builtinInspector.enabled')}
      hint={t('builtinInspector.enabledHelp')}
      hintId="builtin-enabled-hint"
      switchLabel={t('commandRow.toggleAria', { name: c.name })}
      disabled={locked}
    /></span>
    {#if def.premium}<span class="premium"><PremiumMark /></span>{/if}
  </form>
  <SegmentedControl even class="bb-tabs--plain" options={sections} bind:value={section} label={t('commands.inspector')} />
  <div hidden={section !== 'response'}>
    {#if def.editable && replySubmit}
      <form class="reply-form" method="POST" action="?/saveBuiltinReply" use:enhance={saveReply}>
        <input type="hidden" name="name" value={c.name} />
        <Field label={t('builtinInspector.replyMessage')} hint={t('builtinInspector.replyHint')}>
          <ResponseEditor compact name="reply" bind:value={message} surface={{ builtin: def.id }} placeholder={def.preview} />
        </Field>
        <ChatPreview
          kind="reply"
          dynamic={false}
          name={def.id}
          args={def.previewArgs ?? ''}
          response={effectiveMessage}
          samples={rehearsalSamples}
        />
        <div class="reply-actions">
          <Button variant="primary" type="submit" disabled={busy}>
            {t('builtinInspector.saveReply')}
          </Button>
        </div>
      </form>
    {:else}
      <Field label={t('builtinInspector.preview')}>
        <ChatPreview kind="reply" dynamic={false} name={def.id} args={def.previewArgs ?? ''} response={def.preview} samples={rehearsalSamples} />
      </Field>
    {/if}
  </div>
  <div hidden={section !== 'access'}>
    <div class="field-row">
      <form class="access-form" method="POST" action="?/saveBuiltinAccess" use:enhance={accessSubmit}>
        <input type="hidden" name="name" value={c.name} />
        <Field label={t('builtinInspector.access')}>
          <Select
            fill
            name="perm"
            bind:value={access}
            options={PERMS.map((p) => ({ value: p, label: tPerm(t, p) }))}
          />
        </Field>
        <div class="access-save">
          <Button variant="primary" type="submit" disabled={busy || access === (c.perm ?? def.defaultPerm)}>
            {t('builtinInspector.saveAccess')}
          </Button>
        </div>
      </form>
      <Field label={t('builtinInspector.cooldown')}>
        <Input readonly mono fill value={`${c.cooldown ?? def.defaultCooldown}s`} />
      </Field>
    </div>
  </div>
  <div hidden={section !== 'usage'}>
    <div class="desc">
      <Text size="sm" tone="muted">{def.description}</Text>
      {#if def.settingsHref}<TextLink href={def.settingsHref} label={t('builtinInspector.openSettings')} />{/if}
    </div>

    <Field label={t('builtinInspector.usage')}>
      <ul class="usage">
        {#each def.usage as u}<li><Code>{u}</Code></li>{/each}
      </ul>
    </Field>
  </div>
</div>

<style>
  .editor {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 20px;
    padding: 0 4px 8px;
    font-family: var(--bb-font-body);
  }

  .toggle-row { display: flex; align-items: center; gap: var(--bb-space-2); }
  .toggle-main { flex: 1; min-width: 0; }
  .premium { flex: none; }

  .desc { display: flex; flex-direction: column; align-items: flex-start; gap: 6px; margin-bottom: 16px; }

  .reply-form { margin-bottom: 16px; }
  .reply-actions { display: flex; justify-content: flex-end; margin-top: 12px; }
  @media (max-width: 480px) {
    .reply-actions { --btn-w: 100%; --btn-justify: center; --btn-min-h: 44px; }
  }

  .field-row {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 12px;
    --field-mb: 0;
  }
  .access-form { display: flex; flex-direction: column; gap: 8px; }
  .access-save { align-self: flex-end; }

  .usage {
    list-style: none;
    margin: 0;
    padding: 0;
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
</style>
