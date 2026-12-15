<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import type { Snippet } from 'svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import ButtonLink from '@bagel/ui/svelte/ButtonLink.svelte';
  import PageHead from '@bagel/ui/svelte/PageHead.svelte';
  import { beforeNavigate, goto } from '$app/navigation';
  import ConfirmDialog from '@bagel/ui/svelte/ConfirmDialog.svelte';
  import { createDiscardGuard } from '@bagel/ui/svelte/discard-guard';
  import EditorFooter from '@bagel/ui/svelte/EditorFooter.svelte';
  import type { SaveState } from '@bagel/ui/svelte/SaveStatus.svelte';
  import Cluster from '@bagel/ui/svelte/Cluster.svelte';

  let { titleId, title, tools, editor, library, page = false, children }: {
    titleId: string;
    title: string;
    tools: Snippet;
    editor: { dirty: boolean; status: Exclude<SaveState, 'live'>; save: () => Promise<void>; cancel: () => void };
    library?: string;
    page?: boolean;
    children: Snippet;
  } = $props();

  const { t } = getI18n();
  const discard = createDiscardGuard(() => editor.dirty, () => editor.cancel());
  beforeNavigate(({ cancel, to }) => {
    if (!editor.dirty) return;
    if (to && to.url.pathname + to.url.search === library) return;
    cancel();
    if (!to || editor.status === 'saving') return;
    discard.guard(() => void goto(to.url));
  });
</script>

<section class={['studio', page && 'screen active page']} aria-labelledby={titleId}>
  <PageHead compact={!page} class="studio-head">
    <span class="page-title">
      <bb-fit class="page-title-copy"><span data-fit="" id={titleId}>{title}</span></bb-fit>
    </span>
    {#snippet trailing()}
      {#if page}
        <ButtonLink href="/overlays/hub" variant="ghost" size="sm">
          <bb-fit><span data-fit="">{t('overlays.customBack')}</span></bb-fit>
        </ButtonLink>
      {/if}
    {/snippet}
  </PageHead>
  <div class="toolbar">
    <Cluster gap={2}>{@render tools()}</Cluster>
    <form class="actions" onsubmit={(event) => { event.preventDefault(); void editor.save(); }}>
      <EditorFooter status={editor.status} dirty={editor.dirty} canSave={editor.dirty} onCancel={editor.cancel} />
    </form>
  </div>
  {@render children()}
  <ConfirmDialog open={discard.open} title={t('overlayEditor.page.discardTitle')}
    confirmLabel={t('overlayEditor.page.discardConfirm')} cancelLabel={t('overlayEditor.page.discardKeep')}
    tone="danger" onConfirm={discard.confirm} onCancel={discard.cancel} />
</section>

<style>
  .toolbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: var(--bb-space-2);
    padding: var(--bb-space-2) var(--bb-space-3);
    background: var(--bb-bg-1);
    border-radius: var(--bb-radius-md);
    margin-block: var(--bb-space-3);
  }
  .actions { flex: 1 1 18rem; min-inline-size: 0; }
  .page-title { display: flex; align-items: center; gap: var(--bb-space-3); white-space: nowrap; }
  .page-title-copy { min-inline-size: 0; }
  .studio :global(.studio-head) { margin-block-end: var(--bb-space-2); }
  .page :global(.studio-head) { margin-block-end: var(--bb-space-1); }
  @media (min-width: 1024px) {
    .studio {
      display: flex;
      flex-direction: column;
      block-size: calc(100dvh - var(--bb-topbar-height) - 10px - var(--gutter, 28px) - 6px - var(--bb-dock-clearance));
    }
  }
  @media (max-width: 1023px) {
    .toolbar { position: sticky; top: var(--bb-topbar-height); z-index: 2; padding: var(--bb-space-2); }
  }
</style>
