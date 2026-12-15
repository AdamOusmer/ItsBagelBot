<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import type { Snippet } from 'svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import ButtonLink from '@bagel/ui/svelte/ButtonLink.svelte';
  import Badge from '@bagel/ui/svelte/Badge.svelte';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Card from '@bagel/ui/svelte/Card.svelte';
  import EditorStage from '@bagel/ui/svelte/EditorStage.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import IconButton from '@bagel/ui/svelte/IconButton.svelte';
  import SaveStatus, { type SaveState } from '@bagel/ui/svelte/SaveStatus.svelte';
  import Scroller from '@bagel/ui/svelte/Scroller.svelte';
  import Stack from '@bagel/ui/svelte/Stack.svelte';
  import { MediaQuery } from 'svelte/reactivity';
  import { beforeNavigate, goto } from '$app/navigation';
  import ConfirmDialog from '@bagel/ui/svelte/ConfirmDialog.svelte';
  import { createDiscardGuard } from '@bagel/ui/svelte/discard-guard';

  let { powered, styleName, gallery, inspector, source, editor, library, page, children }: {
    powered: boolean;
    styleName: string;
    gallery: Snippet<[() => void]>;
    inspector: Snippet;
    source: Snippet;
    editor: { dirty: boolean; status: Exclude<SaveState, 'live'>; save: () => Promise<void>; cancel: () => void };
    library?: string;
    page?: boolean;
    children: Snippet<[boolean, boolean]>;
  } = $props();

  const { t } = getI18n();
  const desktop = new MediaQuery('(min-width: 1280px)');
  let stylesOpen = $derived(desktop.current);
  let settingsOpen = $derived(desktop.current);
  let comparing = $state(false);
  const title = $derived(t(powered ? 'overlays.poweredTitle' : 'overlays.songsTitle'));

  function toggleStyles() {
    stylesOpen = !stylesOpen;
    if (!desktop.current) settingsOpen = false;
  }

  function toggleSettings() {
    settingsOpen = !settingsOpen;
    stylesOpen = false;
  }

  const discard = createDiscardGuard(() => editor.dirty, () => editor.cancel());
  beforeNavigate(({ cancel, to }) => {
    if (!editor.dirty) return;
    if (to && to.url.pathname + to.url.search === library) return;
    cancel();
    if (!to || editor.status === 'saving') return;
    discard.guard(() => void goto(to.url));
  });
</script>

<svelte:window onpointerup={() => comparing = false} onpointercancel={() => comparing = false} onblur={() => comparing = false} />

{#snippet topStart()}
  {#if page}
    <ButtonLink variant="ghost" size="sm" href="/overlays/hub" aria-label={t('overlays.customBack')}>
      <Icon name="arrowLeft" size={15} /><span class="wide">{t('nav.overlays')}</span>
    </ButtonLink>
    <span class="sep"></span>
  {/if}
  <div class="title">
    <Icon name={powered ? 'overlay' : 'music'} size={16} />
    <Heading level={6} as={page ? 'h1' : 'h2'}><bb-fit>{title}</bb-fit></Heading>
    <span class="current"><Badge shape="pill" tone="free">{styleName}</Badge></span>
  </div>
  <Button variant="ghost" size="sm" pressed={stylesOpen} onclick={toggleStyles} aria-label={t('overlays.songCatalog')}>
    <Icon name="modules" size={15} /><span class="wide">{t('overlays.styleInfo.styles')}</span>
  </Button>
  {#if !desktop.current}
    <IconButton size="sm" label={t('overlays.songCustomization')} aria-pressed={settingsOpen} onclick={toggleSettings}>
      <Icon name="settings" />
    </IconButton>
  {/if}
{/snippet}

{#snippet topEnd()}
  {#if page}
    {@render source()}
    <span class="sep"></span>
  {/if}
  <SaveStatus compact={!desktop.current} state={editor.status} />
  <div class="draft" inert={!editor.dirty}>
    <Button variant="ghost" size="sm" pressed={comparing}
      onpointerdown={() => comparing = true} onkeydown={event => {
        if (event.key === ' ' || event.key === 'Enter') comparing = true;
      }} onkeyup={() => comparing = false} onblur={() => comparing = false}>
      <bb-fit>{t('overlays.studio.compare')}</bb-fit>
    </Button>
    <Button variant="ghost" size="sm" disabled={editor.status === 'saving'} onclick={editor.cancel}>
      <bb-fit>{t('common.cancel')}</bb-fit>
    </Button>
  </div>
  <Button size="sm" disabled={!editor.dirty} busy={editor.status === 'saving'} onclick={() => editor.save()}>
    <bb-fit>{t('common.save')}</bb-fit>
  </Button>
{/snippet}

{#snippet leftPanel()}
  {@render gallery(() => stylesOpen = false)}
{/snippet}

{#snippet rightPanel()}
  <Card flush class="inspector-card">
    <Scroller class="inspector-scroll" data-lenis-prevent>
      <Stack gap={5}>
        {#if !desktop.current}
          <div class="sheet-head">
            <Heading level={6} as="h2">{t('overlays.songCustomization')}</Heading>
            <IconButton label={t('common.done')} onclick={toggleSettings}><Icon name="x" /></IconButton>
          </div>
        {/if}
        {@render inspector()}
      </Stack>
    </Scroller>
  </Card>
{/snippet}

{#if page}
  <EditorStage class="bb-editor-stage--compact-panels" stackBar
    style="--editor-panel-left: 268px; --editor-panel-right: 360px;" height="100dvh" topInset="0px"
    {topStart} {topEnd} leftPanel={stylesOpen ? leftPanel : undefined} rightPanel={settingsOpen ? rightPanel : undefined}>
    {@render children(stylesOpen, comparing && editor.dirty)}
  </EditorStage>
{:else}
  <div class="embedded">
    <div class="row">{@render topStart()}{@render topEnd()}</div>
    {@render children(false, comparing && editor.dirty)}
    <div class="panels">
      {#if stylesOpen}{@render leftPanel()}{/if}
      {#if settingsOpen}{@render rightPanel()}{/if}
    </div>
  </div>
{/if}
<ConfirmDialog open={discard.open} title={t('overlayEditor.page.discardTitle')}
    confirmLabel={t('overlayEditor.page.discardConfirm')} cancelLabel={t('overlayEditor.page.discardKeep')}
    tone="danger" onConfirm={discard.confirm} onCancel={discard.cancel} />

<style>
  .title, .draft, .row, .sheet-head { display: flex; align-items: center; gap: var(--bb-space-2); }
  .title { white-space: nowrap; overflow: hidden; }
  .current { flex: none; }
  .title > :global(*) { min-width: 0; }
  .sep { inline-size: 1px; block-size: 18px; background: var(--bb-border); }
  .draft[inert] { visibility: hidden; }
  .sheet-head { justify-content: space-between; }
  :global(.inspector-card) { display: flex; flex-direction: column; height: 100%; min-height: 0; }
  :global(.inspector-scroll) { flex: 1; min-height: 0; padding: 18px; }
  .embedded { display: grid; gap: var(--bb-space-4); margin-block: var(--bb-space-6); }
  .row { flex-wrap: wrap; }
  .panels { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 20rem), 1fr)); gap: var(--bb-space-4); }
  .panels > :global(*) { max-height: 32rem; }
  @media (max-width: 1160px) {
    .wide, .sep { display: none; }
    .draft { gap: 0; }
  }
  @media (max-width: 480px) {
    .title { flex: 1; }
    .current { display: none; }
    .draft { max-width: 40vw; }
    .draft > :global(*) { min-width: 0; padding-inline: 4px; }
  }
</style>
