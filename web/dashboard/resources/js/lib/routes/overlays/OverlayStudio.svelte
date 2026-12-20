<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { untrack } from 'svelte';
  import { goto } from '$app/navigation';
  import { getI18n } from '@bagel/kit/i18n/context';
  import type { SystemSettings } from '#lib/wire/overlays';
  import McsrControls from './McsrControls.svelte';
  import { mcsrConfig } from './mcsr';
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

  let { settings, previewOrigin, powered = false, ranked = false, premium = false, page = false }: {
    settings: SystemSettings;
    previewOrigin: string;
    powered?: boolean;
    ranked?: boolean;
    premium?: boolean;
    page?: boolean;
  } = $props();

  const { t } = getI18n();
  const draft = getOverlayDraft();
  const editor = new OverlayEditor<StudioConfig>({
    settings: () => settings,
    read: () => ranked ? mcsrConfig(settings.widget?.settings) : powered ? settings.config : settings.songs,
    fields: config => {
      if ('kind' in config) return { settings: JSON.stringify(config.settings) };
      return 'directions' in config ? poweredFields(config) : songsFields(config);
    },
    action: untrack(() => powered || ranked ? 'save' : 'savesongs')
  });
  untrack(() => {
    const previous = matchingDraft(draft.current, settings);
    if (previous) editor.change(previous);
    draft.current = undefined;
  });

  const config = $derived(editor.config);
  const height = $derived(config.style === 'stripwide' ? 96 : 1080);
  const library = $derived('/overlays/browse/' + (ranked ? 'mcsr' : powered ? 'support' : 'spotify') + '?id=' + settings.id);

  async function changeStyle() {
    if (editor.status === 'saving') return;
    draft.current = { id: settings.id, revision: editor.revision, config };
    await goto(library);
  }
</script>

<StudioFrame {page} title={ranked ? 'MCSR Ranked · ' + t('overlays.mcsr.' + config.style) : t(powered ? 'overlays.poweredTitle' : 'overlays.songsTitle')} {editor} {library}>
  {#snippet gallery(close)}
    <StyleGallery {close} onBrowse={page ? changeStyle : undefined} {config} {premium} {previewOrigin} onPick={editor.change} />
  {/snippet}
  {#snippet source()}
    <SystemLink id={settings.id} sourceWidth={ranked ? 640 : undefined} sourceHeight={ranked ? 300 : height} />
  {/snippet}
  {#snippet inspector()}
    {#if 'kind' in config}
      <McsrControls config={config.settings} onChange={next => editor.change(mcsrConfig(next))} />
    {:else if 'directions' in config}
      <PoweredControls {config} onChange={editor.change} />
    {:else}
      <SongsControls {config} onChange={editor.change} />
    {/if}
  {/snippet}
  {#snippet children(comparing, tools)}
    <StudioPreview {tools} config={comparing ? editor.saved : config} {page} {premium} {previewOrigin} {comparing}
      label={ranked ? 'MCSR Ranked' : t(powered ? 'overlays.previewFrame' : 'overlays.songsPreviewFrame')} />
  {/snippet}
</StudioFrame>
