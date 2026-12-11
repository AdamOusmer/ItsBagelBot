// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import '../css/public.css';
import { enhanceShell } from './public/shell';

type PageModule = { mount: () => void };

const PAGES: Record<string, () => Promise<PageModule>> = {
  stats: () => import('./public/stats'),
  leaderboard: () => import('./public/leaderboard'),
  commands: () => import('./public/commands'),
  queue: () => import('./public/queue'),
  songqueue: () => import('./public/queue'),
  login: () => import('./public/login')
};

enhanceShell();
void PAGES[document.body.dataset.page ?? '']?.().then((page) => page.mount());
