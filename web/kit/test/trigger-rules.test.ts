// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { expect, test } from 'bun:test';
import { createDiscardGuard } from '@bagel/ui/svelte/discard-guard';
import {
  parseRules,
  serializeRules,
  TriggerRules,
  type Rule,
  type RuleHost
} from '../../dashboard/resources/js/lib/components/modules/trigger-rules.svelte';

type Answer = [phrase: string, response: string];

const list = (...answers: Answer[]): Rule[] =>
  answers.map(([phrase, response]) => ({ phrase, response, match: 'word', enabled: true }));

const hi: Answer = ['hi', 'hello there'];
const lurk: Answer = ['lurk', 'enjoy the lurk'];
const raid: Answer = ['raid', 'welcome raiders'];

function triggersPage(...answers: Answer[]) {
  let stored = list(...answers);
  let elsewhere: Rule[] | null = null;
  const discard = createDiscardGuard(() => rules.dirty());
  const host: RuleHost = {
    expanded: null,
    editMessage: '',
    busy: false,
    locked: false,
    text: {
      newRule: () => '',
      match: () => '',
      event: () => '',
      saveFailed: () => '',
      couldNotToggle: () => '',
      saved: () => ''
    },
    guard: discard.guard,
    cancelGuard: discard.cancel,
    closeInspector: () => host.doClose(),
    doClose: () => {
      host.expanded = null;
      rules.index = null;
    },
    setSaving: () => {},
    ackSaved: () => {},
    flagError: () => {},
    persist: async (serialized) => {
      if (!elsewhere) {
        stored = parseRules(serialized);
        return 'saved';
      }
      stored = elsewhere;
      elsewhere = null;
      rules.reset(serializeRules(stored));
      return 'conflict';
    }
  };
  const rules = new TriggerRules(serializeRules(stored), host);
  return {
    discard,
    host,
    rules,
    stored: () => stored,
    changeElsewhere: (...next: Answer[]) => {
      elsewhere = list(...next);
    }
  };
}

test.each<{ name: string; before: Answer[]; open: number; after: Answer[]; want: Answer[] }>([
  {
    name: 'moves up with its trigger',
    before: [hi, lurk, raid], open: 1, after: [lurk, raid],
    want: [['lurk', 'typed'], raid]
  },
  {
    name: 'still saves when its trigger becomes the only one',
    before: [hi, lurk], open: 1, after: [lurk],
    want: [['lurk', 'typed']]
  },
  {
    name: 'follows a trigger whose answer changed',
    before: [hi, lurk], open: 1, after: [['lurk', 'see you soon']],
    want: [['lurk', 'typed']]
  },
  {
    name: 'adds its trigger back when it was removed',
    before: [hi, lurk, raid], open: 1, after: [hi, raid],
    want: [hi, raid, ['lurk', 'typed']]
  },
  {
    name: 'tells two triggers with the same phrase apart',
    before: [hi, lurk, ['lurk', 'see you soon']], open: 2, after: [lurk, ['lurk', 'see you soon']],
    want: [lurk, ['lurk', 'typed']]
  },
  {
    name: 'leaves the other trigger with the same phrase alone',
    before: [lurk, ['lurk', 'see you soon']], open: 1, after: [lurk],
    want: [lurk, ['lurk', 'typed']]
  }
])('an open trigger $name after the list changed elsewhere', async ({ before, open, after, want }) => {
  const page = triggersPage(...before);
  page.rules.open(open);
  page.host.editMessage = 'typed';
  page.changeElsewhere(...after);
  await page.rules.save();
  await page.rules.save();
  expect(page.stored()).toEqual(list(...want));
});

test('deleting an open trigger is confirmed again once the list changed elsewhere', async () => {
  const page = triggersPage(hi, lurk, raid);
  page.rules.open(1);
  page.rules.askDelete();
  page.rules.reset(serializeRules(list(lurk, raid)));
  expect(page.rules.deleteIndex).toBeNull();
  page.rules.askDelete();
  page.rules.confirmDelete();
  await Bun.sleep(0);
  expect(page.stored()).toEqual(list(raid));
});

test('leaving an edited trigger is confirmed again once the list changed elsewhere', () => {
  const page = triggersPage(hi, lurk, raid);
  page.rules.open(1);
  page.host.editMessage = 'typed';
  page.rules.open(2);
  page.rules.reset(serializeRules(list(lurk, raid)));
  expect(page.discard.open).toBe(false);
  page.discard.confirm();
  expect([page.rules.phrase, page.host.editMessage]).toEqual(['lurk', 'typed']);
  page.rules.open(1);
  page.discard.confirm();
  expect(page.rules.phrase).toBe('raid');
});

test('another trigger opens once the delete is saved', async () => {
  const page = triggersPage(hi, lurk, raid);
  page.rules.open(0);
  page.rules.askDelete();
  page.rules.confirmDelete();
  page.rules.open(1);
  await Bun.sleep(0);
  expect(page.host.expanded).toBeNull();
  page.rules.open(1);
  expect(page.rules.phrase).toBe('raid');
});

test('a new trigger stays open until it is saved', async () => {
  const page = triggersPage(hi);
  page.rules.add();
  page.rules.phrase = 'lurk';
  page.host.editMessage = 'enjoy the lurk';
  const saving = page.rules.save();
  page.rules.add();
  await saving;
  expect([page.rules.index, page.rules.phrase]).toEqual([1, 'lurk']);
  expect(page.stored()).toEqual(list(hi, lurk));
});
