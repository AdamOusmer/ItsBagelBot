<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { enhance, type SubmitFunction } from '$app/forms';
  import { getI18n } from '@bagel/kit/i18n/context';
  import hills from '@bagel/ui/assets/hills.svg';
  import lake from '@bagel/kit/components/billing/lake.svg?url';
  import WidgetArt from '@bagel/ui/drawings/WidgetArt.svelte';
  import ButtonLink from '@bagel/ui/svelte/ButtonLink.svelte';
  import ConfirmDialog from '@bagel/ui/svelte/ConfirmDialog.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import IconButton from '@bagel/ui/svelte/IconButton.svelte';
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
  const sourceSizes: Partial<Record<OverlayView['template'], { sourceWidth: number; sourceHeight: number }>> = {
    mcsr: { sourceWidth: 640, sourceHeight: 300 },
    pet: { sourceWidth: 1920, sourceHeight: 1080 }
  };
  let busyId = $state<number | null>(null);
  let error = $state('');
  let preview = $state<OverlayView | null>(null);
  let deleteTarget = $state<OverlayView | null>(null);
  let deleteForm = $state<HTMLFormElement>();

  const ordered = $derived([...overlays].sort((a, b) => b.id - a.id));

  function nameOf(overlay: OverlayView) {
    if (overlay.widget?.kind === 'mcsr') {
      return 'MCSR Ranked · ' + t('overlays.mcsr.' + (overlay.widget.settings.layout ?? 'detailed')) + ' #' + overlay.id;
    }
    if (overlay.template === 'pet') return t('overlays.pet.title');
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
  <ul class="gallery">
    {#each ordered as overlay (overlay.id)}
      {@const name = nameOf(overlay)}
      {@const config = overlay.widget ?? overlay.songs ?? overlay.config}
      {@const editor = editorUrl(overlay.template, overlay.id)}
      <li class="item" aria-busy={busyId === overlay.id}>
        <div class="thumb" class:music={overlay.template === 'songqueue'}>
          <img class="landscape" src={overlay.template === 'songqueue' ? hills : lake} alt="" />
          {#if config}
            <OverlayPreview mode="landscape" {config} {name} {previewOrigin} {premium} />
            <div class="expand">
              <IconButton label={t('overlays.libraryPreview') + ' · ' + name} aria-haspopup="dialog"
                onclick={() => preview = overlay}><Icon name="expand" size={16} /></IconButton>
            </div>
          {:else}
            <Icon name="overlay" size={32} />
          {/if}
        </div>
        <div class="caption">
          <div class="name">
            <Heading level={5} as="h2"><bb-fit><span data-fit="">{name}</span></bb-fit></Heading>
          </div>
          <div class="actions">
            <SystemLink compact id={overlay.id} disabled={busy} {...sourceSizes[overlay.template]} />
            <ButtonLink size="sm" variant="secondary" href={editor} aria-label={t('overlays.editNamed', { name })}>
              {t('overlays.edit')}
            </ButtonLink>
            <IconButton size="sm" label={t('common.delete')} tone="danger" tooltip disabled={busy} onclick={() => deleteTarget = overlay}>
              <Icon name="trash" size={16} />
            </IconButton>
          </div>
        </div>
      </li>
    {:else}
      <li class="empty">
        <WidgetArt music />
        <Heading level={5} as="h2">{t('overlays.emptyTitle')}</Heading>
        <Text tone="muted" size="sm">{t('overlays.emptyBody')}</Text>
        <ButtonLink href="/overlays/browse" variant="secondary">{t('overlays.songBrowse')}</ButtonLink>
      </li>
    {/each}
  </ul>
</section>

{#if preview}
  {@const config = preview.widget ?? preview.songs ?? preview.config}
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
  onCancel={() => { deleteTarget = null; error = ''; }}
>
  {#if error}<Text as="div" size="sm" tone="danger" role="alert">{error}</Text>{/if}
</ConfirmDialog>

<style>
  .gallery {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: var(--bb-space-7) clamp(20px, 2.5vw, 36px);
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .item { min-width: 0; container: overlay-item / inline-size; }
  .thumb {
    position: relative;
    display: grid;
    place-items: center;
    overflow: hidden;
    aspect-ratio: 16 / 9;
    border-radius: var(--bb-radius-md);
    background: radial-gradient(ellipse at 65% 52%, #538579, transparent 65%), linear-gradient(155deg, #101923, #28445a);
  }
  .thumb.music { background: linear-gradient(165deg, #181b28, #34414a 55%, #26242a); }
  .landscape { position: absolute; inset: 0; width: 100%; height: 100%; pointer-events: none; opacity: .82; }
  .expand { position: absolute; top: 8px; right: 8px; }
  .caption, .actions { display: flex; align-items: center; gap: var(--bb-space-2); }
  .caption { padding-top: var(--bb-space-4); justify-content: space-between; gap: var(--bb-space-3); }
  .name { min-width: 0; flex: 1; }
  .empty { grid-column: 1 / -1; display: grid; justify-items: center; gap: var(--bb-space-4); text-align: center; }
  .hidden-form { display: none; }
  @container overlay-item (width < 32rem) {
    .caption { flex-direction: column; align-items: stretch; }
    .actions { flex-wrap: wrap; }
  }
  @media (max-width: 970px) {
    .gallery { grid-template-columns: minmax(0, 1fr); }
  }
</style>
