<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { reloadPage, trackPage } from '$app/navigation';
  import { getI18n, type CounterDef, type ActionOk } from '@bagel/kit';
  import { IMPORT_STRATEGIES } from '@bagel/kit/importer/strategy';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Checkbox from '@bagel/ui/svelte/Checkbox.svelte';
  import Field from '@bagel/ui/svelte/Field.svelte';
  import Input from '@bagel/ui/svelte/Input.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import Textarea from '@bagel/ui/svelte/Textarea.svelte';
  import ImportSteps from '#lib/import/ImportSteps.svelte';
  import ImportAlert from '#lib/import/ImportAlert.svelte';
  import { postAction } from '#lib/client-actions.svelte';

  type Destination = { name: string; scope: CounterDef['scope']; command: string; source_id: string };
  let { counter, command, sourceID, dirty = $bindable(false), onApplied }: {
    dirty?: boolean;
    counter: CounterDef;
    command: string;
    sourceID: string;
    onApplied?: (destination: Destination) => void;
  } = $props();
  const { t, locale } = getI18n();
  const source = IMPORT_STRATEGIES.streamelements;
  const issues = {
    invalid: 'counters.unmatched',
    duplicate: 'counters.duplicate',
    existing: 'counters.kept',
    unknown: 'counters.errUnknownUser',
    changed: 'counters.changed'
  } as const;
  type Row = {
    source: string;
    login: string;
    value: string;
    viewerId?: string;
    issue?: keyof typeof issues;
    current?: string;
    picked?: boolean;
  };
  let input = $state('');
  let pattern = $state('');
  let credential = $state('');
  let online = $state(false);
  let busy = $state(false);
  let error = $state('');
  let rows = $state<Row[]>([]);
  let finished = $state(false);
  let reviewed = $state('');
  const destination = $derived<Destination>({ name: counter.name, scope: counter.scope, command, source_id: sourceID });
  const missing = $derived(counter.scope === 'viewer_command' && !command.trim());
  const blocked = $derived(busy || missing);
  const picked = $derived(rows.filter((row) => row.picked));
  const changed = $derived(reviewed !== JSON.stringify(destination));

  $effect(() => {
    dirty = !finished && Boolean(rows.length || input.trim() || pattern.trim() || credential);
  });

  function back() {
    finished = false;
    rows = [];
    error = '';
  }

  function requestBody(apply: boolean) {
    const body = new FormData();
    for (const [key, value] of Object.entries(destination)) body.set(key, value);
    body.set('rows', apply ? JSON.stringify(picked) : input);
    if (!apply) {
      reviewed = JSON.stringify(destination);
      body.set('pattern', pattern);
      if (online) body.set('credential', credential);
    }
    return body;
  }

  function failure(result: ActionOk | null) {
    if (result?.error === 'import_failed') return t('counters.readError');
    return result?.error ?? t('import.errGeneric');
  }

  async function submit(apply: boolean) {
    if (blocked) return;
    if (apply && changed) return;
    busy = true;
    error = '';
    const active = trackPage();
    const target = destination;
    const body = requestBody(apply);
    const result = await postAction<ActionOk & { rows: Row[] }>(apply ? 'importEntries' : 'previewEntries', body);
    busy = false;
    credential = '';
    if (!(await active())) return;
    if (!result?.ok) {
      error = failure(result);
      return;
    }
    finished = apply;
    rows = result.rows.map((row) => ({ ...row, picked: !row.issue }));
    if (apply) {
      if (picked.length) onApplied?.(target);
      input = '';
      pattern = '';
      await reloadPage();
    }
  }
</script>

<div class="transfer">
  {#if !rows.length}
    <Text size="sm" tone="muted">{t('counters.migrationHint', { source: source.label, pattern: '{user}_checkin' })}</Text>
    <Checkbox bind:checked={online} disabled={busy}>{t('counters.fetchValues', { source: source.label })}</Checkbox>
    {#if online}
      <ImportSteps {locale} strategy={source} sourceConnected={false} bind:credential />
    {/if}
    <Field label={online ? t('counters.sourceKeys') : t('counters.sourceRows')}>
      <Textarea rows={5} mono fill spellcheck="false" disabled={busy} bind:value={input}
        placeholder={online ? '501sam_checkin\nalex_morgan_checkin' : '501sam_checkin,42\nalex_morgan_checkin,17'} />
    </Field>
    <Field label={t('counters.pattern')} hint={t('counters.patternHint', { pattern: 'daily_{user}' })} tag={t('common.optional')}>
      <Input fill mono placeholder={'{user}_checkin'} disabled={busy} bind:value={pattern} />
    </Field>
    {#if missing}<Text size="sm">{t('counters.errAddCommand')}</Text>{/if}
    <Button variant="secondary" {busy} disabled={missing || !input.trim() || (online && !credential.trim())} onclick={() => submit(false)}>
      {t('import.previewCta')}
    </Button>
  {:else}
    <Text size="sm" role="status">{finished ? t('counters.imported', { n: picked.length }) : t('import.selectionLine', { n: picked.length, total: rows.length })}</Text>
    <div class="review">
      {#each rows as row, i (i)}
        <div class="match">
          <Checkbox disabled={finished || !!row.issue || busy} bind:checked={row.picked}>
            <Text as="span" size="sm" mono>{row.source} {row.login ? '→ @' + row.login : ''}</Text>
          </Checkbox>
          <Text size="sm" mono>{row.value}</Text>
          {#if row.issue}
            <span class="reason"><Text size="xs" tone="muted">{t(issues[row.issue], { value: row.current ?? '' })}</Text></span>
          {/if}
        </div>
      {/each}
    </div>
    {#if changed && !finished}<Text size="sm">{t('counters.changed')}</Text>{/if}
    <div class="actions">
      <Button variant="ghost" disabled={busy} onclick={back}>{finished ? t('common.done') : t('import.back')}</Button>
      {#if !finished}
        <Button {busy} disabled={!picked.length || changed} onclick={() => submit(true)}>{t('import.importNow')}</Button>
      {/if}
    </div>
  {/if}
  {#if error}<ImportAlert message={error} />{/if}
</div>

<style>
  .transfer { display: flex; flex-direction: column; gap: var(--bb-space-3); --field-mb: 0; }
  .review { max-height: 40vh; overflow: auto; }
  .match { display: flex; gap: var(--bb-space-2); justify-content: space-between; flex-wrap: wrap; padding-block: var(--bb-space-2); overflow-wrap: anywhere; }
  .reason { flex-basis: 100%; }
  .actions { display: flex; gap: var(--bb-space-2); justify-content: flex-end; }
</style>
