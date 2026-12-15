// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { ChatWidget } from '@bagel/kit/chatbox';
import type { PoweredConfig, SongsConfig } from '@bagel/kit/overlays';

export type OverlayView = {
  config?: PoweredConfig;
  songs?: SongsConfig;
  id: number;
  kind: 'system';
  template: 'powered' | 'songqueue' | 'chatbox';
  widget?: ChatWidget;
  name: string;
  revision: number;
  url?: string;
};

export type SystemSettings = {
  widget?: ChatWidget;
  id: number;
  config: PoweredConfig;
  songs: SongsConfig;
  revision: number;
};

export type OverlaysPageData = {
  readOnly: boolean;
  previewOrigin: string;
  overlays: OverlayView[] | null;
  powered?: SystemSettings | null;
  songs?: SystemSettings | null;
  isPremium?: boolean;
};

export type OverlaysHubPageData = {
  isPremium?: boolean;
  previewOrigin: string;
  readOnly: boolean;
  overlays: OverlayView[] | null;
};

export type OverlaysPoweredPageData = {
  previewOrigin: string;
  powered: SystemSettings | null;
  isPremium?: boolean;
};

export type OverlaysSongqueuePageData = {
  previewOrigin: string;
  songs: SystemSettings | null;
};
