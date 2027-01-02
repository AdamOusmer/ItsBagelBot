// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { AlertKey, Issue, RehearsalResult, RehearsalScenario } from '@bagel/kit/automations';
import type { FlowCard } from '#lib/flow/cards';
import type { Flow } from '#lib/flow/model';
import type { FlowRef } from '#lib/flow/ref';

export type CommandUpgradeReport = {
  from: 'command';
  uses: number;
  usesTokenInReply: boolean;
  streamOnlineOnly: boolean;
  allowedUserId: string;
  bumpCounter: string;
};

export type AlertUpgradeReport = {
  from: 'alert';
  alert: AlertKey;
  repeatGuardWindowHours: number;
  resubsNoLongerCovered: boolean;
};

export type UpgradeReport = CommandUpgradeReport | AlertUpgradeReport;

export type FlowWarning =
  | 'shadowed_by_command'
  | 'command_delete_failed'
  | 'automation_delete_failed'
  | 'alert_off_failed'
  | 'alerts_module_turned_on'
  | 'reward_shared'
  | 'reward_hide_failed';

type NavLabels = Record<string, string>;

export type FlowsPageData = { locked: boolean; introSeen: boolean; flows: FlowCard[]; navLabels: NavLabels };

export type FlowEditorPageData = {
  routeId: string;
  ref: FlowRef | null;
  revision: string | null;
  name: string;
  flow: Flow | null;
  issues?: Issue[];
  rehearsal: { scenario: RehearsalScenario; result: RehearsalResult } | null;
  navLabels: NavLabels;
};
