<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import VisuallyHidden from '@bagel/ui/svelte/VisuallyHidden.svelte';
  import StatTile from '@bagel/ui/svelte/StatTile.svelte';
  import Skeleton from '@bagel/ui/svelte/Skeleton.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import type { UserStats } from '@bagel/kit';
  import type { Panel, ServiceHealth } from '#lib/wire/overview';

  let { accounts, live, health }: {
    accounts: Promise<Panel<UserStats>>;
    live: Promise<number | null>;
    health: Promise<Panel<ServiceHealth[]>>;
  } = $props();

  const { t, locale } = getI18n();
  const format = new Intl.NumberFormat(locale);
  const unavailable = $derived(t('admin.overview.kpi.unavailable'));
  const liveLabel = $derived(t('admin.overview.kpi.live'));
</script>

{#snippet loading()}
  <div role="status" aria-label={t('common.loading')} aria-busy="true" class="placeholder">
    <Skeleton variant="block" height="100%" />
  </div>
{/snippet}

{#snippet tile(label: string, value: string | null, hint?: string, tone?: 'accent' | 'success')}
  <StatTile
    {label}
    inline
    tone={value === null ? undefined : tone}
    value={value ?? '–'}
    delta={value === null ? unavailable : hint}
    fitCopy
    flat
    static
  />
{/snippet}

<div class="metrics">
  <div class="tile">
    {#await accounts}
      {@render loading()}
    {:then { value, ok }}
      {@render tile(
        t('admin.overview.kpi.accounts'),
        ok ? format.format(value.total_users) : null,
        t('admin.overview.kpi.active', { count: format.format(value.active_users) })
      )}
    {/await}
  </div>

  <a class="tile live-tile" href="/users?live=1">
    {#await live}
      <VisuallyHidden>{liveLabel}</VisuallyHidden>
      {@render loading()}
    {:then count}
      {@render tile(liveLabel, count === null ? null : format.format(count), undefined, count ? 'success' : undefined)}
    {/await}
  </a>

  <div class="tile">
    {#await accounts}
      {@render loading()}
    {:then { value, ok }}
      {@render tile(t('admin.overview.kpi.premium'), ok ? format.format(value.paid_users + value.vip_users) : null, undefined, 'accent')}
    {/await}
  </div>

  <div class="tile">
    {#await health}
      {@render loading()}
    {:then { value, ok }}
      {@const healthy = value.filter((p) => p.ok).length}
      {@render tile(
        t('admin.overview.kpi.fleet'),
        ok ? `${format.format(healthy)} / ${format.format(value.length)}` : null,
        t('admin.overview.kpi.probes')
      )}
    {/await}
  </div>
</div>

<style>
  .metrics {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    --inset: clamp(var(--bb-space-4), 2vw, var(--bb-space-6));
    margin-block-end: var(--overview-gap);
    padding-block: var(--bb-space-2);
    border-block: 1px solid var(--bb-border);
    font-variant-numeric: tabular-nums;
  }

  .tile {
    position: relative;
    min-inline-size: 0;
    padding: var(--bb-space-3) var(--inset);
    overflow-wrap: anywhere;
  }

  .tile:first-child { padding-inline-start: 0; }
  .tile + .tile::before {
    content: '';
    position: absolute;
    inset-block: var(--bb-space-3);
    inset-inline-start: 0;
    border-inline-start: 1px solid var(--bb-border);
  }
  .placeholder { block-size: 4.75rem; }
  .live-tile {
    color: inherit;
    transition: background var(--bb-dur-base) ease;
    text-decoration: none;
    border-radius: var(--bb-radius-sm);
  }
  .live-tile:is(:hover, :focus-visible) { background: var(--bb-elev-2); }
  .live-tile:focus-visible { outline: 2px solid var(--bb-focus); outline-offset: -2px; }
  @media (max-width: 1000px) {
    .metrics { grid-template-columns: repeat(2, minmax(0, 1fr)); }
    .tile:nth-child(3) { padding-inline-start: 0; }
    .tile:nth-child(3)::before { content: none; }
    .tile:nth-child(n+3) { border-block-start: 1px solid var(--bb-border); }
  }
</style>
