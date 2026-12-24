// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { Clay } from '../clay/clay.js';
import { BITTEN, SNACKS, sculptSnack } from './snacks.js';

const FLAT = { along: [0, 0, 1], by: 0.6 };
const PUFFS = [
  [0, 0, 0.3],
  [-0.3, -0.08, 0.2],
  [0.31, -0.07, 0.22],
  [0.08, 0.17, 0.23]
];

function ball() {
  const clay = new Clay();
  clay.layer('body', '#ff7f6e', { shine: true }).ball(null, [0, 0, 0], 0.27);
  clay.paint('#fff4e2', [0, 0, 0], [0.4, 0.06, 0.4]);
  clay.paint('#ffd05c', [0, 0.27, 0], 0.1);
  clay.paint('#ffd05c', [0, -0.27, 0], 0.1);
  return clay;
}

function heart() {
  const clay = new Clay();
  return clay.both((side) => {
    clay.limb(null, [[0, -0.4, 0], [0.24 * side, 0.17, 0]], [0.07, 0.29], { melt: 0.03, flat: FLAT });
  });
}

function puff() {
  const clay = new Clay();
  for (const [x, y, r] of PUFFS) clay.ball(null, [x, y, 0], [r, r, r * 0.7], { melt: 0.05 });
  return clay;
}

const snacks = Object.keys(SNACKS).flatMap((kind) =>
  BITTEN.map((bitten) => [`${kind}${bitten}`, { cell: 0.022, sculpt: () => sculptSnack(kind, bitten) }])
);

export const PROPS = {
  ball: { cell: 0.04, sculpt: ball },
  heart: { cell: 0.06, sculpt: heart },
  puff: { cell: 0.06, sculpt: puff },
  ...Object.fromEntries(snacks)
};
