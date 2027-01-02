// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { fontStyle, field, num, choice, seconds, type SettingField } from './widget-settings';
import type { FontStyle } from './widget-settings';
import { chatBackground } from './overlay-background';

export const chatPreviewSize = { width: 600, height: 480 } as const;

export type Settings = Record<string, unknown>;
export type ChatSettings = {
  background?: import('./overlay-background').OverlayBackground;
  align: 'left' | 'right';
  spacing: number;
  moderationDelay: number;
  count: number;
  fade: number;
  direction: (typeof directions)[number];
  hideCommands: boolean;
  hideUsers: string[];
  badges: boolean;
  nameColor: string;
  nativeColors: boolean;
  emotes: boolean;
  theme: 'clean' | 'bubbles' | 'boxed' | 'studio';
  style: FontStyle;
};

export type ChatWidget = { kind: 'chatbox'; settings: Settings };
const directions = ['newest_first', 'newest_last'] as const;

export const chatAppearance = [
  choice('theme', ['clean', 'bubbles', 'boxed', 'studio']),
  choice('align', ['left', 'right']),
  num('spacing', [0, 60]),
  field('nativeColors', 'boolean'),
  field('nameColor', 'color'),
  field('badges', 'boolean'),
  field('emotes', 'boolean')
];

export const chatFields: SettingField[] = [
  seconds('moderationDelay', 0, 30),
  num('count', [1, 100], 1, 'lines'),
  seconds('fade'),
  choice('direction', directions),
  field('hideCommands', 'boolean'),
  field('hideUsers', 'list')
];

const defaults: ChatSettings = {
  align: 'left',
  spacing: 6,
  moderationDelay: 0,
  count: 8,
  fade: 30,
  direction: 'newest_last',
  hideCommands: true,
  hideUsers: [],
  badges: true,
  nameColor: '#a5df9a',
  nativeColors: true,
  emotes: true,
  theme: 'clean',
  style: { ...fontStyle, size: 30, weight: 500 }
};

export const typography = [
  choice('family', ['System sans', 'System serif', 'System mono', 'DM Sans', 'DM Mono', 'Anna Luz Cut'], true),
  num('size', [6, 512]),
  num('weight', [100, 900], 100),
  field('color', 'color'),
  num('stroke', [0, 40]),
  field('strokeColor', 'color'),
  num('shadow', [0, 60]),
  field('shadowColor', 'color')
];

export function completeSettings(settings: Settings): ChatSettings {
  return {
    ...defaults,
    ...settings,
    style: { ...defaults.style, ...(settings.style as Partial<FontStyle>) },
    background: chatBackground(settings.background)
  };
}

export function resetChatAppearance(settings: Settings): Settings {
  const next = { ...settings };
  delete next.background;
  for (const { key } of chatAppearance) next[key] = defaults[key as keyof ChatSettings];
  return next;
}
