// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { CLOUD_VOICES, MONTHLY_VOICE_MINUTES } from '@bagel/kit/voice-plan';

export type VoiceSettings = {
  enabled: boolean;
  voice: (typeof CLOUD_VOICES)[number] | '';
  max_seconds: number;
};

export type VoiceAllowance = {
  plan: keyof typeof MONTHLY_VOICE_MINUTES;
  period: string;
  limit_tokens: number;
  used_tokens: number;
  remaining_tokens: number;
  resets_at: string;
  reason: 'ok' | 'no_plan' | 'inactive' | 'banned';
};

export type TtsOverlayView = {
  settings: VoiceSettings;
  configured: boolean;
  revision: number;
};

export type BlockedViewer = {
  viewer_id: string;
  viewer_login: string;
  created_at: number;
};

export type VoicePageData = {
  readOnly: boolean;
  locked: boolean;
  allowance: VoiceAllowance | null;
  overlay: TtsOverlayView | null;
  alerts: { config: Record<string, string>; revision: number } | null;
  command: { config: Record<string, string>; enabled: boolean; revision: number } | null;
  safety: { manual: BlockedViewer[]; pausedUntil: number } | null;
};

export type VoiceActionData = {
  ok?: boolean;
  rev?: number;
  conflict?: boolean;
  error?: string;
  revision?: number;
  overlayUrl?: string;
  overlayError?: string;
  testAlertSent?: boolean;
  testAlertError?: string;
  blockError?: string;
  blocksChanged?: boolean;
} | null;
