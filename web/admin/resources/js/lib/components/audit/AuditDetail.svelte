<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import Well from '@bagel/ui/svelte/Well.svelte';
  import Scroller from '@bagel/ui/svelte/Scroller.svelte';
  import Stack from '@bagel/ui/svelte/Stack.svelte';
  import Cluster from '@bagel/ui/svelte/Cluster.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import FactList from '@bagel/ui/svelte/FactList.svelte';
  import Fact from '@bagel/ui/svelte/Fact.svelte';
  import Bolota from '@bagel/ui/svelte/Bolota.svelte';
  import Tag from '@bagel/ui/svelte/Tag.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import type { AuditEntry } from '#lib/wire/audit';
  import { localDates } from '#lib/local-dates';
  import { KIND_LABEL, auditKind } from './audit-kinds';

  let { entry }: { entry: AuditEntry } = $props();

  const { locale, t } = getI18n();
  const { moment } = localDates(locale);
  const kind = $derived(auditKind(entry.action));
</script>

{#snippet block(title: string, text: string, tone: 'muted' | 'danger')}
  <Stack as="section" gap={2}>
    <Heading level={6} as="h3" variant="title">{title}</Heading>
    <Well style="padding: var(--bb-space-3); overflow-wrap: anywhere; white-space: pre-wrap"><Text size="xs" mono {tone}>{text}</Text></Well>
  </Stack>
{/snippet}

<div class="detail">
  <Scroller fill padding="var(--bb-space-4)" smooth>
    <Stack gap={5}>
      <Cluster gap={3} nowrap>
        <Bolota name={entry.actor_login} size={40} active />
        <div>
          <Heading level={6} as="div" variant="title">@{entry.actor_login}</Heading>
          <Text as="div" size="xs" mono tone="muted">{t('admin.audit.actorId', { id: String(entry.actor_id) })}</Text>
        </div>
      </Cluster>

      <Cluster gap={2}>
        <Tag tone={entry.ok ? 'success' : 'danger'}>
          {entry.ok ? t('admin.audit.outcomeOk') : t('admin.audit.outcomeFailed')}
        </Tag>
        <Tag tone="quiet">{t(KIND_LABEL[kind])}</Tag>
      </Cluster>

      {#if !entry.ok && entry.error}{@render block(t('admin.audit.factError'), entry.error, 'danger')}{/if}

      <FactList>
        <Fact term={t('admin.audit.factTarget')}>{entry.target || '-'}</Fact>
        <Fact term={t('admin.audit.factWhen')}>{moment(entry.created_at)}</Fact>
        <Fact term={t('admin.audit.factAction')} mono>{entry.action}</Fact>
        <Fact term={t('admin.audit.factEntry')} mono>#{entry.id}</Fact>
      </FactList>

      {#if entry.detail}{@render block(t('admin.audit.factDetail'), entry.detail, 'muted')}{/if}
    </Stack>
  </Scroller>
</div>

<style>
  .detail {
    display: flex;
    flex-direction: column;
    min-height: 0;
    max-height: 100%;
  }
</style>
