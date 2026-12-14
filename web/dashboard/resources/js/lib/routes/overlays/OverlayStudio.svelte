<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { untrack } from 'svelte';
  import { goto } from '$app/navigation';
  import { getI18n } from '@bagel/kit/i18n/context';
  import StudioLayout from './StudioLayout.svelte';
  import Stack from '@bagel/ui/svelte/Stack.svelte';
  import type { SystemSettings } from '#lib/wire/overlays';
  import { songsFields } from './songs-form';
  import { poweredFields } from './powered-form';
  import { getOverlayDraft, matchingDraft, studioPreviewUrl, type StudioConfig } from './links';
  import { OverlayEditor } from './overlay-editor.svelte';
  import StyleGallery from './StyleGallery.svelte';
  import PoweredControls from './PoweredControls.svelte';
  import SystemLink from './SystemLink.svelte';
  import StudioFrame from './StudioFrame.svelte';
  import SongsControls from './SongsControls.svelte';
  import StudioPreview from './StudioPreview.svelte';

  let { settings, previewOrigin, powered = false, premium = false, page = false }: {
    settings: SystemSettings;
    previewOrigin: string;
    powered?: boolean;
    premium?: boolean;
    page?: boolean;
  } = $props();

  const { t } = getI18n();
  const draft = getOverlayDraft();
  const editor = new OverlayEditor<StudioConfig>({
    settings: () => settings,
    read: () => powered ? settings.config : settings.songs,
    fields: config => 'directions' in config ? poweredFields(config) : songsFields(config),
    action: untrack(() => powered ? 'save' : 'savesongs')
  });
  untrack(() => {
    const previous = matchingDraft(draft.current, settings);
    if (previous) editor.change(previous);
    draft.current = undefined;
  });

  const config = $derived(editor.config);
  const previewSrc = $derived(studioPreviewUrl(config, previewOrigin, premium));
  const library = $derived('/overlays/browse/' + (powered ? 'support' : 'spotify') + '?id=' + settings.id);

  async function changeStyle() {
    if (editor.status === 'saving') return;
    draft.current = { id: settings.id, revision: editor.revision, config };
    await goto(library);
  }
</script>

{#snippet gallery()}
  <StyleGallery onBrowse={page ? changeStyle : undefined} {config} {premium} {previewOrigin} onPick={editor.change} />
{/snippet}

<StudioFrame {page} titleId={powered ? 'powered-title' : 'songs-title'}
  title={t(powered ? 'overlays.poweredTitle' : 'overlays.songsTitle')}
  intro={t(powered ? 'overlays.poweredIntro' : 'overlays.songsIntro')} {editor} {library}>
  <StudioLayout>
    {#snippet preview()}
      <StudioPreview src={previewSrc} {config} label={t(powered ? 'overlays.previewFrame' : 'overlays.songsPreviewFrame')} />
      {#if page}<SystemLink id={settings.id} />{/if}
    {/snippet}
      {#if 'directions' in config}
        <Stack gap={5}><PoweredControls {gallery} {config} onChange={editor.change} /></Stack>
      {:else}
        <SongsControls {gallery} {config} onChange={editor.change} />
      {/if}
  </StudioLayout>
</StudioFrame>
