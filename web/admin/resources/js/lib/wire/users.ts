// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { UserStats } from '@bagel/kit';
import type { SubState } from '@bagel/kit/connection-state';
import type { MONTHLY_VOICE_MINUTES } from '@bagel/kit/voice-plan';
import type { UserState } from '#lib/components/users/user-state';

export interface AdminVoiceAllowance {
  plan: keyof typeof MONTHLY_VOICE_MINUTES;
  period: string;
  limit_tokens: number;
  used_tokens: number;
  resets_at: string;
}

export interface AdminUserWire {
  id: number;
  username: string;
  is_active: boolean;
  status: string;
  banned: boolean;
  creator_code?: string | null;
  subscription_expires_at?: string;
  subscription_source?: string;
  subscription_ref?: string;
  subscription_cancel_pending?: boolean;
  created_at?: string;
  updated_at?: string;
  test_account?: boolean;
  alpha?: boolean;
  onboarded?: boolean;
  voice_allowance?: AdminVoiceAllowance;
}

export interface DirectoryStats extends UserStats {
  directory_counts?: Record<UserState, number>;
}

export type UserDirectory = {
  recent: AdminUserWire[];
  stats: DirectoryStats;
  page: number;
  pageSize: number;
  maxPages: number;
  hasMore: boolean;
  total: number | null;
  degraded: boolean;
};

export type SubVerification = {
  expected: number;
  present: number;
  missing?: string[];
  repairing: boolean;
  throttled?: boolean;
  error?: string;
};

export type ChannelSubState = {
  state: Exclude<SubState, 'unenrolled'>;
  error: string;
  checkedAt: string | null;
  verification?: SubVerification;
};
