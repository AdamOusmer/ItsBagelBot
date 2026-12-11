// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { Session } from '#lib/server/session';
import type { Locale } from '@bagel/kit/i18n';
import type { AccountState } from '#lib/server/services';
import type { EdgeOutcome } from '#lib/server/edge-cache';

declare global {
  namespace App {
    interface Locals {
      session: Session | null;
      locale: Locale;
      cursorEnabled: boolean;
      accountState?: { value: AccountState } | { ghost: true };
      edgeOutcome?: EdgeOutcome;
      edgeCacheTag?: string;
      edgeTtlCapSec?: number;
    }
    interface PageData {
      role?: 'streamer' | 'mod';
      displayName?: string;
      locale?: Locale;
      cursorEnabled?: boolean;
      connected?: Record<string, boolean>;
    }
    interface PageState {
      importing?: boolean;
      poweredLink?: string;
      songsLink?: string;
    }
  }
}

export {};
