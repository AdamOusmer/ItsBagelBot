<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { enhance, type SubmitFunction } from '$app/forms';
  import { getI18n } from '@bagel/kit/i18n/context';
  import type { StatusTone } from '@bagel/kit/status-tone';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import ManagementRow from '@bagel/ui/svelte/ManagementRow.svelte';
  import StatusDot from '@bagel/ui/svelte/StatusDot.svelte';
  import Switch from '@bagel/ui/svelte/Switch.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import { durationLabel } from '#lib/duration';
  import type { TrialChannel } from '#lib/wire/trials';

  let { trial, current, locked, expanded, onToggle, submit }: {
    trial: TrialChannel;
    current: boolean;
    locked: boolean;
    expanded: boolean;
    onToggle: () => void;
    submit: SubmitFunction;
  } = $props();

  const { locale, t } = getI18n();
  const number = new Intl.NumberFormat(locale);
  const TONE = {
    receiving: 'success',
    pending: 'warning',
    disabled: 'neutral',
    stopping: 'warning',
    promoted: 'success',
    removed: 'neutral',
    failed: 'danger'
  } as const satisfies Record<TrialChannel['state'], StatusTone>;

  const displayName = $derived(trial.display_name?.trim());
  const name = $derived(displayName || trial.broadcaster_id);
  const stopping = $derived(trial.state === 'stopping');
  const tone = $derived(TONE[trial.state]);
  const stateLabel = $derived(t(`admin.trials.state.${trial.state}`));
  const meta = $derived(displayName ? t('admin.trials.broadcasterId', { id: trial.broadcaster_id }) : undefined);
  const metrics = $derived([
    { key: 'received', value: count(trial.received) },
    { key: 'decoded', value: count(trial.decoded) },
    { key: 'processed', value: count(trial.processed) },
    { key: 'blocked', value: count(trial.blocked_actions) },
    { key: 'failed', value: count(trial.failed), liveOnly: true },
    { key: 'retried', value: count(trial.retried), liveOnly: true }
  ].filter((metric) => current || !metric.liveOnly));
  const latency = $derived(t('admin.trials.latency', { duration: durationLabel(trial.average_processing_latency_ns ?? 0) }));

  function count(value?: number): string {
    return number.format(value ?? 0);
  }
</script>

{#snippet detailBody()}
  <div class="detail">
    <ul class="bb-list metrics">
      {#each metrics as metric (metric.key)}
        <Text as="li" size="xs" mono tone={metric.key === 'failed' && trial.failed ? 'danger' : 'muted'}>
          {t(`admin.trials.${metric.key}`, { count: metric.value })}
        </Text>
      {/each}
      <Text as="li" size="xs" mono tone="muted">{latency}</Text>
    </ul>
    {#if trial.error}
      <Text as="div" size="xs" tone="danger" style="overflow-wrap: anywhere">{trial.error}</Text>
    {/if}
  </div>
{/snippet}

{#snippet actions()}
  {#if current}
    <form method="POST" action="?/set_enabled" use:enhance={submit} class="trial-toggle">
      <input type="hidden" name="broadcaster_id" value={trial.broadcaster_id} />
      <input type="hidden" name="enabled" value={trial.enabled ? 'false' : 'true'} />
      <Switch
        type="submit"
        checked={trial.enabled}
        label={t('admin.trials.toggleLabel', { name })}
        aria-disabled={locked || stopping}
        onclick={(event) => { if (locked || stopping) event.preventDefault(); }}
      />
    </form>
    <form
      method="POST" action="?/remove" use:enhance={submit}
      class="trial-remove" class:concealed={stopping} inert={stopping} aria-hidden={stopping}
    >
      <input type="hidden" name="broadcaster_id" value={trial.broadcaster_id} />
      <Button type="submit" variant="ghost" tone="danger" aria-disabled={locked}>
        {t('admin.trials.remove')}
      </Button>
    </form>
  {/if}
{/snippet}

<ManagementRow
  selected={expanded}
  {expanded}
  onSelect={onToggle}
  title={name}
  {meta}
  below={expanded ? detailBody : undefined}
  {actions}
  stackActions
>
  {#snippet marks()}
    <span class="marks">
      <StatusDot {tone} flat />
      <Text as="span" size="xs" tone={tone === 'neutral' ? 'muted' : tone}>
        <bb-fit><span data-fit>{stateLabel}</span></bb-fit>
      </Text>
      <span class="chevron" class:open={expanded} aria-hidden="true"><Icon name="chevron" size={14} /></span>
    </span>
  {/snippet}
</ManagementRow>

<style>
  .marks {
    display: flex;
    align-items: center;
    gap: var(--bb-space-2);
  }

  .chevron {
    display: inline-flex;
    color: var(--bb-muted);
    transition: transform var(--bb-dur-fast) ease;
  }

  .chevron.open {
    transform: rotate(180deg);
  }

  @media (prefers-reduced-motion: reduce) {
    .chevron { transition: none; }
  }

  .trial-toggle {
    display: flex;
    align-items: center;
  }

  .trial-toggle :global([aria-disabled="true"]) {
    cursor: default;
    opacity: 0.55;
  }

  .trial-remove {
    transition: opacity var(--bb-dur-fast) ease;
  }

  .concealed {
    opacity: 0;
    pointer-events: none;
  }

  .detail {
    display: grid;
    gap: var(--bb-space-2);
    padding-block-start: var(--bb-space-1);
  }

  .metrics {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(8rem, 1fr));
    gap: var(--bb-space-1) var(--bb-space-3);
  }
</style>
