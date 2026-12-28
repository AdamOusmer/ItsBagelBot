<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import type { Snippet } from 'svelte';
  import { getI18n } from '@bagel/kit';
  import type { ModuleId } from '@bagel/kit/catalog/module-def';
  import PageHead from '@bagel/ui/svelte/PageHead.svelte';
  import TextLink from '@bagel/ui/svelte/TextLink.svelte';
  import BetaLabel from '#lib/components/shared/BetaLabel.svelte';
  import ModuleIcon from './ModuleIcon.svelte';

  const { t } = getI18n();
  let { id, beta = false, description, title, back, children, trailing }: {
    id: ModuleId;
    beta?: boolean;
    description?: string;
    title?: string;
    back?: { href: string; label: string };
    children: Snippet;
    trailing?: Snippet;
  } = $props();
</script>

<nav class="crumbs" aria-label={t('modules.breadcrumbLabel')}>
  <TextLink variant="quiet" touch icon="arrowLeft" href={back?.href ?? '/modules'} label={back?.label ?? t('modules.allModules')} />
</nav>
{#snippet controls()}
  <div class="controls">{@render trailing?.()}</div>
{/snippet}
<div class="head">
  <PageHead compact {description} trailing={trailing ? controls : undefined}>
    <span class="module-title" {title}>
      <ModuleIcon {id} size={28} />
      <span class="name">{@render children()}</span>
      {#if beta}<BetaLabel premium />{/if}
    </span>
  </PageHead>
</div>

<style>
  .head { container-type: inline-size; --page-head-align: flex-start; }
  .controls { --switch-row-text-flex: 0 1 auto; max-width: min(100cqw, 390px); }
  @container (max-width: 700px) {
    .controls { --switch-row-text-flex: 1; }
  }
  .crumbs { margin-bottom: 12px; }
  .module-title { display: inline-flex; align-items: center; gap: 14px; color: var(--bb-white); max-width: 100%; }
  .name { min-width: 0; overflow-wrap: anywhere; }
</style>
