// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { PoweredConfig, SongsConfig, SongBackground as OverlayBackground } from '@bagel/kit/overlays';

export type Bastion = 'bridge' | 'treasure' | 'housing' | 'stables';

export type McsrSettings = {
  layout: 'detailed' | 'compact' | 'minimal' | 'bastion';
  bastions?: Bastion[];
  font: 'minecraft' | 'modern';
  background?: OverlayBackground;
  tint: boolean;
};

export type SavedMcsrSettings = Omit<Partial<McsrSettings>, 'layout'> & { layout?: McsrSettings['layout'] | Bastion };
type McsrWidget = { kind: 'mcsr'; settings: SavedMcsrSettings };

export type OverlayView = {
  widget?: McsrWidget;
  config?: PoweredConfig;
  songs?: SongsConfig;
  id: number;
  kind: 'system';
  template: 'powered' | 'songqueue' | 'mcsr';
  name: string;
  revision: number;
  url?: string;
};

export type SystemSettings = {
  widget?: McsrWidget;
  id: number;
  config: PoweredConfig;
  songs: SongsConfig;
  revision: number;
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
