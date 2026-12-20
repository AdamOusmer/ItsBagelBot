// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

type RunTone = 'live' | 'quiet' | 'warning' | 'danger' | 'neutral';

export const OUTCOME_TONE: Record<string, RunTone> = {
  ok: 'live',
  skipped: 'quiet',
  partial: 'warning',
  failed: 'danger',
  limited: 'warning'
};

export const STATUS_TONE: Record<string, RunTone> = {
  ok: 'live',
  sent: 'neutral',
  skipped: 'quiet',
  unsupported: 'neutral',
  failed: 'danger',
  limited: 'warning'
};
