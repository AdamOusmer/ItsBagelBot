<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import ChatPreview from '@bagel/kit/components/chatbox/ChatPreview.svelte';
  import ChatSettings from '@bagel/kit/components/chatbox/ChatSettings.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import { completeSettings, type Settings, type ChatWidget } from '@bagel/kit/chatbox';
  import type { SystemSettings } from '#lib/wire/overlays';
  import { OverlayEditor } from './overlay-editor.svelte';
  import StudioFrame from './StudioFrame.svelte';
  import StudioLayout from './StudioLayout.svelte';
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

<StudioFrame {page} titleId={'widget-' + settings.id} title={t(`overlayEditor.kind.${kind}`)}
  intro={t(`overlayEditor.kindHint.${kind}`)} {editor}>
  <StudioLayout scrollExpanded>
    {#snippet preview()}
      <div class="studio-scene">
        <ChatPreview widget={{ kind, settings: editor.config }} />
      </div>
      {#if page}<SystemLink id={settings.id} />{/if}
    {/snippet}
    <ChatSettings settings={editor.config} update={editor.change} />
  </StudioLayout>
</StudioFrame>

<style>
  .studio-scene {
    position: relative;
    min-block-size: var(--scene-min);
    aspect-ratio: 5 / 4;
    border-radius: var(--bb-radius-md);
    background: var(--bb-elev-2);
  }
</style>
