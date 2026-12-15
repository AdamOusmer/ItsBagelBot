<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import ChatPreview from '@bagel/kit/components/chatbox/ChatPreview.svelte';
  import { enhance, type SubmitFunction } from '$app/forms';
  import { getI18n } from '@bagel/kit/i18n/context';
  import Badge from '@bagel/ui/svelte/Badge.svelte';
  import ButtonLink from '@bagel/ui/svelte/ButtonLink.svelte';
  import Card from '@bagel/ui/svelte/Card.svelte';
  import ConfirmDialog from '@bagel/ui/svelte/ConfirmDialog.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import IconButton from '@bagel/ui/svelte/IconButton.svelte';
  import IconTile from '@bagel/ui/svelte/IconTile.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import SystemLink from '../SystemLink.svelte';
  import { editorUrl, getOverlayLinks } from '../links';
  import type { OverlayView } from '#lib/wire/overlays';
  import OverlayPreview from '../OverlayPreview.svelte';
  import PreviewDialog from '../PreviewDialog.svelte';

  let { overlays, previewOrigin, premium = false }: {
    overlays: OverlayView[];
    premium?: boolean;
    previewOrigin: string;
  } = $props();

  const { t } = getI18n();

  const links = getOverlayLinks();
  let busyId = $state<number | null>(null);
  let error = $state('');
  let preview = $state<OverlayView | null>(null);
  let deleteTarget = $state<OverlayView | null>(null);
  let deleteForm = $state<HTMLFormElement>();

  const ordered = $derived([...overlays].sort((a, b) => b.id - a.id));

  function nameOf(overlay: OverlayView) {
    if (overlay.widget) return t(`overlayEditor.kind.${overlay.widget.kind}`) + ' #' + overlay.id;
    const style = overlay.songs?.style ?? overlay.config?.style;
    if (style) return t(`overlays.songStyleOption.${style}`) + ' #' + overlay.id;
    if (overlay.template === 'powered') return t('overlays.banner.title') + ' #' + overlay.id;
    return overlay.name;
  }

  const busy = $derived(busyId !== null);

  const submit: SubmitFunction = async ({ cancel, formData }) => {
    if (busy) return cancel();
    busyId = Number(formData.get('id'));
    error = '';
    return async ({ update, result }) => {
      try {
        if (result.type === 'success' && result.data?.deleted) {
          links()?.delete(Number(formData.get('id')));
          deleteTarget = null;
        } else {
          error = result.type === 'failure' && typeof result.data?.listError === 'string' ? result.data.listError : t('overlays.listFailed');
        }
        await update({ reset: false });
      } finally {
        busyId = null;
      }
    };
  };
</script>

<section class="list" aria-label={t('overlays.yours')}>
  <Heading level={5} as="h2"><bb-fit><span data-fit="">{t('overlays.yours')}</span></bb-fit></Heading>
  <div class="feedback bb-fit-box" class:visible={!!error} role="status">
    <Text as="div" size="xs" tone="danger"><bb-fit mode="block">{error}</bb-fit></Text>
  </div>
  <ul class="cards">
    {#each ordered as overlay (overlay.id)}
      {@const name = nameOf(overlay)}
      {@const config = overlay.songs ?? overlay.config}
      <li>
        <Card as="section" flush class="item" aria-labelledby="overlay-{overlay.id}" aria-busy={busyId === overlay.id}>
          <div class="thumb" aria-hidden={overlay.widget ? 'true' : undefined}>
            {#if overlay.widget}
              <ChatPreview widget={overlay.widget} />
            {:else if config}
              <OverlayPreview {config} {name} {previewOrigin} {premium} />
              <div class="expand">
                <IconButton label={t('overlays.libraryPreview') + ' · ' + name} aria-haspopup="dialog"
                  onclick={() => preview = overlay}><Icon name="expand" size={16} /></IconButton>
              </div>
            {:else}
              <span class="thumb-icon"><Icon name="overlay" size={32} /></span>
            {/if}
          </div>
          <div class="body">
            <div class="name">
              <Heading level={6} as="h3" id="overlay-{overlay.id}">
                <bb-fit><span data-fit="">{name}</span></bb-fit>
              </Heading>
              <Badge tone="free">{t('overlays.kind.system')}</Badge>
            </div>
            <SystemLink id={overlay.id} disabled={busy} />
            <div class="item-actions">
              <IconButton label={t('common.delete')} tone="danger" tooltip disabled={busy} onclick={() => deleteTarget = overlay}>
                <Icon name="trash" size={16} />
              </IconButton>
              <div class="edit">
                <ButtonLink variant="secondary" href={editorUrl(overlay.template, overlay.id)} aria-label={t('overlays.editNamed', { name })}>
                  <bb-fit class="action-label"><span data-fit="">{t('overlays.edit')}</span></bb-fit>
                </ButtonLink>
              </div>
            </div>
          </div>
        </Card>
      </li>
    {:else}
      <li>
        <Card as="a" href="/overlays/browse" dashed hover class="tile-card">
          <IconTile size="lg"><Icon name="plus" size={20} /></IconTile>
          <span class="tile-title"><bb-fit><span data-fit="">{t('overlays.emptyTitle')}</span></bb-fit></span>
          <span class="tile-body bb-fit-box"><Text as="span" size="xs" tone="muted"><bb-fit mode="block">{t('overlays.emptyBody')}</bb-fit></Text></span>
        </Card>
      </li>
    {/each}
  </ul>
</section>

{#if preview}
  {@const config = preview.songs ?? preview.config}
  {#if config}
    <PreviewDialog bind:open={() => !!preview, value => { if (!value) preview = null; }} name={nameOf(preview)} {config} {previewOrigin} {premium} />
  {/if}
{/if}

<form class="hidden-form" method="POST" action="?/delete" use:enhance={submit} bind:this={deleteForm}>
  <input type="hidden" name="id" value={deleteTarget?.id ?? ''} />
</form>

<ConfirmDialog
  open={deleteTarget !== null}
  title={t('overlays.deleteTitle', { name: deleteTarget ? nameOf(deleteTarget) : '' })}
  body={t('overlays.deleteBody')}
  confirmLabel={t('common.delete')}
  cancelLabel={t('common.cancel')}
  tone="danger"
  busy={busy}
  onConfirm={() => deleteForm?.requestSubmit()}
  onCancel={() => (deleteTarget = null)}
/>

<style>
  .list { display: grid; gap: var(--bb-space-3); margin-block-end: var(--bb-space-5); }
  .action-label { line-height: 1.4; }
  .feedback {
    block-size: 1.25rem;
    min-inline-size: 0;
    align-content: center;
    white-space: nowrap;
    opacity: 0;
  }
  .feedback.visible { opacity: 1; }
  .cards {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(100%, 18rem), 1fr));
    gap: var(--bb-space-4);
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .cards > li { display: grid; min-inline-size: 0; }
  .list :global(.item) { display: grid; grid-template-rows: auto 1fr; block-size: 100%; }
  .expand { position: absolute; top: 8px; right: 8px; border-radius: var(--bb-radius-sm); background: var(--bb-bg-1); }
  .thumb {
    position: relative;
    display: grid;
    place-items: center;
    aspect-ratio: 16 / 9;
    background: linear-gradient(150deg, var(--bb-elev-2), var(--bb-bg-1));
    color: var(--bb-white);
  }
  .thumb-icon { display: grid; opacity: 0.55; }
  .body { display: grid; grid-template-rows: auto 2.75rem auto; gap: var(--bb-space-3); padding: var(--bb-space-4); }
  .name { display: flex; align-items: center; justify-content: space-between; gap: var(--bb-space-3); min-inline-size: 0; }
  .item-actions { display: flex; align-items: center; justify-content: space-between; gap: var(--bb-space-3); }
  .edit { min-inline-size: 5.5rem; }
  .list :global(.tile-card) {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: var(--bb-space-2);
    inline-size: 100%;
    block-size: 100%;
    min-block-size: 12rem;
    padding: var(--bb-space-4);
    color: inherit;
    font: inherit;
    text-align: center;
    cursor: pointer;
  }
  .list :global(.tile-card:disabled) { cursor: default; }
  .tile-title { display: block; inline-size: 100%; min-inline-size: 0; font-weight: 700; line-height: 1.4; }
  .tile-body { display: block; inline-size: 100%; min-inline-size: 0; block-size: 2.5em; line-height: 1.25; }
  .hidden-form { display: none; }
  @media (prefers-reduced-motion: no-preference) {
    .feedback { transition: opacity var(--bb-dur-fast) var(--bb-ease-out-expo); }
  }
  @media (max-width: 1100px) {
    .cards { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  }
  @media (max-width: 640px) {
    .cards { grid-template-columns: minmax(0, 1fr); }
  }
</style>
