<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { chatPreviewSize, type ChatWidget } from '../../lib/chatbox';
  import { getI18n } from '../../lib/i18n/context';
  import { Chatbox } from '../../chatbox/renderer';
  import '../../../../overlays/kinds/chatbox/chatbox.css';
  import '../../../../overlays/kinds/chatbox/styles/clean.css';
  import '../../../../overlays/kinds/chatbox/styles/boxed.css';
  import '../../../../overlays/kinds/chatbox/styles/bubbles.css';
  import '../../../../overlays/kinds/chatbox/styles/studio.css';

  const { t } = getI18n();
  let host: HTMLDivElement;
  let { widget }: { widget: ChatWidget } = $props();
  let width = $state(0);
  let height = $state(0);
  const { width: w, height: h } = chatPreviewSize;
  const scale = $derived(Math.min(width / w, height / h));

  $effect(() => {
    const view = new Chatbox(host, { ...widget.settings, fade: 0 });
    const at = new Date().toISOString();
    const messages = [
      { name: 'Toasty', color: '#f2cc86', badges: ['subscriber'], text: t('overlayEditor.ui.chatAgain') },
      { name: 'LunaFox', color: '#97dfba', badges: ['moderator'], text: t('overlayEditor.ui.chatWall') },
      { name: 'Sami', color: '#b2dafc', badges: [], text: t('overlayEditor.ui.chatMissed') }
    ];
    view.append(messages.map(({ name, color, badges, text }, seq) => ({
      id: 'preview-' + seq, kind: 'chat', seq, at, user: { name, color }, badges, message: { text }
    })));
    return () => view.dispose();
  });
</script>

<div class="viewport" bind:clientWidth={width} bind:clientHeight={height} aria-hidden="true">
  <div class="preview" bind:this={host} style:width={w + 'px'} style:height={h + 'px'} style:transform={'scale(' + scale + ')'}></div>
</div>

<style>
  .viewport { position: absolute; inset: 0; display: flex; align-items: center; justify-content: center; overflow: hidden; pointer-events: none; }
  .preview { position: relative; flex: none; }
</style>
