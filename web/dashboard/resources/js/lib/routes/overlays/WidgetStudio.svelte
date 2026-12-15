<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import ChatPreview from '@bagel/kit/components/chatbox/ChatPreview.svelte';
  import ChatSettings from '@bagel/kit/components/chatbox/ChatSettings.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import { chatPreviewSize, completeSettings, type Settings, type ChatWidget } from '@bagel/kit/chatbox';
  import type { SystemSettings } from '#lib/wire/overlays';
  import { OverlayEditor } from './overlay-editor.svelte';
  import PreviewStage from './PreviewStage.svelte';
  import StudioFrame from './StudioFrame.svelte';
  import SystemLink from './SystemLink.svelte';

  let { settings, widget, page = false }: {
    settings: Pick<SystemSettings, 'id' | 'revision'>;
    widget: ChatWidget;
    page?: boolean;
  } = $props();
  const { t } = getI18n();
  const kind = $derived(widget.kind);
  const editor = new OverlayEditor<Settings>({
    settings: () => settings,
    read: () => completeSettings(widget.settings),
    fields: config => ({ widget: JSON.stringify({ kind, settings: config }) }),
    action: 'savewidget'
  });
</script>

<StudioFrame {page} title={t(`overlayEditor.kind.${kind}`)} {editor}>
  {#snippet source()}
    <SystemLink id={settings.id} sourceWidth={chatPreviewSize.width} sourceHeight={chatPreviewSize.height}
      lockRotation={editor.dirty || editor.status === 'saving'} />
  {/snippet}
  {#snippet inspector()}
    <ChatSettings settings={editor.config} update={editor.change} />
  {/snippet}
  {#snippet children(_stylesOpen, comparing)}
    <PreviewStage {page} stylesOpen={false} {comparing} wide={false} backdrop="dark"
      ratio={chatPreviewSize.width / chatPreviewSize.height}>
      <div class="studio-scene" aria-label={t(`overlayEditor.kindHint.${kind}`)} role="img">
        <ChatPreview widget={{ kind, settings: comparing ? editor.saved : editor.config }} />
      </div>
    </PreviewStage>
  {/snippet}
</StudioFrame>

<style>
  .studio-scene { position: absolute; inset: 0; }
</style>
