<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import type { Snippet } from 'svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import ButtonLink from '@bagel/ui/svelte/ButtonLink.svelte';
  import PageHead from '@bagel/ui/svelte/PageHead.svelte';
  import SaveStatus, { type SaveState } from '@bagel/ui/svelte/SaveStatus.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';

  let { titleId, title, intro, saveState, page = false, children }: {
    titleId: string;
    title: string;
    intro: string;
    saveState: SaveState;
    page?: boolean;
    children: Snippet;
  } = $props();

  const { t } = getI18n();
</script>

<section data-lenis-prevent-wheel class={['studio', page && 'screen active page']} aria-labelledby={titleId}>
  <PageHead compact={!page} class="studio-head">
    <span class="page-title">
      <bb-fit class="page-title-copy"><span data-fit="" id={titleId}>{title}</span></bb-fit>
    </span>
    {#snippet trailing()}
      {#if page}
        <div class="trail">
          <SaveStatus state={saveState} />
          <ButtonLink href="/overlays/hub" variant="ghost" size="sm">
            <bb-fit><span data-fit="">{t('overlays.customBack')}</span></bb-fit>
          </ButtonLink>
        </div>
      {:else}
        <SaveStatus state={saveState} />
      {/if}
    {/snippet}
  </PageHead>
  <div class="intro bb-fit-box">
    <Text as="p" size="sm" tone="muted"><bb-fit mode="block">{intro}</bb-fit></Text>
  </div>
  {@render children()}
</section>

<style>
  .page-title { display: flex; align-items: center; gap: var(--bb-space-3); white-space: nowrap; }
  .page-title-copy { min-inline-size: 0; }
  .studio :global(.studio-head) { margin-block-end: var(--bb-space-2); }
  .page :global(.studio-head) { margin-block-end: var(--bb-space-1); }
  .trail { display: flex; align-items: center; gap: var(--bb-space-3); }
  .intro {
    block-size: 1.5rem;
    min-inline-size: 0;
    margin-block-end: var(--bb-space-5);
    align-content: center;
    white-space: nowrap;
  }
  @media (min-width: 1024px) {
    .studio {
      display: flex;
      flex-direction: column;
      block-size: calc(100dvh - var(--bb-topbar-height) - 10px - var(--gutter, 28px) - 6px - var(--bb-dock-clearance));
    }
  }
  @media (max-width: 640px) {
    .intro { block-size: 3em; line-height: 1.5; white-space: normal; align-content: start; }
  }
</style>
