<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { getI18n } from '@bagel/kit/i18n/context';
  import BetaLabel from '#lib/components/shared/BetaLabel.svelte';
  import { overlayDestinations } from '#lib/routes/overlays/links';
  import SectionNav from '@bagel/ui/svelte/SectionNav.svelte';
  import PageHead from '@bagel/ui/svelte/PageHead.svelte';
  import type { Snippet } from 'svelte';
  import { page } from '$app/state';
  import DashboardAurora from '@bagel/ui/drawings/DashboardAurora.svelte';

  let { children }: { children: Snippet } = $props();
  const { t } = getI18n();
  const library = $derived(page.url.pathname.startsWith('/overlays/browse'));
  const setup = $derived(page.data.selectedStyle && page.data.spotify);
  const showNav = $derived(library || (!page.data.readOnly && !!page.data.overlays));
</script>

{#if setup || page.data.target}
  {@render children()}
{:else}
  <section class="screen active overlays">
    <DashboardAurora still />
    <PageHead compact description={t('overlays.subtitle')}>
      <span class="page-title">
        <bb-fit class="page-title-copy"><span data-fit="">{t('nav.overlays')}</span></bb-fit>
        <BetaLabel />
      </span>
    </PageHead>
    {#if showNav}
      <div class="overlay-nav">
        <SectionNav plain orientation="horizontal" label={t('nav.overlays')} items={overlayDestinations(t).map(item => ({
          ...item, current: page.url.pathname === item.href || page.url.pathname.startsWith(item.href + '/')
        }))} />
      </div>
    {/if}
    {@render children()}
  </section>
{/if}

<style>
  :global(#main-content:has(.overlays)) { container-type: inline-size; }
  .overlays { --bb-muted: #cbd3d7; isolation: isolate; position: relative; }
  .overlay-nav { display: var(--bb-rail-nav-fallback); margin-bottom: var(--bb-space-5); }
  .page-title { display: flex; align-items: center; gap: var(--bb-space-3); white-space: nowrap; }
  .page-title-copy { min-inline-size: 0; }
</style>
