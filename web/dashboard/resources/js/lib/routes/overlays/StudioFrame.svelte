<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import type { Snippet } from 'svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import Topbar from '@bagel/ui/svelte/Topbar.svelte';
  import VisuallyHidden from '@bagel/ui/svelte/VisuallyHidden.svelte';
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

  let { powered, gallery, inspector, source, editor, library, page, children }: {
    powered: boolean;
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
  <Button variant="secondary" size="sm" pressed={stylesOpen} onclick={toggleStyles} aria-label={t('overlays.songCatalog')}>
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
  <EditorStage class="bb-editor-stage--compact-panels"
    style="--editor-panel-left: 268px; --editor-panel-right: 360px;" height="100dvh" topInset="0px"
    leftPanel={stylesOpen ? leftPanel : undefined} rightPanel={settingsOpen ? rightPanel : undefined}>
    <VisuallyHidden as="div"><Heading level={1} as="h1">{title}</Heading></VisuallyHidden>
    <Topbar brand={{ title: 'ItsBagelBot', href: '/' }} showBrand={false} railed clock={false}
      crumbs={[{ label: t('nav.overlays'), href: '/overlays/hub' }, { label: title }]} class="studio-topbar">
      {#snippet actions()}
        <div class="tools">{@render topStart()}{@render topEnd()}</div>
      {/snippet}
    </Topbar>
    {@render children(stylesOpen, comparing && editor.dirty)}
  </EditorStage>
{:else}
  <div class="embedded">
    <Heading level={6} as="h2">{title}</Heading>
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
  .tools, .draft, .row, .sheet-head { display: flex; align-items: center; gap: var(--bb-space-2); }
  .tools { --field-mb: 0; }
  .sep { inline-size: 1px; block-size: 18px; background: var(--bb-border); }
  .draft[inert] { visibility: hidden; }
  .sheet-head { justify-content: space-between; }
  :global(.inspector-card) { display: flex; flex-direction: column; height: 100%; min-height: 0; }
  :global(.inspector-scroll) { flex: 1; min-height: 0; padding: 18px; --field-mb: 0; }
  .embedded { display: grid; gap: var(--bb-space-4); margin-block: var(--bb-space-6); }
  .row { flex-wrap: wrap; }
  .panels { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 20rem), 1fr)); gap: var(--bb-space-4); }
  .panels > :global(*) { max-height: 32rem; }
  @media (max-width: 980px) {
    .wide, .sep { display: none; }
    .tools, .draft { gap: 4px; }
  }
  @media (max-width: 760px) {
    :global(.studio-topbar) { flex-wrap: wrap; gap: 6px; }
    .tools { flex: 1 1 100%; justify-content: space-between; min-inline-size: 0; }
    .draft { flex: 1; justify-content: end; min-inline-size: 0; }
    .draft > :global(*) { min-width: 0; padding-inline: 4px; }
  }
  @media (max-width: 420px) {
    .tools { flex-wrap: wrap; }
    .draft { flex-basis: 40%; }
  }
</style>
