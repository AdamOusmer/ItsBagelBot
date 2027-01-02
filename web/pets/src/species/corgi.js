// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { Walker } from '../body/walker.js';
import { max, sign, sin } from '../math.js';
import { beans, fourFeet, standing } from './parts.js';

const WHITE = '#fff8ee';
const FEET = fourFeet([0.21, 0.17], [0.23, -0.55], 0.07);

export class Corgi extends Walker {
  static parts = { shimmy: [1.8, 0], blep: [3.4, 0.25] };
  static tempo = 1.15;
  static gait = {
    ...Walker.gait,
    walk: { ...Walker.gait.walk, speed: 0.95, stride: 0.42, lift: 0.085, duty: 0.56, bob: 0.028, roll: 0.13, twist: 0.17 },
    run: { ...Walker.gait.run, speed: 2.7, stride: 0.82, lift: 0.13, bob: 0.09, roll: 0.09, twist: 0.16 }
  };
  static bow = { ...Walker.bow, ahead: 1.25 };
  static shadow = 0.66;
  static bones = [
    ['hips', null, [0, 0.46, -0.46]],
    ['chest', 'hips', [0, 0.48, 0.06]],
    ['head', 'chest', [0, 0.74, 0.22]],
    ['tongue', 'head', [0, 0.8, 0.86]],
    ...standing(FEET)
  ];
  static face = {
    from: [0, 0.97, 0.3],
    top: 1.75,
    eyes: { yaw: 0.49, pitch: 0.05, size: [0.1, 0.132], iris: '#6b3d28' },
    mouth: {
      from: [0, 0.85, 0.62],
      pitch: -0.24,
      width: 0.11,
      cat: 0.6,
      smile: 0.7,
      wrap: 0.22,
      deep: 0.085,
      jaw: 0.26
    },
    cheeks: { yaw: 0.86, pitch: -0.2, size: 0.11, blush: 0.45 }
  };

  beat = 0;

  static body(clay) {
    clay.layer('body', '#f2ab5c');
    clay.ball('hips', [0, 0.49, -0.48], [0.36, 0.34, 0.35]);
    clay.ball('chest', [0, 0.48, 0], [0.33, 0.32, 0.36], { melt: 0.34 });
    clay.ball('chest', [0, 0.47, 0.2], [0.24, 0.23, 0.21], { melt: 0.1 });
    clay.ball('head', [0, 0.97, 0.3], [0.45, 0.39, 0.38], { melt: 0.11 });
    clay.ball('head', [0, 0.85, 0.65], [0.2, 0.155, 0.23], { melt: 0.12 });
    clay.both((s, n) => {
      const ear = [[0.23 * s, 1.21, 0.27], [0.36 * s, 1.47, 0.25], [0.45 * s, 1.72, 0.23]];
      const flat = { along: [0.15 * s, 0, 1], by: 0.56 };
      clay.ball('hips', [0.15 * s, 0.53, -0.66], 0.23, { melt: 0.09 });
      clay.swing(`ear${n}`, ear, [0.19, 0.15, 0.065], { parent: 'head', bones: 1, melt: 0.05, stiff: 4.6, drag: 0.34, flat });
    });
    for (const { name, from, x, z } of FEET) {
      clay.limb([from, name], [[x * 0.95, 0.32, z], [x, 0.1, z + 0.01]], [0.13, 0.105], { melt: 0.06 });
      clay.ball(name, [x, 0.07, z + 0.05], [0.115, 0.075, 0.14], { melt: 0.05 });
    }
    const tail = { parent: 'hips', bones: 1, melt: 0.06, stiff: 4, drag: 0.3 };
    clay.swing('tail', [[0, 0.7, -0.82], [0, 0.8, -0.93]], [0.1, 0.085], tail);
    clay.layer('nose', '#3a2830', { line: 0, shine: true, keep: true });
    clay.ball('head', [0, 0.915, 0.875], [0.07, 0.049, 0.045]);
    clay.layer('tongue', '#ff7d92', { keep: true });
    const tongue = { melt: 0.02, flat: { along: [0, 0.3, 1], by: 0.6 } };
    clay.limb(['tongue'], [[0, 0.79, 0.855], [0, 0.7, 0.885]], [0.05, 0.062], tongue);
  }

  static marks(clay) {
    clay.paint(WHITE, [0, 1.15, 0.66], [0.06, 0.26, 0.24]);
    clay.paint(WHITE, [0, 0.81, 0.76], [0.26, 0.15, 0.22]);
    clay.paint(WHITE, [0, 0.5, 0.44], [0.21, 0.24, 0.14], { fur: [15, 0.09] });
    clay.paint(WHITE, [0, 0.17, -0.2], [0.14, 0.11, 0.22]);
    clay.paint(WHITE, [0, 0, 0.22], [0.6, 0.15, 0.2]);
    clay.paint(WHITE, [0, 0, -0.5], [0.6, 0.15, 0.2]);
    clay.paint(WHITE, [0, 0.5, -0.89], [0.27, 0.23, 0.17]);
    clay.paint(WHITE, [0, 0.82, -0.95], [0.09, 0.08, 0.09]);
    clay.paint('#ffb9b4', [0.36, 1.47, 0.36], [0.085, 0.2, 0.12], { both: true, turn: [0, 0, -0.45] });
    beans(clay, FEET, '#ffa3a8');
  }

  extra(dt) {
    const { hips, chest, tongue } = this.bone;
    const { shimmy, blep } = this.now;
    this.beat += dt * (8 + 34 * shimmy);
    tongue.scale.setScalar(max(0.001, blep));
    const swing = sin(this.beat) * shimmy;
    hips.rotation.y += swing;
    chest.rotation.y -= swing * 0.85;
    hips.rotation.z += swing * 0.3;
    hips.position.x += swing * 0.16;
  }

  *trick() {
    const way = sign(-this.x) || 1;
    this.stand = -2.75 * way;
    yield this.hold(0.6, { smile: 0.8, heed: 0, tail: 0.6 });
    this.set({ crouch: 0.35, lean: 0.08, wag: 1.2, tail: 1 });
    for (let i = 1; i <= 5; i++) yield this.hold(0.2, { shimmy: 0.08 * i });
    this.set({ shimmy: 0.06, twist: 0.35 * way, pupil: 1.2, smile: 0.5 });
    yield this.hold(0.75, { headYaw: 1.9 * way, headPitch: -0.14, headRoll: 0.18 * way });
    yield this.hold(0.14, { shimmy: 0, crouch: 0.6, headYaw: 0, twist: 0, headRoll: 0 });
    this.stand = 0;
    this.set({ crouch: 0, lean: 0, lid: 1, bend: 1, smile: 1, open: 0.5 });
    this.jump(0.42, 2.75 * way);
    yield () => !this.air;
    this.set({ blep: 1, lid: 0, bend: 0, open: 0.16, smile: 0.85 });
    yield this.hold(0.35, { blush: 0.9, headRoll: 0.16, crouch: 0.25 });
    this.set({ lid: 1, bend: 1 });
    this.hearts(2);
    yield 0.55;
    this.relax();
    yield 0.2;
  }

  *lob(snack, high) {
    snack.fly(() => this.lips(0.02, 0.02), high + 0.65);
    this.set({ heed: 0.5, pupil: 1.24, open: 0.25, ears: 0.9 });
    yield () => snack.left < 0.5;
    yield this.hold(0.14, { crouch: 0.7, headPitch: -0.3 });
    this.set({ crouch: 0, open: 1.2, gape: 0.9, headPitch: -0.42, heed: 0 });
    this.jump(0.5);
    yield () => !snack.flight;
    yield* this.snap(snack);
    yield () => !this.air;
    yield this.hold(0.12, { crouch: 0.35 });
  }
}
