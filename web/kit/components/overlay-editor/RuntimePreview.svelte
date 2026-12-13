<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { OverlayRuntime } from '../../overlay-runtime';
  import type { OverlayAsset, OverlayDocument, OverlayWidget } from '../../lib/overlay-document';
  import { sampleEvent, type EmulationBus } from '../../lib/overlay-editor/emulate';

  type Preview = {
    widget: OverlayWidget;
    assets: Record<string, OverlayAsset>;
    scale: number;
    document?: never;
  } | { document: OverlayDocument; widget?: never; assets?: never; scale?: never };

  let props: Preview & { events?: EmulationBus } = $props();
  let width = $state(0);
  let host: HTMLDivElement | undefined = $state();
  let runtime = $state.raw<OverlayRuntime>();

  $effect(() => {
    if (!host) return;
    const mounted = new OverlayRuntime(host, { preview: true, staticPreview: !!props.document });
    runtime = mounted;
    return () => mounted.dispose();
  });

  $effect(() => {
    if (props.document) runtime?.scale(width / props.document.width);
  });

  $effect(() => props.events?.subscribe((event) => runtime?.event(event)));

  $effect(() => {
    if (props.document) {
      runtime?.setDocument(props.document);
      runtime?.event(sampleEvent('follow', 1));
      return;
    }
    const { widget, assets, scale } = props;
    const placed = { ...widget, x: 0, y: 0, rotation: 0, opacity: 1, hidden: false };
    runtime?.setDocument({ width: widget.w, height: widget.h, widgets: [placed], assets });
    runtime?.scale(scale);
  });
</script>

<div bind:this={host} bind:clientWidth={width} style:position="relative" style:width="100%" style:height="100%" style:overflow="hidden"></div>
