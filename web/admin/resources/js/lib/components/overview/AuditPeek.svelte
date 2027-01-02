<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import CardHead from '@bagel/ui/svelte/CardHead.svelte';
  import EmptyState from '@bagel/ui/svelte/EmptyState.svelte';
  import Tag from '@bagel/ui/svelte/Tag.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import TextLink from '@bagel/ui/svelte/TextLink.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import type { AuditEntry } from '#lib/wire/audit';
  import { auditActionLabel } from '#lib/components/audit/audit-kinds';
  import { localDates } from '#lib/local-dates';

  let { entries, ok }: { entries: AuditEntry[]; ok: boolean } = $props();

  const { t, locale } = getI18n();
  const { ago } = localDates(locale);
</script>

<section aria-labelledby="overview-audit">
  <CardHead title={t('admin.overview.auditTitle')} headingLevel={2} headingId="overview-audit" variant="list">
    {#snippet actions()}
      <TextLink variant="quiet" href="/audit">{t('admin.overview.auditAll')}</TextLink>
    {/snippet}
  </CardHead>

  {#if !ok}
    <AlertBanner flush>{t('admin.overview.auditUnavailable')}</AlertBanner>
  {:else if entries.length}
    <ul>
      {#each entries as entry (entry.id)}
        <li>
          <Text as="span" size="sm" truncate title={entry.target}>{auditActionLabel(entry.action, t)}</Text>
          <span class="outcome">
            {#if !entry.ok}<Tag tone="danger" title={entry.error}>{t('admin.overview.auditFailed')}</Tag>{/if}
          </span>
          <Text as="span" size="sm" tone="muted" truncate class="actor">@{entry.actor_login}</Text>
          <Text as="span" size="sm" tone="muted" class="when">{ago(entry.created_at)}</Text>
        </li>
      {/each}
    </ul>
  {:else}
    <EmptyState title={t('admin.overview.auditEmpty')} />
  {/if}
</section>

<style>
  ul {
    margin: 0;
    padding: 0;
    list-style: none;
  }
  li {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto minmax(0, 9rem) 6.5rem;
    align-items: center;
    gap: var(--bb-space-3);
    min-block-size: 52px;
    border-block-end: 1px solid rgba(var(--bb-white-rgb), .1);
    font-variant-numeric: tabular-nums;
  }
  li :global(.when) { text-align: end; }
  @media (max-width: 600px) {
    li { grid-template-columns: minmax(0, 1fr) auto 6.5rem; gap: 0 var(--bb-space-2); padding-block: var(--bb-space-2); }
    li :global(.actor) { grid-area: 2 / 1 / auto / span 2; }
  }
</style>
