// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { ServedDocument } from '@bagel/kit/overlay-editor';
import type { PoweredConfig } from '@bagel/kit/overlays';

export type OverlayView = {
  id: number;
  kind: 'system' | 'custom';
  template?: string;
  name: string;
  revision: number;
  url?: string;
};

export type PoweredSettings = {
  id: number;
  config: PoweredConfig;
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
  previewOrigin?: string;
  overlays: OverlayView[] | null;
  powered?: PoweredSettings | null;
  isPremium?: boolean;
};

export type OverlaysHubPageData = {
  readOnly: boolean;
  overlays: OverlayView[] | null;
};

export type OverlaysPoweredPageData = {
  previewOrigin: string;
  powered: PoweredSettings | null;
  isPremium?: boolean;
};

export type OverlaysCustomPageData = {
  readOnly: boolean;
  overlay: CustomOverlay | null;
  missing: boolean;
};
