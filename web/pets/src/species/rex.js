// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { Walker } from '../body/walker.js';
import { abs, hypot, sign } from '../math.js';
import { twoFeet } from './parts.js';

const CREAM = '#fff0c4';
const SPIKES = [
  [1.86, 0.22, 1, 0.1, 0.12, 0.17],
  [1.8, -0.1, 0.9, -0.45, 0.13, 0.19],
  [1.54, -0.32, 0.45, -0.9, 0.13, 0.19],
  [1.16, -0.3, 0.3, -1, 0.12, 0.17],
  [0.86, -0.52, 0.7, -0.8, 0.11, 0.16],
  [0.63, -0.76, 0.95, -0.35, 0.09, 0.13],
  [0.56, -1, 1, -0.1, 0.07, 0.1]
];
const SPOTS = [
  [0.36, 0.93, -0.3, 0.085],
  [0.47, 0.7, -0.22, 0.065],
  [0.3, 0.6, -0.5, 0.075],
  [0.42, 1.62, -0.12, 0.08],
  [0.47, 1.44, -0.16, 0.055]
];

export class Rex extends Walker {
  static gait = { ...Walker.gait, walk: { ...Walker.gait.walk, roll: 0.11, stride: 0.66 } };
  static shadow = 0.66;
  static bones = [
    ['hips', null, [0, 0.62, -0.05]],
    ['chest', 'hips', [0, 0.9, 0.02]],
    ['head', 'chest', [0, 1.1, 0.1]],
    ...twoFeet([0.27, 0.08, 0.04], [0.3, 1, 0.24])
  ];
  static face = {
    from: [0, 1.42, 0.12],
    top: 1.95,
    eyes: { yaw: 0.56, pitch: 0.16, size: [0.125, 0.165], iris: '#a3622c' },
    mouth: {
      from: [0, 1.22, 0.4],
      pitch: -0.2,
      width: 0.33,
      wrap: 0.42,
      deep: 0.15,
      smile: 0.42,
      teeth: 0.045,
      toothed: 4,
      jaw: 0.32
    },
    cheeks: { yaw: 0.86, pitch: -0.12, size: 0.12, blush: 0.5 }
  };

  static body(clay) {
    clay.layer('body', '#8fd16a');
    clay.ball('hips', [0, 0.64, -0.06], [0.47, 0.5, 0.47], { taper: -0.1 });
    clay.ball('chest', [0, 0.95, 0.08], [0.36, 0.36, 0.34], { melt: 0.24 });
    clay.ball('head', [0, 1.42, 0.12], [0.55, 0.46, 0.49], { melt: 0.16 });
    clay.ball('head', [0, 1.22, 0.5], [0.42, 0.25, 0.36], { melt: 0.2 });
    clay.both((s, n) => {
      const foot = `foot${n}`;
      clay.limb(['hips', foot], [[0.24 * s, 0.42, -0.04], [0.28 * s, 0.12, 0.04]], [0.21, 0.15], { melt: 0.14 });
      clay.ball(foot, [0.29 * s, 0.09, 0.12], [0.17, 0.1, 0.23], { melt: 0.08 });
      clay.limb(['chest', `arm${n}`], [[0.3 * s, 1, 0.24], [0.38 * s, 0.86, 0.46]], [0.09, 0.07], { melt: 0.06 });
    });
    const tail = [[0, 0.52, -0.34], [0, 0.4, -0.72], [0, 0.4, -1.04], [0, 0.54, -1.32]];
    const swing = { parent: 'hips', bones: 4, melt: 0.2, stiff: 1.5, drag: 0.45 };
    clay.swing('tail', tail, [0.36, 0.24, 0.14, 0.05], swing);
    this.spikes(clay);
    this.claws(clay);
  }

  static spikes(clay) {
    clay.layer('spike', '#ff9d5c');
    for (const [y, z, dy, dz, r, high] of SPIKES) {
      const l = hypot(dy, dz);
      const at = (far) => [0, y + (dy / l) * far, z + (dz / l) * far];
      clay.limb(null, [at(-0.06), at(high)], [r, 0.035], { melt: 0.02, flat: { along: [1, 0, 0], by: 0.62 } });
    }
  }

  static claws(clay) {
    clay.layer('claw', '#fff3dc', { line: 0.6, keep: true });
    clay.both((s, n) => {
      for (const x of [-0.09, 0, 0.09]) {
        clay.ball(`foot${n}`, [0.29 * s + x, 0.07, 0.33 - abs(x) * 0.3], [0.036, 0.036, 0.055], { melt: 0.01 });
      }
      for (const x of [-0.035, 0.035]) {
        clay.ball(`arm${n}`, [0.39 * s + x, 0.835, 0.525], [0.024, 0.024, 0.04], { melt: 0.01 });
      }
    });
  }

  static marks(clay) {
    clay.paint(CREAM, [0, 0.52, 0.5], [0.33, 0.52, 0.42]);
    clay.paint(CREAM, [0, 1.02, 0.62], [0.3, 0.12, 0.4]);
    clay.paint('#4f9a4c', [0.1, 1.39, 0.76], [0.028, 0.022, 0.08], { both: true });
    for (const [x, y, z, r] of SPOTS) clay.paint('#73ba54', [x, y, z], [r, r * 0.85, 0.12], { both: true });
  }

  *trick() {
    this.stand = 0.25;
    this.set({ lean: -0.2, headPitch: -0.2, stretch: 0.1, puff: 0.8 });
    yield this.hold(0.55, { lid: 0.7, bend: -0.2, armL: 0.7, armR: 0.7, heed: 0 });
    this.set({ lean: 0.24, headPitch: -0.3, stretch: -0.04, puff: 0, lid: 0, bend: 0, angry: 0.5 });
    this.set({ open: 1.25, smile: 0.4, headOut: 0.07, armL: 1.1, armR: 1.1, tail: 1 });
    this.kick('stretch', 1.4);
    this.say('RAWR');
    for (let i = 0; i < 9; i++) {
      const side = i % 2 ? 1 : -1;
      yield this.hold(0.075, { headRoll: 0.06 * side, headYaw: -0.05 * side });
    }
    this.set({ ...this.calm, open: 0, pupil: 1.2, blush: 1 });
    yield this.hold(0.9, { headPitch: 0.1, headRoll: 0.2, crouch: 0.12, smile: 0.3 });
    yield this.hold(0.6, { lid: 1, bend: 1, smile: 0.9 });
    this.relax();
    yield 0.2;
  }

  *take(snack) {
    const way = sign(this.stand) || 1;
    yield this.hold(0.3, { lean: 0.36, crouch: 0.3, headPitch: 0.16, heed: 0.3, smile: 0.4, open: 0 });
    for (let i = 0; i < 6; i++) {
      const arms = i % 2 ? { armFront: 1, armL: 0.05, armR: 0.25 } : { armFront: 0.4, armL: 0.25, armR: 0.05 };
      yield this.hold(0.085, { ...arms, lean: 0.36 + 0.02 * i, squint: 0.4 });
    }
    this.set({ lean: -0.04, crouch: 0, armFront: 0, armL: 0, armR: 0, headPitch: -0.04, headYaw: -0.55 * way });
    yield this.hold(0.55, { squint: 0, lid: 0.35, bend: -0.2, smile: -0.05, blush: 1, heed: 0 });
    this.set({ lid: 0, bend: 0, headYaw: 0, blush: 0.4 });
    yield* super.take(snack);
  }
}
