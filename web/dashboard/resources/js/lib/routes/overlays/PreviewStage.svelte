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

<div class="stage-area" class:has-left={stylesOpen} class:embedded={!page}>
  <div class={['stage-frame', backdrop, backdrop === 'dark' && 'bb-dot-canvas']} class:is-wide={wide}>
    {@render children()}
    {#if comparing}
      <div class="compare-badge"><Badge shape="pill" tone="paid">{t('overlays.studio.saved')}</Badge></div>
    {/if}
  </div>
</div>

<style>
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
    border-radius: var(--bb-radius-lg);
    overflow: hidden;
    box-shadow: inset 0 0 0 1px rgba(var(--bb-white-rgb), 0.08), var(--bb-depth-3);
    transition: background var(--bb-dur-base) var(--bb-ease-out-expo);
  }
  .stage-frame.is-wide {
    aspect-ratio: auto;
    height: 164px;
  }
  .stage-frame.dark { background-color: var(--bb-bg-1); }
  .stage-frame.bright {
    background: radial-gradient(ellipse 80% 70% at 20% 10%, var(--bb-paper), var(--bb-paper-cluster) 75%);
  }
  .stage-frame.stream {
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
  .stage-area.embedded { position: relative; inset: auto; }
  @media (max-width: 1279px) {
    .stage-area:not(.embedded) { inset: 76px 16px 84px; }
  }
  @media (max-width: 760px) {
    .stage-area:not(.embedded) { inset: 134px 16px 148px; }
  }
</style>
