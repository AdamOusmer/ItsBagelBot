<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
	import '@bagel/ui/styles/elements/feed.css';
  import Section from '@bagel/ui/svelte/Section.svelte';
  import Cluster from '@bagel/ui/svelte/Cluster.svelte';
  import CardHead from '@bagel/ui/svelte/CardHead.svelte';
  import EmptyState from '@bagel/ui/svelte/EmptyState.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import { statusTone } from '@bagel/kit/status-tone';
  import { getI18n } from '@bagel/kit/i18n/context';
  import type { ServiceHealth } from '#lib/wire/overview';
  import StatusDot from '@bagel/ui/svelte/StatusDot.svelte';

  let { probes, ok }: { probes: ServiceHealth[]; ok: boolean } = $props();

  const { t } = getI18n();

  const responding = $derived(probes.filter((p) => p.ok).length);
  const tone = $derived(
    !ok
      ? statusTone('unavailable')
      : statusTone(responding === probes.length ? 'online' : 'degraded')
  );
</script>

<Section size="flush">
  <CardHead title={t('admin.overview.healthTitle')} headingLevel={2} />

  <Cluster as="p" gap={2} nowrap style="margin: 0 0 var(--bb-space-3)">
    <StatusDot {tone} />
    <Text as="span" size="sm">
      {ok ? t('admin.overview.healthSummary', {
        ok: String(responding),
        total: String(probes.length)
      }) : t('admin.overview.kpi.unavailable')}
    </Text>
  </Cluster>

  {#if probes.length}
      <div class="bb-node-list bb-stagger">
        {#each probes as p (p.id)}
          <div class="bb-node-list__row">
            <StatusDot flat tone={statusTone(p.ok ? 'online' : 'degraded')} />
            <span class="bb-node-list__name service">{p.label}</span>
            <span class="bb-node-list__trail">
              {p.ok
                ? t('admin.overview.healthMs', { ms: String(p.ms) })
                : t('admin.overview.healthDown')}
            </span>
          </div>
        {/each}
      </div>
  {:else}
    <EmptyState title={t('admin.overview.healthEmpty')} />
  {/if}
</Section>

<style>
  .service { min-inline-size: 0; overflow-wrap: anywhere; }
</style>
