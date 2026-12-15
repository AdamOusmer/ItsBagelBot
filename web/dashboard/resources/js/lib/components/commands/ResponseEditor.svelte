<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import { untrack, type Snippet } from 'svelte';
  import { page } from '$app/state';
  import VisuallyHidden from '@bagel/ui/svelte/VisuallyHidden.svelte';
  import '@bagel/ui/styles/elements/collapse.css';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import IconButton from '@bagel/ui/svelte/IconButton.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import TextLink from '@bagel/ui/svelte/TextLink.svelte';
  import Textarea from '@bagel/ui/svelte/Textarea.svelte';
  import { RESPONSE_MAX, getI18n, moduleDef, tModuleLabel } from '@bagel/kit';
  import { requiredModuleVariables } from '@bagel/kit/variables';
  import type { VariableSurface } from '@bagel/kit/variables';
  import VariablePalette from '#lib/components/variables/VariablePalette.svelte';
  import type { SourceDef } from '#lib/components/commands/fetches/FetchSourcePicker.svelte';
  import { splitPastedLines } from '#lib/components/commands/response-lines';

  const i18n = getI18n();
  const uid = $props.id();
  const WARN_RATIO = 0.9;
  const capId = `${uid}-cap`;
  const countId = (i: number) => `${uid}-count-${i}`;

  let {
    value = $bindable(''),
    name = 'response',
    surface,
    placeholder,
    invalid = false,
    describedby,
    required = false,
    maxLines = 1,
    compact = false,
    maxlength,
    fetchDefs = [],
    fetchKeys = [],
    onFetchDefsChanged,
    extraActions,
    onblur
  }: {
    value: string;
    name?: string;
    surface: VariableSurface;
    placeholder?: string;
    invalid?: boolean;
    describedby?: string;
    required?: boolean;
    maxLines?: number;
    compact?: boolean;
    maxlength?: number;
    fetchDefs?: SourceDef[];
    fetchKeys?: { label: string }[];
    onFetchDefsChanged?: (defs: SourceDef[]) => void;
    extraActions?: Snippet<[(token: string) => void]>;
    onblur?: () => void;
  } = $props();

  const requiredModules = $derived(surface === 'custom' || surface === 'timer' ? requiredModuleVariables(value) : []);
  const moduleLink = (id: string) => moduleDef(id)?.href ?? (moduleDef(id) ? `/modules/${id}` : '/commands');
  const parentModule = (id: string) => { const parent = moduleDef(id)?.parent; return parent ? moduleDef(parent) : undefined; };

  const moduleFlags = $derived(page.data.moduleFlags as Record<string, boolean> | undefined);

  let fields = $state(value.split(/\r\n|\r|\n/));
  let areas = $state<(HTMLTextAreaElement | undefined)[]>([]);
  let focused = $state(0);
  let paletteOpen = $state(false);
  const paletteId = `${uid}-palette`;
  const hintId = `${uid}-hint`;
  const single = $derived(compact && fields.length === 1);
  const linesHint = $derived(i18n.t('commandEditor.linesHint', { max: String(maxLines) }));

  $effect(() => {
    value = fields.join('\n');
  });

  type Level = 'ok' | 'warn' | 'over';
  const levelOf = (len: number): Level => (len > RESPONSE_MAX ? 'over' : len >= RESPONSE_MAX * WARN_RATIO ? 'warn' : 'ok');
  const COUNT_TONE = { ok: 'muted', warn: 'accent', over: 'danger' } as const;
  const capped = $derived(fields.length >= maxLines);
  const cappedLabel = $derived(i18n.t('commandEditor.linesCapped', { n: String(fields.length), max: String(maxLines) }));

  let announcement = $state('');
  let levels: Level[] = [];

  function announce(message: string) {
    announcement = '';
    setTimeout(() => (announcement = message), 60);
  }

  $effect(() => {
    const next = fields.map((f) => levelOf(f.length));
    untrack(() => {
      const crossed = next.findIndex((l, i) => l !== 'ok' && l !== (levels[i] ?? 'ok'));
      levels = next;
      if (crossed < 0) return;
      const key = next[crossed] === 'over' ? 'commandEditor.lineOver' : 'commandEditor.lineNear';
      announce(i18n.t(key, { n: String(crossed + 1), len: String(fields[crossed].length), max: String(RESPONSE_MAX) }));
    });
  });

  const describedFor = (i: number) => [describedby, countId(i)].filter(Boolean).join(' ');

  export function insert(token: string) {
    const i = Math.min(focused, fields.length - 1);
    const el = areas[i];
    const cur = fields[i] ?? '';
    const start = el?.selectionStart ?? cur.length;
    const end = el?.selectionEnd ?? cur.length;
    fields[i] = cur.slice(0, start) + token + cur.slice(end);
    queueMicrotask(() => {
      el?.focus();
      const pos = start + token.length;
      el?.setSelectionRange(pos, pos);
    });
    announce(i18n.t('commandEditor.inserted', { token }));
  }

  function focusField(i: number) {
    queueMicrotask(() => areas[i]?.focus());
  }

  function rememberArea(event: FocusEvent, i: number) {
    if (event.currentTarget instanceof HTMLTextAreaElement) areas[i] = event.currentTarget;
    focused = i;
  }

  function announceCapped() {
    if (maxLines > 1) announce(cappedLabel);
  }

  function addLine(after: number = fields.length - 1) {
    if (capped) {
      announceCapped();
      return;
    }
    fields.splice(after + 1, 0, '');
    focused = after + 1;
    focusField(focused);
  }

  function removeLine(i: number) {
    fields.splice(i, 1);
    if (fields.length === 0) fields.push('');
    focused = Math.min(i, fields.length - 1);
    focusField(focused);
  }

  function onKeydown(e: KeyboardEvent, i: number) {
    const emptyExtraLine = fields.length > 1 && fields[i] === '';
    if (e.key === 'Enter') {
      e.preventDefault();
      addLine(i);
    } else if (e.key === 'Backspace' && emptyExtraLine) {
      e.preventDefault();
      removeLine(i);
    }
  }

  function onInput(i: number) {
    const v = fields[i];
    if (!/[\r\n]/.test(v)) return;
    const keep = splitPastedLines(v, maxLines - fields.length);
    fields.splice(i, 1, ...keep);
    focused = Math.min(i + keep.length - 1, fields.length - 1);
  }

  const fieldPlaceholder = (i: number) =>
    i === 0 ? (placeholder ?? i18n.t('commandEditor.responsePlaceholder')) : i18n.t('commandEditor.linePlaceholder');
</script>

{#snippet count(i: number)}
  <Text as="span" size="xs" mono tone={COUNT_TONE[levelOf(fields[i].length)]} id={countId(i)}>{fields[i].length}/{RESPONSE_MAX}</Text>
{/snippet}

{#snippet capNote()}
  <div class="bb-collapse lines-cap" class:is-open={capped} aria-hidden={!capped} inert={!capped}>
    <div><div class="lines-cap-copy"><Text as="small" size="xs" tone="accent" id={capId}>{cappedLabel}</Text></div></div>
  </div>
{/snippet}

{#if maxLines > 1}
  <div class="lines" role="group" aria-label={i18n.t('commandEditor.response')}>
    {#each fields as _, i (i)}
      <div class="line-field">
        {#if !single}<span class="line-idx" aria-hidden="true">{i + 1}</span>{/if}
        <div class="resp-wrap">
          <Textarea
            rows={single ? 3 : 2}
            fill
            aria-label={i18n.t('commandEditor.responseLine', { n: String(i + 1) })}
            {invalid}
            placeholder={fieldPlaceholder(i)}
            aria-invalid={invalid ? 'true' : undefined}
            aria-describedby={describedFor(i)}
            {required}
            bind:value={fields[i]}
            {maxlength}
            onfocus={(e: FocusEvent) => rememberArea(e, i)}
            onkeydown={(e: KeyboardEvent) => onKeydown(e, i)}
            oninput={() => onInput(i)}
            {onblur}
          />
          {#if !single}{@render count(i)}{/if}
        </div>
        {#if fields.length > 1}
          <span class="line-remove">
            <IconButton
              size="sm"
              title={i18n.t('commandEditor.removeLine', { n: String(i + 1) })}
              label={i18n.t('commandEditor.removeLine', { n: String(i + 1) })}
              onclick={() => removeLine(i)}
              tone="danger"
            ><Icon name="x" /></IconButton>
          </span>
        {/if}
      </div>
    {/each}
  </div>
  <input type="hidden" {name} {value} />
{:else}
  <div class="resp-wrap">
    <Textarea
      {name}
      rows={4}
      fill
      aria-label={i18n.t('commandEditor.response')}
      {invalid}
      placeholder={fieldPlaceholder(0)}
      aria-invalid={invalid ? 'true' : undefined}
      aria-describedby={describedFor(0)}
      {required}
      bind:value={fields[0]}
      {maxlength}
      onfocus={(e: FocusEvent) => rememberArea(e, 0)}
      onkeydown={(e: KeyboardEvent) => onKeydown(e, 0)}
      oninput={() => onInput(0)}
      {onblur}
    />
    {#if !single}{@render count(0)}{/if}
  </div>
{/if}

<VisuallyHidden role="status" aria-live="polite">{announcement}</VisuallyHidden>

{#if maxLines > 1 || compact}
  <div class="lines-foot" class:compact>
    {#if maxLines > 1}
      <Button
        variant={compact ? 'ghost' : 'add'}
        size={compact ? 'sm' : 'md'}
        aria-disabled={capped ? 'true' : undefined}
        aria-describedby={capped ? capId : hintId}
        title={linesHint}
        onclick={() => addLine()}
      >
        {#if compact}
          <Icon name="plus" size={14} />
          <bb-fit>{i18n.t('commandEditor.addLine')}</bb-fit>
        {:else}
          + {i18n.t('commandEditor.addLine')}
        {/if}
      </Button>
      {#if compact}
        <VisuallyHidden id={hintId}>{linesHint}</VisuallyHidden>
      {:else}
        <Text as="small" size="xs" tone="muted" id={hintId}>{linesHint}</Text>
      {/if}
    {/if}
    {#if compact}
      <Button variant="ghost" size="sm" aria-controls={paletteId} aria-expanded={paletteOpen} pressed={paletteOpen} onclick={() => (paletteOpen = !paletteOpen)}>
        <bb-fit>{i18n.t('commandEditor.insertVariable')}</bb-fit>
      </Button>
      {#if single}<span class="line-count">{@render count(0)}</span>{/if}
    {/if}
    {#if maxLines > 1}{@render capNote()}{/if}
  </div>
{/if}
<div id={paletteId} hidden={compact && !paletteOpen} role="toolbar" aria-label={i18n.t('commandEditor.insertVariable')}>
  <VariablePalette {surface} {moduleFlags} {insert} {fetchDefs} {fetchKeys} {onFetchDefsChanged} {extraActions} />
</div>

{#if requiredModules.length}
  <div class="module-requirements">
    {#each requiredModules as mod (mod.id)}
      <Text size="xs" tone="muted">{i18n.t('commandEditor.moduleVariableRequires', { module: i18n.t(`vars.${mod.id}.name`) })} <TextLink variant="inline" href={moduleLink(mod.head)}>{i18n.t('commandEditor.manageModules')}</TextLink></Text>
      {@const parent = parentModule(mod.head)}
      {#if parent}<Text size="xs" tone="muted">{i18n.t('commandEditor.moduleVariableParentRequires', { module: tModuleLabel(i18n.t, parent) })}</Text>{/if}
    {/each}
  </div>
{/if}

<style>
  .module-requirements { display: flex; flex-direction: column; gap: 8px; margin-top: 8px; }

  .resp-wrap { flex: 1; min-width: 0; display: flex; flex-direction: column; align-items: flex-end; gap: 4px; }

  .lines { display: flex; flex-direction: column; gap: 8px; }
  .line-field { display: flex; align-items: flex-start; gap: 8px; }

  .line-idx {
    flex: none;
    margin-top: 9px;
    width: 18px;
    height: 18px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    font-family: var(--bb-font-mono);
    font-size: 10px;
    color: var(--bb-muted);
    border: 1px solid var(--bb-glass-border);
    border-radius: var(--bb-radius-pill);
    corner-shape: round;
  }

  .line-remove { flex: none; margin-top: 4px; }

  .lines-foot {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-top: 8px;
    flex-wrap: wrap;
    row-gap: 0;
  }

  .lines-foot.compact { gap: 4px; }
  .line-count { margin-left: auto; padding-inline: 4px; }
  .lines-cap { flex-basis: 100%; }
  .lines-cap-copy { padding-block-start: 8px; }
</style>
