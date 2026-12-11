// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.
import assert from 'node:assert/strict';
import { describe, test } from 'node:test';
import type { StatusTone } from '@bagel/kit/status-tone';
import type { LaneView } from '#lib/wire/lanes';
import { currentAlias, groupLanes, laneTone, renameLane } from './lane-view.ts';

const lane = (stream: string, consumer: string, changes: Partial<LaneView> = {}): LaneView => ({
  stream, consumer, display: consumer, subject: 'events.>', category: 'projection',
  ephemeral: false, orphan: false, pending: 0, inFlight: '0 / 2000', rate: '0 msg/s',
  redelivered: 0, ...changes
});

describe('lane presentation', () => {
  test('groups streams and prioritizes unbound consumers, backlog, then redeliveries', () => {
    const source = [
      lane('quiet', 'consumer10'), lane('busy', 'healthy'),
      lane('quiet', 'consumer2'), lane('busy', 'backlog', { pending: 20 }),
      lane('attention', 'orphan', { orphan: true }),
      lane('busy', 'redelivery', { redelivered: 3 }),
      lane('busy', 'traffic', { ratePerSecond: 12 })
    ];
    const groups = groupLanes(source);
    assert.deepEqual(
      groups.map(({ stream, lanes, pending }) => [stream, lanes.map((row) => row.consumer), pending]),
      [
        ['attention', ['orphan'], 0],
        ['busy', ['backlog', 'redelivery', 'traffic', 'healthy'], 20],
        ['quiet', ['consumer2', 'consumer10'], 0]
      ]
    );
    assert.equal(source[0].consumer, 'consumer10');
    assert.deepEqual(groupLanes([]), []);
  });

  const tones: [Partial<LaneView>, StatusTone][] = [
    [{ connection: 'unknown' }, 'neutral'],
    [{ pending: 5 }, 'warning'],
    [{ orphan: true }, 'danger'],
    [{}, 'success'],
    [{ ephemeral: true }, 'warning'],
    [{ redelivered: 1 }, 'warning'],
    [{ pending: 1, connection: 'unknown' }, 'warning'],
    [{ orphan: true, ephemeral: true }, 'danger']
  ];
  for (const [changes, tone] of tones) {
    test(`gives lane attention precedence for ${JSON.stringify(changes)}`, () => {
      assert.equal(laneTone(lane('stream', 'consumer', changes)), tone);
    });
  }

  const aliases = [
    ['', 'Group'],
    ['  operator alias  ', 'operator alias']
  ];
  for (const [input, display] of aliases) {
    test(`preserves the synthesized display when editing an alias (${JSON.stringify(input)})`, () => {
      const original = lane('stream', 'consumer', { display: 'Group', alias: '', defaultDisplay: 'Group' });
      assert.equal(currentAlias(original), '');
      assert.partialDeepStrictEqual(renameLane(original, input), { alias: input.trim(), display });
    });
  }
});
