<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import type { Snippet } from 'svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import '@bagel/ui/styles/elements/dot-canvas.css';

  let { id, label, sourceHeight = 1080, width = $bindable(0), height = $bindable(0), pan = false, children }: {
    id: string;
    label: string;
    sourceHeight?: number;
    width?: number;
    height?: number;
    pan?: boolean;
    children: Snippet;
  } = $props();
  const { t } = getI18n();
</script>

<div class="scene-frame" class:pan>
  <div class="scene-label">
    <Heading level={6} as="h2" {id}>
      <bb-fit><span data-fit="">{label}</span></bb-fit>
    </Heading>
    <div class="size bb-fit-box">
      <Text as="span" size="xs" tone="muted" mono>
        <bb-fit><span data-fit="">{t('overlays.obsHint', { height: String(sourceHeight) })}</span></bb-fit>
      </Text>
    </div>
  </div>
  <div class="stage bb-dot-canvas" class:bb-scroll={pan} bind:clientWidth={width} bind:clientHeight={height}>
    {@render children()}
  </div>
</div>

<style>
  .scene-frame {
    --scene-head-h: 1.5rem;
    --scene-gap: var(--bb-space-3);
    display: grid;
    grid-template-rows: auto auto;
    grid-template-columns: minmax(0, 1fr);
    gap: var(--scene-gap);
    min-block-size: 0;
    container-type: inline-size;
  }
  .scene-label {
    min-block-size: var(--scene-head-h);
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 1.4fr);
    align-items: center;
    gap: var(--bb-space-3);
  }
  .size { min-inline-size: 0; text-align: end; white-space: nowrap; }
  .stage {
    position: relative;
    justify-self: center;
    inline-size: 100%;
    aspect-ratio: 16 / 9;
    overflow: hidden;
    border-radius: var(--bb-radius-sm);
    background-color: color-mix(in srgb, var(--bb-gray-4-dark) 55%, var(--bb-gray-5-dark));
    box-shadow: inset 0 0 0 1px rgba(var(--bb-white-rgb), 0.08), 0 16px 48px rgba(var(--bb-shadow-rgb), 0.55);
  }
  .pan { flex: 1; grid-template-rows: auto minmax(var(--scene-min, 18rem), 1fr); }
  .pan .stage { min-block-size: 0; aspect-ratio: auto; overflow-x: auto; }
  @media (min-width: 1024px) {
    .scene-frame:not(.pan) .stage { inline-size: min(100cqi, (100cqb - var(--scene-head-h) - var(--scene-gap)) * 16 / 9); }
  }
  @container (width < 30rem) {
    .scene-label { grid-template-columns: minmax(0, 1fr); gap: var(--bb-space-1); }
    .size { text-align: start; }
  }
</style>
