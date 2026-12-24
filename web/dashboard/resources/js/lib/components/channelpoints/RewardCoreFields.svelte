<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import Select from '@bagel/ui/svelte/Select.svelte';
  import Field from '@bagel/ui/svelte/Field.svelte';
  import Input from '@bagel/ui/svelte/Input.svelte';
  import ColorPicker from '@bagel/ui/svelte/ColorPicker.svelte';
  import { getI18n } from '@bagel/kit';
  import type { VariableSurface } from '@bagel/kit/variables';
  import ResponseEditor from '#lib/components/commands/ResponseEditor.svelte';
  import ChatPreview from '#lib/components/commands/ChatPreview.svelte';
  import DurationField from '#lib/components/shared/DurationField.svelte';
  import { MAX_REWARD_COOLDOWN, MAX_REWARD_COST, MAX_REWARD_TITLE } from '@bagel/kit/automations/limits';
  import type { RewardCoreDraft, RewardCoreErrors } from '#lib/reward-fields';

  let {
    draft = $bindable<RewardCoreDraft>(),
    errors,
    idPrefix,
    labels,
    afterOptions,
    split = false,
    withReply = true,
    surface,
    defaultReply = '',
    replySamples = {},
    previewTag = ''
  }: {
    draft: RewardCoreDraft;
    errors: RewardCoreErrors;
    idPrefix: string;
    labels: { title: string; cost: string; color: string; cooldown: string; cooldownTag: string; reply?: string; after?: string };
    afterOptions?: { value: string; label: string }[];
    split?: boolean;
    withReply?: boolean;
    surface?: VariableSurface;
    defaultReply?: string;
    replySamples?: Record<string, string>;
    previewTag?: string;
  } = $props();

  const { t } = getI18n();
</script>

{#snippet details()}
  <Field label={labels.title} error={errors.title} errorId="{idPrefix}-title-err">
    <Input
      fill
      invalid={!!errors.title}
      type="text"
      maxlength={MAX_REWARD_TITLE}
      bind:value={draft.title}
      aria-invalid={errors.title ? 'true' : undefined}
      aria-describedby={errors.title ? `${idPrefix}-title-err` : undefined}
      required
    />
  </Field>

  <div class="field-row">
    <div class="field-grow">
      <Field label={labels.cost} error={errors.cost} errorId="{idPrefix}-cost-err">
        <Input
          fill
          invalid={!!errors.cost}
          type="number"
          min={1}
          max={MAX_REWARD_COST}
          bind:value={draft.cost}
          aria-invalid={errors.cost ? 'true' : undefined}
          aria-describedby={errors.cost ? `${idPrefix}-cost-err` : undefined}
          required
        />
      </Field>
    </div>
    <div class="color-field">
      <Field label={labels.color}>
        <ColorPicker bind:value={draft.color} />
      </Field>
    </div>
  </div>

  <Field label={labels.cooldown} tag={labels.cooldownTag} error={errors.cooldown} errorId="{idPrefix}-cooldown-err">
    <DurationField
      bind:value={draft.cooldown}
      min={0}
      max={MAX_REWARD_COOLDOWN}
      label={labels.cooldown}
      invalid={!!errors.cooldown}
      describedby={errors.cooldown ? `${idPrefix}-cooldown-err` : undefined}
    />
  </Field>
{/snippet}

{#snippet reply()}
  {#if withReply && surface}
    <Field label={labels.reply ?? ''} tag={t('common.optional')}>
      <ResponseEditor bind:value={draft.replyMessage} {surface} placeholder={defaultReply} />
    </Field>
    <ChatPreview kind="reply" response={draft.replyMessage || defaultReply} showViewer={false} tag={previewTag} samples={replySamples} />
  {/if}
{/snippet}

{#snippet outcome()}
  {#if afterOptions}
    <Field label={labels.after ?? ''}>
      <Select fill options={afterOptions} bind:value={draft.onRedeem} />
    </Field>
  {/if}
{/snippet}

{#if split}
  <div class="reward-columns">
    <div class="reward-group">
      {@render details()}
      {@render outcome()}
    </div>
    <div class="reward-group">
      {@render reply()}
    </div>
  </div>
{:else}
  {@render details()}
  {@render reply()}
  {@render outcome()}
{/if}

<style>
  .reward-columns { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--shell-gap, 32px); align-items: start; }
  .reward-group { display: grid; grid-template-columns: minmax(0, 1fr); gap: 16px; }
  @container (max-width: 900px) {
    .reward-columns { grid-template-columns: minmax(0, 1fr); gap: 16px; }
  }
  .field-row { display: flex; gap: 12px; align-items: flex-start; }
  .field-grow { flex: 1; min-width: 0; }

  .color-field { flex: none; }

  @media (max-width: 480px) {
    .field-row { flex-direction: column; gap: 12px; }
    .reward-group .field-grow { width: 100%; }
    .color-field { width: 100%; }
  }
</style>
