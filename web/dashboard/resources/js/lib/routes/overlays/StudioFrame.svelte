<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import type { Snippet } from 'svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import { getStudioActions } from './links';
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

  let { title, gallery, inspector, source, editor, library, page, controls = 'end', children }: {
    title: string;
    gallery?: Snippet<[() => void]>;
    inspector: Snippet;
    source: Snippet;
    editor: { canSave: boolean; dirty: boolean; status: Exclude<SaveState, 'live'>; save: () => Promise<void>; cancel: () => void };
    library?: string;
    page?: boolean;
    controls?: 'start' | 'end';
    children: Snippet<[boolean, Snippet?]>;
  } = $props();

  const { t } = getI18n();
  const actions = getStudioActions();
  $effect(() => {
    if (!page) return;
    actions.current = toolbar;
    return () => { actions.current = undefined; };
  });
  const desktop = new MediaQuery('(min-width: 1280px)');
  let stylesOpen = $derived(!!gallery && desktop.current);
  let settingsOpen = $derived(desktop.current);
  let comparing = $state(false);
  const docked = $derived(controls === 'start' && desktop.current);

  let stylesButton = $state<HTMLButtonElement>();

  function closeStyles() {
    stylesOpen = false;
    stylesButton?.focus({ preventScroll: true });
  }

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
  {#if gallery}
    <Button {@attach node => { stylesButton = node as HTMLButtonElement; }} variant="secondary" size={desktop.current ? 'sm' : 'md'}
      pressed={stylesOpen} onclick={toggleStyles} aria-label={t('overlays.songCatalog')}>
      <Icon name="modules" size={16} /><bb-fit>{t('overlays.styleInfo.styles')}</bb-fit>
    </Button>
  {/if}
  {#if !desktop.current}
    <Button variant="secondary" pressed={settingsOpen} onclick={toggleSettings}>
      <Icon name="settings" size={16} /><bb-fit>{t('overlays.songCustomization')}</bb-fit>
    </Button>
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
  <Button size="sm" disabled={!editor.canSave} busy={editor.status === 'saving'} onclick={() => editor.save()}>
    <bb-fit>{t('common.save')}</bb-fit>
  </Button>
{/snippet}

{#snippet toolbar()}
  <div class="tools">
    {#if desktop.current}{@render topStart()}{/if}
    {@render topEnd()}
  </div>
{/snippet}

{#snippet leftPanel()}
  {@render gallery?.(closeStyles)}
{/snippet}

{#snippet settings()}
  <Scroller fill class="inspector-scroll" data-lenis-prevent>
    <Stack gap={6}>
      {#if !desktop.current}
        <div class="sheet-head">
          <Heading level={6} as="h2">{t('overlays.songCustomization')}</Heading>
          <IconButton label={t('common.done')} onclick={toggleSettings}><Icon name="x" /></IconButton>
        </div>
      {/if}
      {@render inspector()}
    </Stack>
  </Scroller>
{/snippet}

{#snippet rightPanel()}
  {#if page && desktop.current}
    <aside class="settings" aria-label={t('overlays.songCustomization')}>
      {@render settings()}
    </aside>
  {:else}
    <Card flush class="inspector-card">{@render settings()}</Card>
  {/if}
{/snippet}

{#if page}
  <EditorStage class="bb-editor-stage--compact-panels bb-editor-stage--docked"
    style={`--stage-bar-h: 0px; --editor-panel-left: ${docked ? 360 : 268}px; --editor-panel-right: 360px;`}
    leftPanel={docked ? rightPanel : gallery && (desktop.current || stylesOpen) ? leftPanel : undefined}
    leftPanelHidden={!docked && !stylesOpen}
    rightPanel={settingsOpen && !docked ? rightPanel : undefined}>
    <VisuallyHidden as="div"><Heading level={1} as="h1">{title}</Heading></VisuallyHidden>
    <div class="workspace" class:has-left={stylesOpen || docked} class:no-right={docked}>
      {@render children(comparing && editor.dirty, desktop.current ? undefined : topStart)}
    </div>
  </EditorStage>
{:else}
  <div class="embedded">
    <Heading level={6} as="h2">{title}</Heading>
    <div class="row">{@render topStart()}{@render topEnd()}</div>
    {@render children(comparing && editor.dirty)}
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
  .workspace {
    position: absolute;
    inset: var(--bb-space-4) var(--bb-space-4) max(var(--bb-space-4), env(safe-area-inset-bottom));
    display: grid;
    grid-template: minmax(0, 1fr) auto / minmax(0, 1fr);
  }
  @media (max-height: 520px) {
    .workspace { grid-template-rows: minmax(180px, 1fr) auto; overflow: auto; }
  }
  @media (min-width: 1280px) {
    .workspace {
      --panel-clearance: calc(2 * var(--bb-space-4));
      inset-inline-end: calc(var(--editor-panel-right) + var(--panel-clearance));
    }
    .workspace.has-left { inset-inline-start: calc(var(--editor-panel-left) + var(--panel-clearance)); }
    .workspace.no-right { inset-inline-end: var(--bb-space-4); }
  }
  @media (min-width: 1280px) and (prefers-reduced-motion: no-preference) {
    .workspace { transition: inset-inline-start var(--bb-dur-base) var(--bb-ease-out-expo); }
  }
  .tools, .draft, .row, .sheet-head { display: flex; align-items: center; gap: var(--bb-space-2); }
  .tools { --field-mb: 0; }
  .sep { inline-size: 1px; block-size: 18px; background: var(--bb-border); }
  .draft[inert] { visibility: hidden; }
  .sheet-head { justify-content: space-between; }
  .settings, :global(.inspector-card) { display: flex; flex-direction: column; height: 100%; min-height: 0; }
  .settings :global(.inspector-scroll) { padding: var(--bb-space-4) var(--bb-space-3) var(--bb-space-5) var(--bb-space-4); }
  :global(.inspector-scroll) { flex: 1; min-height: 0; padding: 18px; --field-mb: 0; }
  .embedded { display: grid; gap: var(--bb-space-4); margin-block: var(--bb-space-6); }
  .row { flex-wrap: wrap; }
  .panels { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 20rem), 1fr)); gap: var(--bb-space-4); }
  .panels > :global(*) { max-height: 32rem; }
  @media (max-width: 980px) {
    .sep { display: none; }
    .tools, .draft { gap: 4px; }
  }
  @media (max-width: 760px) {
    .tools { flex: 1 1 100%; justify-content: space-between; min-inline-size: 0; }
    .draft { flex: 1; justify-content: end; min-inline-size: 0; }
    .draft > :global(*) { min-width: 0; padding-inline: 4px; }
  }
  @media (max-width: 420px) {
    .tools { flex-wrap: wrap; }
    .draft { flex-basis: 40%; }
  }
</style>
