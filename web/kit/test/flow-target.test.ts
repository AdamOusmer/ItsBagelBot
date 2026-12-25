// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { expect, test } from 'bun:test';
import { awaitingSetup, chooseTarget } from '../../dashboard/resources/js/lib/flow/setup';
import { definitionToFlow, flowToDefinition, SETUP_LOGIN, validateDefinition, type Definition, type Flow, type FlowConfig, type Issue } from '../lib/automations';

interface TargetCase {
  name: string;
  config: FlowConfig;
  who: FlowConfig[string];
  want: FlowConfig;
  waiting: boolean;
}

const waitingTarget = { who: 'login', target: SETUP_LOGIN };
const waitingPick = { who: 'user', userId: '1234567', login: SETUP_LOGIN };
const picked = { who: 'user', userId: '1234567', login: 'bagel' };

test.each<TargetCase>([
  { name: 'the viewer finishes the step', config: waitingTarget, who: 'viewer', want: { who: 'viewer' }, waiting: false },
  { name: 'the mentioned viewer finishes the step', config: waitingTarget, who: 'mention', want: { who: 'mention' }, waiting: false },
  { name: 'a set viewer opens the viewer field', config: waitingTarget, who: 'user', want: { who: 'user' }, waiting: false },
  { name: 'a step saved without a mode is finished too', config: { target: SETUP_LOGIN }, who: 'viewer', want: { who: 'viewer' }, waiting: false },
  { name: 'the same mode again keeps the step waiting', config: waitingTarget, who: 'login', want: waitingTarget, waiting: true },
  { name: 'a written target stays as a draft', config: { who: 'login', target: '{touser}' }, who: 'viewer', want: { who: 'viewer', target: '{touser}' }, waiting: false },
  { name: 'a pick still to be made is dropped with its id', config: waitingPick, who: 'viewer', want: { who: 'viewer' }, waiting: false },
  { name: 'a pick still to be made keeps the step waiting', config: waitingPick, who: 'user', want: waitingPick, waiting: true },
  { name: 'a picked viewer stays as a draft', config: picked, who: 'viewer', want: { ...picked, who: 'viewer' }, waiting: false },
  { name: 'another unfinished field keeps the step waiting', config: { ...waitingTarget, reason: SETUP_LOGIN }, who: 'viewer', want: { who: 'viewer', reason: SETUP_LOGIN }, waiting: true }
])('choosing a target: $name', ({ config, who, want, waiting }) => {
  const step = { id: 's', type: 'reply.ban', x: 0, y: 0, config: { ...config } };
  chooseTarget(step, who);
  expect({ config: step.config, waiting: awaitingSetup(step) }).toEqual({ config: want, waiting });
});

const imported: Definition = {
  version: 1,
  trigger: { type: 'command', params: { name: '!unban' } },
  conditions: [{ type: 'perm', params: { level: 'mod' } }],
  actions: [{ type: 'unban', enabled: false, params: { who: 'login', login: SETUP_LOGIN } }]
};

function opened(definition: Definition): Flow {
  const result = definitionToFlow(definition, { id: 'f', name: 'flow', enabled: false });
  if (!result.ok) throw new Error(JSON.stringify(result.issues));
  return result.value;
}

function saveIssues(flow: Flow): Issue[] {
  const result = flowToDefinition(flow);
  return result.ok ? validateDefinition(result.value) : result.issues;
}

test('an imported step set to one viewer saves only once that viewer is picked', () => {
  const flow = opened(imported);
  const step = flow.nodes.find((node) => node.type === 'reply.unban')!;
  chooseTarget(step, 'user');
  const unpicked = saveIssues(flow);
  Object.assign(step.config, { userId: '1234567', login: 'bagel' });
  expect({ unpicked, picked: saveIssues(flow), waiting: awaitingSetup(step) }).toEqual({
    unpicked: [{ path: 'actions[0].params.user_id', code: 'required' }], picked: [], waiting: false
  });
});
