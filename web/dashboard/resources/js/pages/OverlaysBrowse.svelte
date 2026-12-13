<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { goto } from '$app/navigation';
  import { page } from '$app/state';
  import { getI18n } from '@bagel/kit/i18n/context';
  import { defaultSongsConfig, defaultPoweredConfig, poweredPreviewUrl, type SongStyle } from '@bagel/kit/overlays';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import ButtonLink from '@bagel/ui/svelte/ButtonLink.svelte';
  import PageHero from '@bagel/ui/svelte/PageHero.svelte';
  import { toast } from '@bagel/ui/svelte/toast';
  import { postAction } from '#lib/client-actions.svelte';
  import { songsFields } from '#lib/routes/overlays/songs-form';
  import SongCatalog from '#lib/routes/overlays/SongCatalog.svelte';
  import type { SystemSettings } from '#lib/wire/overlays';

  let { target, previewOrigin, isPremium }: {
    target: SystemSettings | null;
    previewOrigin: string;
    isPremium: boolean;
  } = $props();
  const { t } = getI18n();
  let busy = $state(false);
  const title = $derived(target ? t('overlays.changeStyle') : t('overlays.songBrowse'));
  const editor = $derived('/overlays/songqueue?id=' + target?.id);
  const linkState = () => ({ songsLink: page.state?.songsLink });
  type Added = { id: number; url?: string };

  async function run(action: () => Promise<unknown>) {
    if (busy) return;
    busy = true;
    try {
      await action();
    } catch {
      toast('danger', t('overlays.listFailed'));
    } finally {
      busy = false;
    }
  }

  async function added(item: Added | null) {
    if (!item?.id) return toast('danger', t('overlays.listFailed'));
    await goto('/overlays/hub', { state: { createdOverlay: item } });
  }

  async function add(template: string, style?: SongStyle) {
    const body = new FormData();
    body.set('template', template);
    if (style) body.set('style', style);
    await added(await postAction<Added>('add', body));
  }

  async function choose(style: SongStyle) {
    if (!target) return add('songqueue', style);
    if (style !== target.songs.style) {
      const body = new FormData();
      for (const [key, value] of Object.entries(songsFields({ ...target.songs, style }))) body.set(key, value);
      body.set('id', String(target.id));
      body.set('expected_rev', String(target.revision));
      const reply = await postAction<{ ok?: boolean; conflict?: boolean }>('savesongs', body, '/overlays/songqueue');
      if (!reply?.ok) return toast('danger', t(reply?.conflict ? 'overlays.conflict' : 'overlays.saveFailed'));
    }
    await goto(editor, { state: linkState(), replace: true });
  }

</script>

<svelte:head><title>{title}</title></svelte:head>
<section class="screen active">
  <div class="intro">
    <PageHero class="library-hero" eyebrow={t('nav.overlays')} {title} />
    <div class="back">
      {#if target}
        <Button variant="ghost" size="sm" disabled={busy} onclick={() => goto(editor, { state: linkState(), replace: true })}>{t('common.cancel')}</Button>
      {:else}
        <ButtonLink variant="ghost" size="sm" href="/overlays/hub">{t('overlays.yours')}</ButtonLink>
      {/if}
    </div>
  </div>
  <SongCatalog config={target?.songs ?? defaultSongsConfig()} {previewOrigin} adding={!target} {busy}
    powered={target ? undefined : poweredPreviewUrl(defaultPoweredConfig(), isPremium, previewOrigin)}
    onAddPowered={() => run(() => add('powered'))} onPick={(style) => run(() => choose(style))} />
</section>

<style>
  .intro { position: relative; margin-block-end: var(--bb-space-5); }
  .intro :global(.library-hero) {
    --page-hero-title-lines: 1;
    --page-hero-title-lines-phone: 1;
    --page-hero-title-size: clamp(2.25rem, 5vw, 4rem);
    min-height: 0;
    padding: 2.25rem 1rem;
    border-radius: var(--bb-radius-lg);
  }
  .back { position: absolute; inset-inline-end: var(--bb-space-3); inset-block-start: var(--bb-space-3); }
  @media (max-width: 760px) {
    .intro :global(.library-hero) { padding-block: 3.5rem 1.5rem; }
    .back { inset-block-start: var(--bb-space-1); }
  }
</style>
