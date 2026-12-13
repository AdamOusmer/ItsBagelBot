// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { ServedDocument } from '@bagel/kit/overlay-editor';
import type { PoweredConfig, SongsConfig } from '@bagel/kit/overlays';

export type OverlayView = {
  songs?: SongsConfig;
  id: number;
  kind: 'system' | 'custom';
  template?: string;
  name: string;
  revision: number;
  url?: string;
};

export type SystemSettings = {
  id: number;
  config: PoweredConfig;
  songs: SongsConfig;
  revision: number;
};

export type CustomOverlay = {
  id: number;
  name: string;
  revision: number;
  document: ServedDocument | null;
  url?: string;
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

export type OverlaysCustomPageData = {
  readOnly: boolean;
  overlay: CustomOverlay | null;
  missing: boolean;
};
