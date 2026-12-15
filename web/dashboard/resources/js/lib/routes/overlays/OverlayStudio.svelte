<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { untrack } from 'svelte';
  import { goto } from '$app/navigation';
  import { getI18n } from '@bagel/kit/i18n/context';
  import type { SystemSettings } from '#lib/wire/overlays';
  import { songsFields } from './songs-form';
  import { poweredFields } from './powered-form';
  import { getOverlayDraft, matchingDraft, type StudioConfig } from './links';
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
  const height = $derived(config.style === 'stripwide' ? 96 : 1080);
  const library = $derived('/overlays/browse/' + (powered ? 'support' : 'spotify') + '?id=' + settings.id);

  async function changeStyle() {
    if (editor.status === 'saving') return;
    draft.current = { id: settings.id, revision: editor.revision, config };
    await goto(library);
  }
</script>

<StudioFrame {page} {powered} {editor} {library} styleName={t(`overlays.songStyleOption.${config.style ?? 'classic'}`)}>
  {#snippet gallery(close)}
    <StyleGallery {close} onBrowse={page ? changeStyle : undefined} {config} {premium} {previewOrigin} onPick={editor.change} />
  {/snippet}
  {#snippet source()}
    <SystemLink id={settings.id} sourceHeight={height} lockRotation={editor.dirty || editor.status === 'saving'} />
  {/snippet}
  {#snippet inspector()}
    {#if 'directions' in config}
      <PoweredControls {config} onChange={editor.change} />
    {:else}
      <SongsControls {config} onChange={editor.change} />
    {/if}
  {/snippet}
  {#snippet children(stylesOpen, comparing)}
    <StudioPreview config={comparing ? editor.saved : config} {page} {stylesOpen} {premium} {previewOrigin} {comparing}
      label={t(powered ? 'overlays.previewFrame' : 'overlays.songsPreviewFrame')} />
  {/snippet}
</StudioFrame>
