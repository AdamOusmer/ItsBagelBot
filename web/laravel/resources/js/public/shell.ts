// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { fillBolotas } from '@bagel/ui/lib/enhance/bolota';
import { enhanceCursor } from '@bagel/ui/lib/enhance/cursor';
import { enhanceFooter } from '@bagel/ui/lib/enhance/footer';
import { enhanceLanguageSwitcher } from '@bagel/ui/lib/enhance/language-switcher';
import { enhanceLightField } from '@bagel/ui/lib/enhance/light-field';
import { enhanceNav } from '@bagel/ui/lib/enhance/nav';
import { enhanceReadingProgress } from '@bagel/ui/lib/enhance/reading-progress';
import { observeReveal } from '@bagel/ui/lib/reveal';
import { initLenis } from '@bagel/ui/lib/smooth-scroll';
import { defineTextFit } from '@bagel/ui/lib/text-fit';

function reloadOnRestore(): void {
  window.addEventListener('pageshow', (event) => {
    if (event.persisted) location.reload();
  });
}

export function enhanceShell(): void {
  defineTextFit();
  enhanceNav();
  enhanceLanguageSwitcher();
  enhanceReadingProgress();
  enhanceCursor();
  enhanceLightField();
  enhanceFooter();
  observeReveal(document);
  fillBolotas();
  void initLenis();
  reloadOnRestore();
}
