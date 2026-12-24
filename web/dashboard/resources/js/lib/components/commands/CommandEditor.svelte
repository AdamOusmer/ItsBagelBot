<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import { onDestroy, onMount, tick } from 'svelte';
  import { prefersReducedMotion } from '@bagel/ui/lib/motion-query';
  import { enhance, type SubmitFunction } from '$app/forms';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Field from '@bagel/ui/svelte/Field.svelte';
  import Label from '@bagel/ui/svelte/Label.svelte';
  import SegmentedControl from '@bagel/ui/svelte/SegmentedControl.svelte';
  import Grid from '@bagel/ui/svelte/Grid.svelte';
  import FieldError from '@bagel/ui/svelte/FieldError.svelte';
  import Input from '@bagel/ui/svelte/Input.svelte';
  import Select from '@bagel/ui/svelte/Select.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import Scroller from '@bagel/ui/svelte/Scroller.svelte';
  import EditorFooter from '@bagel/ui/svelte/EditorFooter.svelte';
  import Switch from '@bagel/ui/svelte/Switch.svelte';
  import {
    PERMS,
    tPerm,
    validateCommand,
    normName,
    COOLDOWN_MAX,
    RESPONSE_MAX_LINES,
    getI18n,
    translateValidationMessage,
    type CommandErrors
  } from '@bagel/kit';
  import Checkbox from '@bagel/ui/svelte/Checkbox.svelte';
  import AliasChips from './AliasChips.svelte';
  import ResponseEditor from './ResponseEditor.svelte';
  import type { SourceDef } from './fetches/FetchSourcePicker.svelte';
  import ChatPreview from './ChatPreview.svelte';
  import { nameConflict } from './name-conflict';
  import type { BoardId } from '#lib/board-storage';
  import { clearDraft, draftRef, flushDraft, saveDraftSoon, type CommandDraft } from './drafts';
  import { focusFirstInvalid } from '@bagel/ui/svelte/forms';

  let {
    draft = $bindable<CommandDraft>(),
    board,
    serverErrors = null as CommandErrors | null,
    status = 'idle' as 'idle' | 'saving' | 'saved' | 'error' | 'conflict',
    dirty = false,
    canSave = true,
    fetchDefs = [],
    fetchKeys = [],
    onFetchDefsChanged,
    onCancel,
    onSubmit,
    liveActive = false,
    onToggleActive,
    customNames = [],
    onOpenExisting
  }: {
    draft: CommandDraft;
    board: BoardId;
    serverErrors?: CommandErrors | null;
    status?: 'idle' | 'saving' | 'saved' | 'error' | 'conflict';
    dirty?: boolean;
    canSave?: boolean;
    fetchDefs?: SourceDef[];
    fetchKeys?: { label: string }[];
    onFetchDefsChanged?: (defs: SourceDef[]) => void;
    onCancel: () => void;
    onSubmit: SubmitFunction;
    liveActive?: boolean;
    onToggleActive?: (next: boolean) => void;
    customNames?: readonly string[];
    onOpenExisting?: (name: string) => void;
  } = $props();

  const busy = $derived(status === 'saving');

  const { t } = getI18n();

  let formEl = $state<HTMLFormElement | null>(null);
  let section = $state('response');
  const sections = $derived([
    { value: 'response', label: t('commandEditor.response') },
    { value: 'access', label: t('commandEditor.access') },
    { value: 'settings', label: t('nav.settings') }
  ]);

  function revealErrors(issues: CommandErrors) {
    if (issues.response) section = 'response';
    else if (issues.allowed_user_id) section = 'access';
    else if (issues.aliases || issues.cooldown) section = 'settings';
    else if (issues.user_cooldown || issues.bump_counter) section = 'settings';
    void focusFirstInvalid(formEl);
  }

  $effect(() => {
    if (serverErrors) revealErrors(serverErrors);
  });

  let aliasDraft = $state('');
  let chips = $state<ReturnType<typeof AliasChips>>();
  let clientErrors = $state<CommandErrors>({});
  const conflict = $derived(nameConflict(draft, customNames));
  const conflictMessage = $derived(
    conflict === null
      ? undefined
      : conflict.kind === 'builtin'
        ? t('commands.errBuiltinName')
        : t('commands.errNameTaken', { name: conflict.name })
  );
  const errors = $derived<CommandErrors>({
    ...(Object.fromEntries(
      Object.entries({ ...(serverErrors ?? {}), ...clientErrors }).map(([field, message]) => [
        field,
        translateValidationMessage(message, t)
      ])
    ) as CommandErrors),
    ...(conflictMessage ? { name: conflictMessage } : {})
  });

  const currentSection = () => formEl?.querySelector<HTMLElement>(':not([hidden]) > .editor-section');

  async function easeSection() {
    if (prefersReducedMotion()) return;
    const previous = currentSection();
    if (!previous) return;
    const before = previous.getBoundingClientRect().height;
    await tick();
    const next = currentSection();
    if (!next || next === previous) return;
    next.getAnimations().forEach((animation) => animation.cancel());
    const after = next.getBoundingClientRect().height;
    const styles = getComputedStyle(next);
    const duration = styles.getPropertyValue('--bb-dur-base').trim();
    next.animate(
      [
        { height: before + 'px', opacity: 0, transform: 'translateY(4px)' },
        { height: after + 'px', opacity: 1, transform: 'none' }
      ],
      {
        duration: parseFloat(duration) * (duration.endsWith('ms') ? 1 : 1000),
        easing: styles.getPropertyValue('--bb-ease-out-expo')
      }
    );
  }

  const withoutPrefix = (value: string) => value.replace(/^\s*!+\s*/, '');

  let nameEl = $state<HTMLInputElement>();
  function setNameEl(node: HTMLInputElement) {
    nameEl = node;
  }
  onMount(() => {
    let frames = 0;
    let raf = 0;
    const settle = () => {
      if (++frames < 3) {
        raf = requestAnimationFrame(settle);
        return;
      }
      if (serverErrors) return;
      const docked = !!formEl?.closest('aside');
      nameEl?.focus({ preventScroll: docked });
      if (docked) formEl?.scrollIntoView({ block: 'nearest', behavior: prefersReducedMotion() ? 'instant' : 'smooth' });
    };
    raf = requestAnimationFrame(settle);
    return () => cancelAnimationFrame(raf);
  });

  // svelte-ignore state_referenced_locally
  const ref = draftRef(board, draft);
  $effect(() => {
    if (dirty || busy) saveDraftSoon(ref, $state.snapshot(draft));
    else clearDraft(ref);
  });
  onDestroy(() => flushDraft(ref));

  const submit: SubmitFunction = (input) => {
    if (busy) return input.cancel();
    chips?.commit();
    input.formData.delete('aliases');
    for (const alias of draft.aliases) input.formData.append('aliases', alias);
    clientErrors = validateCommand({
      name: normName(draft.name),
      aliases: draft.aliases.map(normName).filter(Boolean),
      response: draft.response,
      cooldown: Math.floor(Number(draft.cooldown) || 0),
      userCooldown: Math.floor(Number(draft.user_cooldown) || 0),
      allowedUserId: draft.allowed_user_id.trim(),
      bumpCounter: normName(draft.bump_counter)
    });
    if (conflictMessage || Object.keys(clientErrors).length) {
      input.cancel();
      revealErrors(clientErrors);
      return;
    }
    return onSubmit(input);
  };
</script>

<form method="POST" action="?/save" class="editor-form" novalidate use:enhance={submit} bind:this={formEl}>
  {#if draft.edit}
    <input type="hidden" name="edit" value="1" />
    <input type="hidden" name="original_name" value={draft.originalName} />
  {/if}

  <div class="editor-head">
    <div class="name-row">
      <Label htmlFor="command-name">{t('commandEditor.name')}</Label>
      <Input
        {@attach setNameEl}
        id="command-name"
        name="name"
        mono
        fill
        variant="underline"
        placeholder={withoutPrefix(t('commandEditor.namePlaceholder'))}
        required
        invalid={!!errors.name}
        aria-invalid={errors.name ? 'true' : undefined}
        aria-describedby={errors.name ? 'command-name-err' : undefined}
        bind:value={() => withoutPrefix(draft.name), value => draft.name = withoutPrefix(String(value ?? ''))}
      >
        {#snippet leading()}
          <span class="prefix" aria-hidden="true">!</span>
        {/snippet}
      </Input>
      {#if conflict?.kind === 'taken' && onOpenExisting}
        <Button
          variant="ghost"
          tone="success"
          size="sm"
          onclick={() => conflict?.kind === 'taken' && onOpenExisting?.(conflict.name)}
        >{t('commands.openExisting')}</Button>
      {/if}
    </div>
    <FieldError id="command-name-err" message={errors.name} />
    {#if draft.edit && normName(draft.name) !== draft.originalName}
      <Text as="span" size="xs" tone="muted">{t('commandEditor.renameHint')}</Text>
    {/if}
    <SegmentedControl even plain options={sections} bind:value={section} onValueChange={easeSection} label={t('commands.inspector')} />
  </div>

  <Scroller fill padding="18px 20px 24px" smooth>
    <div hidden={section !== 'response'}>
      <div class="editor-section">
        <div>
          <ResponseEditor
            bind:value={draft.response}
            surface="custom"
            compact
            maxLines={RESPONSE_MAX_LINES}
            required
            invalid={!!errors.response}
            describedby={errors.response ? 'command-response-err' : undefined}
            {fetchDefs}
            {fetchKeys}
            onFetchDefsChanged={onFetchDefsChanged}
          />
          <FieldError id="command-response-err" message={errors.response} />
        </div>
        <ChatPreview name={draft.name} response={draft.response} />
      </div>
    </div>
    <div hidden={section !== 'access'}>
      <div class="editor-section">
        <Field label={t('commandEditor.access')}>
          <Select
            fill
            name="perm" bind:value={draft.perm}
            options={PERMS.map((p) => ({ value: p, label: tPerm(t, p) }))}
          />
        </Field>
        <div class="check">
          {#if draft.edit && onToggleActive}
            <input type="hidden" name="is_active" value={liveActive ? 'on' : ''} />
            <div class="live-active">
              <Text as="span" size="sm">{t('commandEditor.active')}</Text>
              <Switch
                checked={liveActive}
                busy={busy}
                onCheckedChange={() => onToggleActive(!liveActive)}
                label={t('commandEditor.active')}
              />
            </div>
          {:else}
            <Checkbox name="is_active" bind:checked={draft.is_active}>{t('commandEditor.active')}</Checkbox>
          {/if}
        </div>

        <div class="check">
          <Checkbox name="stream_online_only" bind:checked={draft.stream_online_only}>{t('commandEditor.onlyWhileLive')}</Checkbox>
        </div>
        <Field
          label={t('commandEditor.restrictUser')}
          tag={t('common.optional')}
          hint={t('commandEditor.restrictPlaceholder')}
          error={errors.allowed_user_id}
          errorId="command-user-err"
        >
          <Input
            name="allowed_user_id"
            inputmode="numeric"
            invalid={!!errors.allowed_user_id}
            aria-invalid={errors.allowed_user_id ? 'true' : undefined}
            aria-describedby={errors.allowed_user_id ? 'command-user-err' : undefined}
            bind:value={draft.allowed_user_id}
          />
        </Field>
      </div>
    </div>
    <div hidden={section !== 'settings'}>
      <div class="editor-section">
        <Field label={t('commandEditor.altNames')} tag={t('common.optional')}>
          <AliasChips bind:this={chips} bind:aliases={draft.aliases} bind:draft={aliasDraft} commandName={draft.name} />
          {#each draft.aliases as alias}
            <input type="hidden" name="aliases" value={alias} />
          {/each}
          <FieldError message={errors.aliases} />
        </Field>
        <Grid cols={2} gap={3}>
          <Field
            label={t('commandEditor.cooldownS')}
            hint={t('commandEditor.cooldownHint')}
            error={errors.cooldown}
            errorId="command-cooldown-err"
          >
            <Input
              type="number"
              name="cooldown"
              min={0}
              max={COOLDOWN_MAX}
              invalid={!!errors.cooldown}
              aria-invalid={errors.cooldown ? 'true' : undefined}
              aria-describedby={errors.cooldown ? 'command-cooldown-err' : undefined}
              bind:value={draft.cooldown}
            />
          </Field>

          <Field
            label={t('commandEditor.userCooldownS')}
            hint={t('commandEditor.userCooldownHint')}
            error={errors.user_cooldown}
            errorId="command-user-cooldown-err"
          >
            <Input
              type="number"
              name="user_cooldown"
              min={0}
              max={COOLDOWN_MAX}
              invalid={!!errors.user_cooldown}
              aria-invalid={errors.user_cooldown ? 'true' : undefined}
              aria-describedby={errors.user_cooldown ? 'command-user-cooldown-err' : undefined}
              bind:value={draft.user_cooldown}
            />
          </Field>
        </Grid>
        <Field
          label={t('commandEditor.bumpCounter')}
          tag={t('common.optional')}
          hint={t('commandEditor.bumpCounterHint')}
          error={errors.bump_counter}
          errorId="command-bump-counter-err"
        >
          <Input
            name="bump_counter"
            maxlength={64}
            placeholder={t('commandEditor.bumpCounterPlaceholder')}
            invalid={!!errors.bump_counter}
            aria-invalid={errors.bump_counter ? 'true' : undefined}
            aria-describedby={errors.bump_counter ? 'command-bump-counter-err' : undefined}
            bind:value={draft.bump_counter}
          />
        </Field>
      </div>
    </div>
  </Scroller>

  <EditorFooter
    {status}
    {dirty}
    canSave={canSave || !!aliasDraft.trim()}
    saveLabel={draft.edit ? t('commandEditor.saveChanges') : t('commandEditor.create')}
    cancelLabel={t('common.cancel')}
    savingLabel={t('commandEditor.saving')}
    savedLabel={t('commands.saved')}
    errorLabel={t('commands.toastSaveFailed')}
    dirtyLabel={t('commands.unsavedChanges')}
    {onCancel}
  />
</form>

<style>
  .editor-form { scroll-margin-bottom: 88px; display: flex; flex-direction: column; min-height: 0; flex: 1; }
  .editor-head {
    display: grid;
    gap: 12px;
    padding: 0 20px 4px;
  }
  .name-row {
    --input-gap: 0px;
    display: grid;
    grid-template-columns: auto minmax(0, 1fr) auto;
    align-items: center;
    gap: 12px;
  }
  .prefix {
    font: 13px var(--bb-font-mono);
    color: var(--bb-tan-light);
    user-select: none;
  }
  @media (pointer: coarse) {
    .prefix { font-size: 16px; }
  }
  .editor-section {
    display: flex;
    flex-direction: column;
    gap: 20px;
    --field-mb: 0;
    --bb-check-align: center;
  }
  .live-active {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
  }
</style>
