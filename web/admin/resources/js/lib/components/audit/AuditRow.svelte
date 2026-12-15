<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import ManagementRow from '@bagel/ui/svelte/ManagementRow.svelte';
  import Bolota from '@bagel/ui/svelte/Bolota.svelte';
  import { ago } from '@bagel/kit';
  import { getI18n } from '@bagel/kit/i18n/context';
  import type { AuditEntry } from '#lib/wire/audit';
  import StatusDot from '@bagel/ui/svelte/StatusDot.svelte';
  import Cluster from '@bagel/ui/svelte/Cluster.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';

  let {
    entry,
    selected,
    controls,
    onselect
  }: {
    entry: AuditEntry;
    selected: boolean;
    controls: string;
    onselect: () => void;
  } = $props();

  const { t } = getI18n();
</script>

<ManagementRow {selected} expanded={selected} {controls} onSelect={onselect}>
  {#snippet primary()}
    <span class="row">
      <StatusDot tone={entry.ok ? 'success' : 'danger'} />
      <Bolota name={entry.actor_login} size={32} active={selected} />
      <span class="who">
        <Cluster as="span" gap={2} align="baseline" nowrap>
          <Text as="span" size="sm" truncate title={entry.actor_login}>@{entry.actor_login}</Text>
          <Text as="span" size="xs" mono tone="accent" truncate>{entry.action}</Text>
          {#if entry.target}<Text as="span" size="xs" mono tone="muted" truncate>{t('admin.audit.arrow')} {entry.target}</Text>{/if}
        </Cluster>
        {#if !entry.ok && entry.error}
          <Text as="span" size="xs" mono tone="danger" truncate>{entry.error}</Text>
        {:else if entry.detail}
          <Text as="span" size="xs" mono tone="muted" truncate>{entry.detail}</Text>
        {/if}
      </span>
      <time class="when" datetime={entry.created_at}><Text as="span" size="xs" mono tone="muted">{ago(entry.created_at)}</Text></time>
    </span>
  {/snippet}
</ManagementRow>

<style>
  .row {
    display: grid;
    grid-template-columns: auto auto minmax(0, 1fr) auto;
    align-items: center;
    gap: var(--bb-space-3);
    min-width: 0;
    min-height: 38px;
  }
  .who {
    display: flex;
    flex-direction: column;
    gap: var(--bb-space-1);
    min-width: 0;
  }
  .when {
    white-space: nowrap;
    font-variant-numeric: tabular-nums;
  }
  @media (max-width: 600px) {
    .row { gap: var(--bb-space-2); }
  }
</style>
