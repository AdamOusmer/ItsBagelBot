<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import CardHead from '@bagel/ui/svelte/CardHead.svelte';
  import Disclosure from '@bagel/ui/svelte/Disclosure.svelte';
  import Skeleton from '@bagel/ui/svelte/Skeleton.svelte';
  import StatusDot from '@bagel/ui/svelte/StatusDot.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import type { StatusTone } from '@bagel/kit/status-tone';
  import { getI18n } from '@bagel/kit/i18n/context';
  import type { Panel, ServiceHealth } from '#lib/wire/overview';
  import { serviceReading } from '#lib/system-status';

  export type SystemRow = { id: string; href: string; label: string; summary: string | undefined; tone: StatusTone };

  let { rows, services }: { rows: SystemRow[]; services: Panel<ServiceHealth[]> | undefined } = $props();

  const { t } = getI18n();
  const reading = $derived(services && serviceReading(services.value));
  const serviceSummary = $derived(
    services?.ok && reading
      ? t('admin.overview.system.services', { count: reading.good, total: reading.total })
      : t('admin.overview.system.servicesUnavailable')
  );
  const down = $derived(!!services?.value.some((probe) => !probe.ok));
</script>

<section aria-labelledby="overview-system">
  <div class="head"><CardHead title={t('admin.overview.system.title')} headingLevel={2} headingId="overview-system" variant="list" /></div>
  <ul class="rows">
    {#each rows as row (row.id)}
      <li>
        <a class="row" href={row.href}>
          <StatusDot flat tone={row.tone} />
          <Text as="span" size="sm">{row.label}</Text>
          <Text as="span" size="sm" tone="muted">
            {#if row.summary === undefined}<Skeleton width="12ch" />{:else}{row.summary}{/if}
          </Text>
        </a>
      </li>
    {/each}
  </ul>
  {#if services}
    <div class="probes">
      <Disclosure id="services" size="sm" summary={serviceSummary} open={down}>
        <ul class="services">
          {#each services.value as probe (probe.id)}
            <li>
              <StatusDot flat tone={probe.ok ? 'success' : 'danger'} />
              <Text as="span" size="sm" truncate title={probe.error || probe.label}>{probe.label}</Text>
              <Text as="span" size="sm" tone={probe.ok ? 'muted' : 'danger'}>
                {probe.ok ? t('admin.overview.system.latency', { ms: probe.ms }) : t('admin.overview.system.down')}
              </Text>
            </li>
          {/each}
        </ul>
      </Disclosure>
    </div>
  {:else}
    <div class="row"><Skeleton width="22ch" /></div>
  {/if}
</section>

<style>
  ul {
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .row,
  .services li {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr) auto;
    align-items: center;
    gap: var(--bb-space-3);
  }
  .row {
    min-block-size: 52px;
    border-block-end: 1px solid rgba(var(--bb-white-rgb), .1);
    color: inherit;
    text-decoration: none;
    transition: background var(--bb-dur-fast) ease;
  }
  a.row:hover { background: rgba(var(--bb-white-rgb), .03); }
  a.row:focus-visible {
    outline: 2px solid var(--bb-focus);
    outline-offset: -2px;
  }
  .head {
    display: grid;
    align-content: center;
    min-block-size: 52px;
  }
  .probes { padding-block: var(--bb-space-4); }
  .services li {
    min-block-size: 34px;
    font-variant-numeric: tabular-nums;
  }
</style>
