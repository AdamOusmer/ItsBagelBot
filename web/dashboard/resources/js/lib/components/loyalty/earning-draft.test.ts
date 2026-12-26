// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import assert from 'node:assert/strict';
import { test } from 'node:test';
import { blankLoyaltyConfig, type LoyaltyConfig } from '@bagel/kit/loyalty';
import { changedElsewhere, earningBefore, earningDraftFor, earningEdits, rebaseEarning, type EarningDraft } from './earning-draft.ts';

const stored: LoyaltyConfig = { ...blankLoyaltyConfig(), pointsName: 'bagels', subPoints: 10, watchTier1Percent: 120 };

function typing(edit: (draft: EarningDraft) => void): EarningDraft {
  const draft = earningDraftFor(stored);
  edit(draft);
  return draft;
}

const reloads: { name: string; edit: (draft: EarningDraft) => void; saved: Partial<LoyaltyConfig>; unsaved: Partial<LoyaltyConfig> }[] = [
  {
    name: 'typed numbers stay when the points name is saved elsewhere',
    edit: ({ rates, tiers }) => {
      rates.subPoints.amount = 70;
      tiers.watchTier1Percent.multiplier = 1.4;
    },
    saved: { pointsName: 'crumbs' },
    unsaved: { subPoints: 70, watchTier1Percent: 140 }
  },
  {
    name: 'a rate typed while another one is saved stays unsaved',
    edit: ({ rates }) => {
      rates.subPoints.amount = 70;
      rates.resubPoints.amount = 30;
    },
    saved: { subPoints: 70 },
    unsaved: { resubPoints: 30 }
  },
  {
    name: 'a points name and a switched off rate stay when a rate is saved elsewhere',
    edit: ({ config, rates }) => {
      config.pointsName = 'crumbs';
      rates.giftSubPoints.on = false;
    },
    saved: { subPoints: 20 },
    unsaved: { pointsName: 'crumbs', giftSubPoints: -1 }
  },
  {
    name: 'an untouched form follows what is stored',
    edit: () => {},
    saved: { pointsName: 'crumbs', subPoints: -1, watchTier1Percent: 0 },
    unsaved: {}
  }
];

for (const { name, edit, saved, unsaved } of reloads) {
  test(name, () => {
    const latest = { ...stored, ...saved };
    assert.deepEqual(earningEdits(latest, rebaseEarning(stored, typing(edit), latest)), unsaved);
  });
}

test('a number outside the limits stays as typed so it can be corrected', () => {
  const draft = typing(({ rates }) => { rates.subPoints = { on: true, amount: -5, touched: true }; });
  const shown = rebaseEarning(stored, draft, { ...stored, pointsName: 'crumbs' });
  assert.deepEqual(shown.rates.subPoints, { on: true, amount: -5, touched: true });
});

test('a rate typed over a newer save is reported, other saves are not', () => {
  const edits = { subPoints: 70 };
  const saved = (latest: Partial<LoyaltyConfig>) => changedElsewhere(stored, edits, { ...stored, ...latest });

  assert.deepEqual(earningBefore(stored, edits), { subPoints: 10 });
  assert.deepEqual(
    [saved({ subPoints: 20 }), saved({ subPoints: 70 }), saved({ resubPoints: 30 }), saved({})],
    [true, false, false, false]
  );
});
