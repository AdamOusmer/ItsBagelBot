// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { abs } from '../math.js';

const mirrored = ([x, y, z]) => [-x, y, z];

export const twoFeet = (foot, arm) => [
  ['footL', null, foot],
  ['armL', 'chest', arm],
  ['footR', null, mirrored(foot)],
  ['armR', 'chest', mirrored(arm)]
];

export function fourFeet([frontX, frontZ], [backX, backZ], high = 0.08) {
  const front = { front: true, from: 'chest', z: frontZ };
  const back = { front: false, from: 'hips', z: backZ };
  return [
    { ...front, name: 'footFL', side: 1, x: frontX },
    { ...front, name: 'footFR', side: -1, x: -frontX },
    { ...back, name: 'footBL', side: 1, x: backX },
    { ...back, name: 'footBR', side: -1, x: -backX }
  ].map((foot) => ({ ...foot, at: [foot.x, high, foot.z] }));
}

export const standing = (feet) => feet.map(({ name, at }) => [name, null, at]);

const TOES = [[-0.062, 0.1], [0, 0.125], [0.062, 0.1]];

export function beans(clay, [{ x, z }], color, on) {
  const look = { both: true, on };
  clay.paint(color, [x, -0.005, z + 0.025], [0.052, 0.035, 0.04], look);
  for (const [by, ahead] of TOES) clay.paint(color, [x + by, 0, z + ahead], [0.023, 0.04, 0.027], look);
}

export function claws(clay, feet, { wide, ahead, r }) {
  clay.layer('claw', '#fff1d6', { line: 0.6, keep: true });
  for (const { name, x, z } of feet) {
    for (const by of [-wide, 0, wide]) {
      clay.ball(name, [x + by, 0.055, z + ahead - abs(by) * 0.35], r, { melt: 0.005 });
    }
  }
}
