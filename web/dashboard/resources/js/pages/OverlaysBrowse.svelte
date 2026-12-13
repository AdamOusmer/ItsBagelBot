<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { goto } from '$app/navigation';
  import { page } from '$app/state';
  import { getI18n } from '@bagel/kit/i18n/context';
  import { defaultSongsConfig, defaultPoweredConfig, poweredPreviewUrl, type SongStyle } from '@bagel/kit/overlays';
  import { createOverlay, templateNames, type Template } from '@bagel/kit/overlay-editor';
  import RuntimePreview from '@bagel/kit/components/overlay-editor/RuntimePreview.svelte';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import ButtonLink from '@bagel/ui/svelte/ButtonLink.svelte';
  import Card from '@bagel/ui/svelte/Card.svelte';
  import Grid from '@bagel/ui/svelte/Grid.svelte';
  import CardHead from '@bagel/ui/svelte/CardHead.svelte';
  import PageHead from '@bagel/ui/svelte/PageHead.svelte';
  import SegmentedControl from '@bagel/ui/svelte/SegmentedControl.svelte';
  import Stack from '@bagel/ui/svelte/Stack.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import { toast } from '@bagel/ui/svelte/toast';
  import { postAction } from '#lib/client-actions.svelte';
  import { postSave } from '#lib/routes/overlays/custom/save-client';
  import { songsFields } from '#lib/routes/overlays/songs-form';
  import SongCatalog from '#lib/routes/overlays/SongCatalog.svelte';
  import PoweredPreview from '#lib/routes/overlays/PoweredPreview.svelte';
  import type { SystemSettings } from '#lib/wire/overlays';

  let { target, previewOrigin, isPremium }: {
    target: SystemSettings | null;
    previewOrigin: string;
    isPremium: boolean;
  } = $props();
  const { t } = getI18n();
  let category = $state('songqueue');
  let busy = $state(false);
  const title = $derived(target ? t('overlays.changeStyle') : t('overlays.songCatalog'));
  const categories = $derived([
    { value: 'songqueue', label: 'Spotify' },
    { value: 'powered', label: t('overlays.banner.title') },
    { value: 'scenes', label: t('overlays.customTitle') }
  ]);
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

  function scene(template: Template) {
    return createOverlay(template, t(`overlayEditor.template.${template}`), (kind) => t(`overlayEditor.kind.${kind}`));
  }

  async function addScene(template: Template) {
    const reply = await postSave(0, scene(template));
    await added(reply.ok ? reply : null);
  }
</script>

<svelte:head><title>{title}</title></svelte:head>
<section class="screen active">
  <PageHead>
    <bb-fit><span data-fit="">{title}</span></bb-fit>
    {#snippet trailing()}
      {#if target}
        <Button variant="ghost" size="sm" disabled={busy} onclick={() => goto(editor, { state: linkState(), replace: true })}>{t('common.cancel')}</Button>
      {:else}
        <ButtonLink variant="ghost" size="sm" href="/overlays/hub">{t('overlays.yours')}</ButtonLink>
      {/if}
    {/snippet}
  </PageHead>
  <Stack gap={5}>
    {#if !target}
      <SegmentedControl options={categories} bind:value={category} label={t('nav.overlays')} />
    {/if}
    {#if target || category === 'songqueue'}
      <Text as="p" size="sm" tone="muted">{t('overlays.songsBanner.title')} · {t('overlays.songsBanner.line')}</Text>
      <SongCatalog config={target?.songs ?? defaultSongsConfig()} {previewOrigin} adding={!target} {busy}
        onPick={(style) => run(() => choose(style))} />
    {:else if category === 'powered'}
      <div class="powered"><PoweredPreview src={poweredPreviewUrl(defaultPoweredConfig(), isPremium, previewOrigin)} /></div>
      <Card>
        <CardHead title={t('overlays.banner.title')}>
          {#snippet actions()}
            <Button size="sm" disabled={busy} onclick={() => run(() => add('powered'))}>{t('overlays.addToLibrary')}</Button>
          {/snippet}
        </CardHead>
        <Text size="sm" tone="muted">{t('overlays.banner.line')}</Text>
      </Card>
    {:else}
      <Grid min="22rem" gap={4}>
        {#each templateNames as template}
          <Card>
            <div class="scene-preview bb-dot-canvas" aria-hidden="true">
              <RuntimePreview document={scene(template)} />
            </div>
            <CardHead title={t(`overlayEditor.template.${template}`)}>
              {#snippet actions()}
                <Button size="sm" disabled={busy} onclick={() => run(() => addScene(template))}>{t('overlays.addToLibrary')}</Button>
              {/snippet}
            </CardHead>
            <Text size="sm" tone="muted">{t(`overlays.portal.caption.${template}`)}</Text>
          </Card>
        {/each}
      </Grid>
    {/if}
  </Stack>
</section>

<style>
  .scene-preview { aspect-ratio: 16 / 9; overflow: hidden; border-radius: var(--bb-radius-sm); pointer-events: none; }
  @media (min-width: 1024px) {
    .powered :global(.scene) { block-size: clamp(22rem, 48dvh, 38rem); }
  }
</style>
