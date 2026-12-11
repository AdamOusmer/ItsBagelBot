// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { moduleSectionLinks } from '@bagel/kit/nav';
import type { ReplayConfig } from '#lib/session-replay';

export type NotificationWire = {
  id: number;
  scope: 'broadcast' | 'direct';
  title: string;
  body: string;
  level: 'info' | 'success' | 'warning' | 'critical';
  created_by_login: string;
  created_at: string;
  expires_at?: string;
  read: boolean;
};

export type BellPeek = { unreadCount: number; notifications: NotificationWire[] };

export type AppLayoutData = {
  moduleNav: ReturnType<typeof moduleSectionLinks>;
  navLabels: Record<string, string>;
  role: string;
  displayName: string;
  login: string;
  impersonatorLogin?: string;
  board: string;
  delegateOf?: string | null;
  delegateLogin?: string;
  sections?: string[];
  bell?: BellPeek;
  authorizedDashboards: { href: string; name: string }[];
  isPremium: boolean;
  isAlpha: boolean;
  onboarded: boolean;
  moduleFlags: Record<string, boolean>;
  replay?: ReplayConfig | null;
};
