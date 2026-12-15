<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import type { Snippet } from 'svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';

  let { id, label, sourceHeight = 1080, backdrop, safe, children }: {
    id: string;
    label: string;
    sourceHeight?: number;
    backdrop: string;
    safe: boolean;
    children: Snippet;
  } = $props();
  const { t } = getI18n();
</script>

<div class="scene-frame">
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
  <div class={["stage", backdrop]}>
    {@render children()}
    {#if safe}<div class="safe" aria-hidden="true"></div>{/if}
  </div>
</div>

<style>
  .scene-frame {
    --scene-head-h: 1.5rem;
    --scene-gap: var(--bb-space-3);
    display: grid;
    flex: 1;
    grid-template-rows: auto minmax(var(--scene-min, 18rem), 1fr);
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
    min-block-size: 0;
    overflow: hidden;
    border-radius: var(--bb-radius-sm);
    background-color: color-mix(in srgb, var(--bb-gray-4-dark) 55%, var(--bb-gray-5-dark));
    box-shadow: inset 0 0 0 1px rgba(var(--bb-white-rgb), 0.08), 0 16px 48px rgba(var(--bb-shadow-rgb), 0.55);
  }
  .bright { background: #ede9df; }
  .stream {
    background: radial-gradient(ellipse at 20% 20%, #396e73, transparent 60%),
      radial-gradient(ellipse at 80% 85%, #984e4f, transparent 65%), #25223d;
  }
  .safe { position: absolute; inset: 5%; border: 1px dashed white; mix-blend-mode: difference; pointer-events: none; }
  @container (width < 30rem) {
    .scene-label { grid-template-columns: minmax(0, 1fr); gap: var(--bb-space-1); }
    .size { text-align: start; }
  }
</style>
