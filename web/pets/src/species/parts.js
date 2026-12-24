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

export function claws(clay, feet, { wide, ahead, r }) {
  clay.layer('claw', '#fff1d6', { line: 0.6, keep: true });
  for (const { name, x, z } of feet) {
    for (const by of [-wide, 0, wide]) {
      clay.ball(name, [x + by, 0.055, z + ahead - abs(by) * 0.35], r, { melt: 0.005 });
    }
  }
}
