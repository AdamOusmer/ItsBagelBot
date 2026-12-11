// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { playHeroTitle } from '@bagel/kit/login-hero';

export function mount(): void {
  const title = document.querySelector<HTMLElement>('[data-hero-title]');
  playHeroTitle(title, Array.from(title?.querySelectorAll<HTMLElement>('.word') ?? []));
}
