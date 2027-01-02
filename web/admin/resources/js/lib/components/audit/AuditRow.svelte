<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import ManagementRow from '@bagel/ui/svelte/ManagementRow.svelte';
  import Bolota from '@bagel/ui/svelte/Bolota.svelte';
  import Tag from '@bagel/ui/svelte/Tag.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import type { AuditEntry } from '#lib/wire/audit';
  import { localDates } from '#lib/local-dates';
  import { auditActionLabel } from './audit-kinds';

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

  const { locale, t } = getI18n();
  const { clock } = localDates(locale);
  const meta = $derived([`@${entry.actor_login}`, entry.target].filter(Boolean).join(' · '));
</script>

<ManagementRow
  {selected}
  expanded={selected}
  {controls}
  onSelect={onselect}
  title={auditActionLabel(entry.action, t)}
  {meta}
>
  {#snippet leading()}
    <Bolota name={entry.actor_login} size={32} active={selected} cycle={false} />
  {/snippet}
  {#snippet marks()}
    {#if !entry.ok}<Tag tone="danger">{t('admin.audit.outcomeFailed')}</Tag>{/if}
    <Text as="span" size="xs" mono tone="muted">
      <time datetime={entry.created_at}>{clock(entry.created_at)}</time>
    </Text>
  {/snippet}
</ManagementRow>
