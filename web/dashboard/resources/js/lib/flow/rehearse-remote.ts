// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.
import type { RehearsalResult } from '@bagel/kit/automations';
import { postAction } from '#lib/client-actions.svelte';
import type { RehearsalRun, RehearsalRunner } from './rehearse';

type Reply = { ok: true; result: RehearsalResult };

export function remoteRehearsal(locale: string): RehearsalRunner {
  return async (run: RehearsalRun) => {
    const body = new FormData();
    body.set('payload', JSON.stringify({ definition: run.definition, scenario: run.scenario, overrides: run.overrides, locale }));
    const reply = await postAction<Reply>('rehearse', body);
    return reply?.result ?? null;
  };
}

const sortedKeys = (_key: string, value: unknown) =>
  value && typeof value === 'object' && !Array.isArray(value)
    ? Object.fromEntries(Object.entries(value).sort(([a], [b]) => a.localeCompare(b)))
    : value;

export const sameScenario = (a: unknown, b: unknown): boolean => JSON.stringify(a, sortedKeys) === JSON.stringify(b, sortedKeys);
