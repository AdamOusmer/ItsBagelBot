// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { nibble } from '../body/nibble.js';
import { Walker } from '../body/walker.js';
import { sign } from '../math.js';
import { beans, fourFeet, standing } from './parts.js';

const DARK = '#4b2925';
const CREAM = '#fff0d8';
const RUST = '#8f3d2a';
const FEET = fourFeet([0.21, 0.18], [0.22, -0.36]);
const RINGS = [
  [0.63, -0.86, 0],
  [0.76, -1.19, 0.5],
  [0.94, -1.38, 1]
];

export class RedPanda extends Walker {
  static gait = { ...Walker.gait, walk: { ...Walker.gait.walk, speed: 0.95, stride: 0.6, lift: 0.13, roll: 0.085 } };
  static sit = { lean: -0.7, crouch: 0.45, headPitch: 0.42, tail: 0.6 };
  static bow = { ...Walker.bow, ahead: 1.07 };
  static shadow = 0.64;
  static bones = [
    ['hips', null, [0, 0.56, -0.3]],
    ['chest', 'hips', [0, 0.6, 0.04]],
    ['head', 'chest', [0, 0.84, 0.18]],
    ...standing(FEET)
  ];
  static face = {
    from: [0, 1.08, 0.26],
    top: 1.7,
    eyes: { yaw: 0.45, pitch: 0.02, size: [0.102, 0.135], iris: '#6a3826' },
    mouth: { from: [0, 0.96, 0.56], pitch: -0.34, width: 0.095, cat: 1, smile: 0.6, wrap: 0.2, deep: 0.075, jaw: 0.1 },
    cheeks: { yaw: 0.85, pitch: -0.2, size: 0.11, blush: 0.45, color: '#ff6f7a' }
  };

  static body(clay) {
    clay.layer('body', '#dd7040');
    clay.ball('hips', [0, 0.57, -0.31], [0.35, 0.35, 0.36]);
    clay.ball('chest', [0, 0.56, 0.04], [0.33, 0.33, 0.31], { melt: 0.24 });
    clay.ball('head', [0, 1.08, 0.26], [0.47, 0.39, 0.38], { melt: 0.1 });
    clay.ball('head', [0, 0.96, 0.6], [0.18, 0.13, 0.15], { melt: 0.09 });
    clay.both((s, n) => {
      const ear = [[0.31 * s, 1.34, 0.22], [0.43 * s, 1.52, 0.21], [0.52 * s, 1.66, 0.2]];
      const flat = { along: [0.2 * s, 0, 1], by: 0.56 };
      clay.ball('head', [0.28 * s, 0.96, 0.33], [0.26, 0.19, 0.25], { melt: 0.12 });
      clay.limb(['head'], [[0.4 * s, 0.95, 0.33], [0.63 * s, 0.87, 0.28]], [0.15, 0.045], { melt: 0.08 });
      clay.swing(`ear${n}`, ear, [0.18, 0.14, 0.07], { parent: 'head', bones: 1, melt: 0.05, stiff: 4, drag: 0.34, flat });
    });
    const tail = [[0, 0.64, -0.55], [0, 0.63, -0.84], [0, 0.7, -1.12], [0, 0.85, -1.34], [0, 1.08, -1.44]];
    const swing = { parent: 'hips', bones: 5, melt: 0.1, stiff: 2.4, drag: 0.55 };
    clay.swing('tail', tail, [0.15, 0.215, 0.235, 0.2, 0.11], swing);
    clay.layer('leg', DARK);
    for (const { name, from, x, z } of FEET) {
      clay.limb([from, name], [[x * 0.94, 0.42, z], [x, 0.12, z + 0.01]], [0.145, 0.115], { melt: 0.06 });
      clay.ball(name, [x, 0.075, z + 0.06], [0.125, 0.08, 0.155], { melt: 0.05 });
    }
    clay.layer('nose', '#2f1c20', { line: 0, shine: true, keep: true });
    clay.ball('head', [0, 1.005, 0.745], [0.057, 0.04, 0.036]);
  }

  static marks(clay) {
    clay.paint(DARK, [0, 0.24, -0.09], [0.43, 0.25, 0.64]);
    clay.paint(CREAM, [0, 0.93, 0.7], [0.19, 0.13, 0.18]);
    clay.paint(CREAM, [0.44, 0.95, 0.54], [0.2, 0.14, 0.26], { both: true, turn: [0, 0, -0.3], fur: [14, 0.08] });
    clay.paint(CREAM, [0.2, 1.29, 0.6], [0.09, 0.055, 0.14], { both: true, turn: [0, 0, -0.3] });
    clay.paint('#a8482a', [0.235, 0.945, 0.62], [0.036, 0.125, 0.16], { both: true, turn: [0, 0, 0.5] });
    clay.paint(CREAM, [0.44, 1.56, 0.22], [0.17, 0.2, 0.24], { both: true, turn: [0, 0, -0.6] });
    clay.paint(RUST, [0.42, 1.52, 0.31], [0.08, 0.12, 0.14], { both: true, turn: [0, 0, -0.6] });
    for (const [y, z, tip] of RINGS) clay.paint(CREAM, [0, y, z], [0.34, 0.34, 0.062], { turn: [tip, 0, 0] });
    clay.paint(RUST, [0, 1.12, -1.46], [0.18, 0.13, 0.18]);
    beans(clay, FEET, '#b0705f', 'leg');
  }

  *trick() {
    const way = sign(-this.x) || 1;
    this.stand = 0.35 * way;
    yield this.hold(0.35, { crouch: 0.6, lean: 0.1, angry: 0.35, smile: 0.1, heed: 0 });
    yield* this.loom();
    this.kick('stretch', -2.2);
    this.set({ lean: 0.06, crouch: 0.5, open: 0, round: 0, pupil: 1 });
    yield this.hold(0.35, { blush: 1, smile: 0.15, ears: -0.8, lid: 0.35 });
    this.gaze.dx = -0.2 * way;
    yield this.hold(0.6, { headYaw: -0.8 * way, headPitch: 0.16, headRoll: -0.12 * way });
    this.gaze.dx = 0;
    this.set({ headYaw: 0.05, headPitch: 0.1, headRoll: 0.2 * way });
    yield this.hold(0.55, { lid: 1, bend: 1, smile: 0.8, ears: 0 });
    this.relax();
    yield 0.2;
  }

  *loom() {
    this.set({ crouch: 0, lean: -0.82, stretch: 0.12, headPitch: -0.12, tail: 1.5 });
    this.set({ open: 1, round: 0.35, angry: 0.6, smile: 0.5, ears: 0.8 });
    this.kick('stretch', 1.3);
    for (const foot of this.feet.filter(({ front }) => front)) foot.hold([foot.side * 0.56, 1.24, 0.22], -1.3);
    yield 0.8;
    this.set({ angry: 0, open: 0.45, round: 0.8, smile: 0, pupil: 0.6 });
    for (let i = 0; i < 5; i++) {
      const side = i % 2 ? 1 : -1;
      yield this.hold(0.13, { tilt: 0.04 * (i + 2) * side, side: 0.025 * i * side });
    }
    this.letGo();
    yield this.hold(0.22, { tilt: 0, side: 0, lean: 0.24, stretch: 0, crouch: 0.3, headPitch: 0.2, tail: 0.2 });
  }

  *take(snack) {
    yield* nibble(this, snack, { times: 2, time: 0.1 });
  }
}
