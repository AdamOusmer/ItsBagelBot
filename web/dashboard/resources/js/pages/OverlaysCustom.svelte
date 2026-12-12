<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { goto, trackPage } from '$app/navigation';
  import { page } from '$app/state';
  import { untrack } from 'svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import { actionFetch, guardEdits } from '@bagel/kit/inertia';
  import OverlayEditor from '@bagel/kit/components/overlay-editor/OverlayEditor.svelte';
  import type { OverlayDocument } from '@bagel/kit/overlay-document';
  import {
    blankDocument, createOverlay, fromServed, parseSize, resizeCanvas, templateNames, type SaveOutcome
  } from '@bagel/kit/overlay-editor';
  import ButtonLink from '@bagel/ui/svelte/ButtonLink.svelte';
  import ConfirmDialog from '@bagel/ui/svelte/ConfirmDialog.svelte';
  import PageNotice from '#lib/components/shared/PageNotice.svelte';
  import { dashboardMedia } from '#lib/overlay-media';
  import { postSave } from '#lib/routes/overlays/custom/save-client';
  import type { OverlaysCustomPageData } from '#lib/wire/overlays';

  let data: OverlaysCustomPageData = $props();
  const { t } = getI18n();

  const OVERLAYS_URL = '/overlays/hub';

  function starterFor(wanted: string | null | undefined): OverlayDocument {
    const template = templateNames.find((name) => name === wanted);
    if (!template) return blankDocument(t('overlayEditor.page.newName'));
    return createOverlay(template, t(`overlayEditor.template.${template}`), (kind) => t(`overlayEditor.kind.${kind}`));
  }

  function seedFor(overlay: OverlaysCustomPageData['overlay']): OverlayDocument {
    if (overlay?.document) return fromServed(overlay.document);
    const search = page.url?.searchParams;
    const starter = starterFor(search?.get('template'));
    const size = parseSize(search?.get('size'));
    return size ? resizeCanvas(starter, size) : starter;
  }

  let seed = $state.raw<OverlayDocument>(blankDocument(t('overlayEditor.page.newName')));
  let overlayId = $state(0);
  let dirty = $state(false);

  function adopt(overlay: OverlaysCustomPageData['overlay']): void {
    seed = seedFor(overlay);
    overlayId = overlay?.id ?? 0;
  }

  untrack(() => adopt(data.overlay));
  $effect(() => {
    const overlay = data.overlay;
    untrack(() => {
      if ((overlay?.id ?? 0) !== overlayId) adopt(overlay);
    });
  });

  const media = dashboardMedia();
  const discard = guardEdits(() => dirty);

  async function save(doc: OverlayDocument): Promise<SaveOutcome> {
    const active = trackPage();
    const draft = seed;
    const reply = await postSave(overlayId, doc, actionFetch);
    if (!reply.ok) return { ok: false, error: reply.error || t('overlayEditor.save.failed') };
    if (!(await active()) || draft !== seed) return reply;
    overlayId = reply.id;
    const target = new URL('/overlays/custom', page.url);
    target.searchParams.set('id', String(reply.id));
    if (target.href !== page.url.href) {
      void goto(target, { replaceState: true });
    }
    return reply;
  }
</script>

<svelte:head><title>{t('overlays.customTitle')}</title></svelte:head>

{#snippet notice()}
  <PageNotice tone="warning" visible={data.missing}>{t('overlayEditor.page.notFound')}</PageNotice>
{/snippet}

{#if data.readOnly}
  <section class="screen active">
    <ButtonLink variant="secondary" href={OVERLAYS_URL}>{t('overlays.customBack')}</ButtonLink>
    <PageNotice tone="info" role="note">{t('overlays.readOnly')}</PageNotice>
  </section>
{:else}
  {#key seed.id}
    <OverlayEditor initial={seed} {media} backHref={OVERLAYS_URL} {notice} onsave={save} ondirty={(value) => (dirty = value)} />
  {/key}
  <ConfirmDialog
    open={discard.open}
    title={t('overlayEditor.page.discardTitle')}
    body={t('overlayEditor.page.discard')}
    confirmLabel={t('overlayEditor.page.discardConfirm')}
    cancelLabel={t('overlayEditor.page.discardKeep')}
    tone="danger"
    onCancel={discard.cancel}
    onConfirm={discard.confirm}
  />
{/if}
