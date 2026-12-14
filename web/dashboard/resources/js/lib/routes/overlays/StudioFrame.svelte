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
  import Text from '@bagel/ui/svelte/Text.svelte';

  let { titleId, title, intro, editor, library, page = false, children }: {
    titleId: string;
    title: string;
    intro: string;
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
  <div class="intro bb-fit-box">
    <Text as="p" size="sm" tone="muted"><bb-fit mode="block">{intro}</bb-fit></Text>
  </div>
  {@render children()}
  <form class="actions" onsubmit={(event) => { event.preventDefault(); void editor.save(); }}>
    <EditorFooter status={editor.status} dirty={editor.dirty} canSave={editor.dirty} onCancel={editor.cancel} />
  </form>
  <ConfirmDialog open={discard.open} title={t('overlayEditor.page.discardTitle')}
    confirmLabel={t('overlayEditor.page.discardConfirm')} cancelLabel={t('overlayEditor.page.discardKeep')}
    tone="danger" onConfirm={discard.confirm} onCancel={discard.cancel} />
</section>

<style>
  .actions { position: sticky; bottom: 0; z-index: 1; margin-block-start: var(--bb-space-3); }
  .page-title { display: flex; align-items: center; gap: var(--bb-space-3); white-space: nowrap; }
  .page-title-copy { min-inline-size: 0; }
  .studio :global(.studio-head) { margin-block-end: var(--bb-space-2); }
  .page :global(.studio-head) { margin-block-end: var(--bb-space-1); }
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
  @media (max-width: 760px) {
    .actions { bottom: calc(var(--bb-dock-clearance) + env(safe-area-inset-bottom, 0px)); }
  }
  @media (max-width: 640px) {
    .intro { block-size: 3em; line-height: 1.5; white-space: normal; align-content: start; }
  }
</style>
