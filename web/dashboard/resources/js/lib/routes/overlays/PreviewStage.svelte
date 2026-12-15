<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import type { Snippet } from 'svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import '@bagel/ui/styles/elements/dot-canvas.css';
  import Badge from '@bagel/ui/svelte/Badge.svelte';

  let { page, stylesOpen, wide, comparing, backdrop, children }: {
    page: boolean;
    stylesOpen: boolean;
    wide: boolean;
    comparing: boolean;
    backdrop: string;
    children: Snippet;
  } = $props();
  const { t } = getI18n();
</script>

<div class="canvas" class:embedded={!page}>
  <div class={['backdrop', backdrop, backdrop === 'dark' && 'bb-dot-canvas']}></div>
  <div class="stage-area" class:has-left={stylesOpen}>
    <div class="stage-frame" class:is-wide={wide}>
      {@render children()}
      {#if comparing}
        <div class="compare-badge"><Badge shape="pill" tone="paid">{t('overlays.studio.saved')}</Badge></div>
      {/if}
    </div>
  </div>
</div>

<style>
  .canvas, .backdrop {
    position: absolute;
    inset: 0;
    pointer-events: none;
  }
  .canvas.embedded { position: relative; }
  .embedded .stage-area { position: relative; inset: auto; }
  .stage-area {
    position: absolute;
    inset: 76px 392px 84px 24px;
    display: flex;
    align-items: center;
    justify-content: center;
    transition: inset-inline-start var(--bb-dur-base) var(--bb-ease-out-expo);
  }
  .stage-area.has-left {
    inset-inline-start: 300px;
  }
  .stage-frame {
    position: relative;
    width: 100%;
    max-width: 1000px;
    max-height: 100%;
    aspect-ratio: 16 / 9;
  }
  .stage-frame.is-wide {
    aspect-ratio: auto;
    height: 164px;
  }
  .backdrop.dark { opacity: 0.48; }
  .backdrop.bright {
    background: radial-gradient(ellipse 80% 70% at 20% 10%, var(--bb-paper), var(--bb-paper-cluster) 75%);
  }
  .backdrop.stream {
    background:
      radial-gradient(circle at 22% 28%, rgba(74, 114, 168, 0.62), transparent 50%),
      radial-gradient(circle at 78% 24%, rgba(216, 191, 145, 0.45), transparent 48%),
      radial-gradient(circle at 58% 82%, rgba(47, 115, 95, 0.62), transparent 54%),
      linear-gradient(145deg, #1b2233 0%, #241e2e 50%, #192624 100%);
  }
  .compare-badge {
    position: absolute;
    top: 14px;
    left: 50%;
    transform: translateX(-50%);
    pointer-events: none;
  }
  @media (max-width: 1279px) {
    .canvas:not(.embedded) .stage-area { inset: 76px 16px 84px; }
  }
  @media (max-width: 760px) {
    .canvas:not(.embedded) .stage-area { inset: 134px 16px 148px; }
  }
</style>
