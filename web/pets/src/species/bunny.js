// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { Hopper } from '../body/hopper.js';
import { nibble } from '../body/nibble.js';
import { TAU } from '../math.js';
import { beans, fourFeet, standing } from './parts.js';

const WHITE = '#ffffff';
const FEET = fourFeet([0.15, 0.25], [0.24, -0.16], 0.07);

export class Bunny extends Hopper {
  static bow = { ...Hopper.bow, ahead: 1.03 };
  static shadow = 0.56;
  static bones = [
    ['hips', null, [0, 0.42, -0.2]],
    ['chest', 'hips', [0, 0.48, 0.06]],
    ['head', 'chest', [0, 0.66, 0.16]],
    ...standing(FEET)
  ];
  static face = {
    from: [0, 0.94, 0.2],
    top: 1.7,
    eyes: { yaw: 0.54, pitch: 0.02, size: [0.1, 0.135], iris: '#8a5238' },
    mouth: { pitch: -0.32, width: 0.085, cat: 1, smile: 0.55, deep: 0.07, wrap: 0.26, jaw: 0.24 },
    cheeks: { yaw: 0.84, pitch: -0.2, size: 0.1, blush: 0.5 }
  };

  static body(clay) {
    clay.layer('body', '#f3dcc4');
    clay.ball('hips', [0, 0.42, -0.2], [0.37, 0.38, 0.38]);
    clay.ball('chest', [0, 0.46, 0.08], [0.29, 0.3, 0.27], { melt: 0.26 });
    clay.ball('head', [0, 0.94, 0.2], [0.48, 0.43, 0.43], { taper: -0.1, melt: 0.1 });
    clay.both((s, n) => {
      const ear = [[0.15 * s, 1.28, 0.14], [0.2 * s, 1.55, 0.06], [0.24 * s, 1.88, 0.02]];
      const flat = { along: [0.2 * s, 0, 1], by: 0.55 };
      clay.ball('head', [0.085 * s, 0.82, 0.58], [0.1, 0.08, 0.085], { melt: 0.08 });
      clay.swing(`ear${n}`, ear, [0.1, 0.125, 0.07], { parent: 'head', bones: 2, melt: 0.06, stiff: 2.6, drag: 0.32, flat });
    });
    for (const foot of FEET) this.leg(clay, foot);
    const tail = { parent: 'hips', bones: 1, melt: 0.05, stiff: 4.5, drag: 0.3 };
    clay.swing('tail', [[0, 0.44, -0.5], [0, 0.5, -0.66]], [0.13, 0.15], tail);
    clay.layer('nose', '#f08a8f', { line: 0, shine: true }).ball('head', [0, 0.895, 0.645], [0.044, 0.031, 0.03]);
  }

  static leg(clay, { name, from, front, x, z }) {
    const { back, radii, ahead, paw, melt } = front
      ? { back: 0.06, radii: [0.1, 0.085], ahead: 0.04, paw: [0.095, 0.07, 0.115], melt: 0.06 }
      : { back: 0.06, radii: [0.19, 0.12], ahead: 0.09, paw: [0.11, 0.075, 0.18], melt: 0.1 };
    clay.limb([from, name], [[x * 0.95, 0.3, z - back], [x, 0.1, z]], radii, { melt });
    clay.ball(name, [x, 0.07, z + ahead], paw, { melt: 0.06 });
  }

  static marks(clay) {
    clay.paint(WHITE, [0, 0.42, 0.3], [0.2, 0.27, 0.24], { fur: [15, 0.09] });
    clay.paint(WHITE, [0, 0.5, -0.72], [0.24, 0.24, 0.2]);
    clay.paint(WHITE, [0, 0.8, 0.62], [0.22, 0.13, 0.2]);
    clay.paint('#ffb9b9', [0.21, 1.6, 0.17], [0.065, 0.24, 0.11], { both: true, turn: [0, 0, -0.14] });
    beans(clay, FEET, '#ffa3a8');
  }

  *trick() {
    this.set({ smile: 1, pupil: 1.2, ears: 0.8 });
    for (const spin of [TAU, 0, -TAU]) {
      const kick = spin ? { twist: 0, tilt: 0 } : { twist: 0.5, tilt: 0.3 };
      yield this.hold(0.13, { crouch: 0.6, ears: -0.4 });
      this.set({ ...kick, crouch: 0, ears: 0.8, lid: 1, bend: 1 });
      this.jump(spin ? 0.6 : 0.38, spin);
      yield () => !this.air;
      this.set({ twist: 0, tilt: 0 });
    }
    this.hearts(2);
    yield 0.6;
    this.relax();
    yield 0.2;
  }

  *take(snack) {
    yield* nibble(this, snack, { times: 4, time: 0.05 });
  }
}
