// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export interface TrialChannel {
  broadcaster_id: string;
  generation?: string;
  display_name?: string;
  enabled: boolean;
  state: 'pending' | 'receiving' | 'disabled' | 'stopping' | 'promoted' | 'removed' | 'failed';
  slot?: number;
  error?: string;
  received?: number;
  decoded?: number;
  processed?: number;
  failed?: number;
  retried?: number;
  blocked_actions?: number;
  average_processing_latency_ns?: number;
}

export interface TrialSnapshot {
  version: number;
  active_count?: number;
  max_channels?: number;
  socket_target?: number;
  trials: TrialChannel[];
}
