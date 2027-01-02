// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { Walker } from '../body/walker.js';
import { cos, max, min, sign, sin } from '../math.js';
import { claws, fourFeet, standing } from './parts.js';

const SAND = '#ffe9ae';
const FEET = fourFeet([0.23, 0.2], [0.28, -0.4]);
const PLATES = [
  { bone: 'head', z: 0.56, y: 1.11, lean: 0.14, r: 0.17 },
  { bone: 'chest', z: 0.24, y: 1.02, lean: -0.06, r: 0.22 },
  { bone: 'hips', z: -0.07, y: 1.13, lean: -0.12, r: 0.26 },
  { bone: 'hips', z: -0.38, y: 1.14, lean: -0.08, r: 0.27 },
  { bone: 'tail0', z: -0.67, y: 0.97, lean: -0.6, r: 0.22 },
  { bone: 'tail1', z: -0.93, y: 0.71, lean: -0.45, r: 0.16 }
];
const SPOTS = [
  [0.36, 0.92, -0.3, 0.075],
  [0.4, 0.72, -0.5, 0.055],
  [0.32, 0.86, -0.04, 0.05]
];

export class Stegosaurus extends Walker {
  static parts = { jelly: [1.6, 0] };
  static gait = {
    ...Walker.gait,
    walk: { ...Walker.gait.walk, speed: 0.9, stride: 0.56, lift: 0.1, roll: 0.1 },
    run: { ...Walker.gait.run, stride: 1, lift: 0.15, bob: 0.1 }
  };
  static bow = { ...Walker.bow, ahead: 1.25, pose: { crouch: 0.55, lean: 0.24, headPitch: 0.24 } };
  static shadow = 0.68;
  static bones = [
    ['hips', null, [0, 0.64, -0.24]],
    ['chest', 'hips', [0, 0.6, 0.1]],
    ['head', 'chest', [0, 0.66, 0.38]],
    ...standing(FEET)
  ];
  static face = {
    from: [0, 0.79, 0.6],
    top: 1.7,
    eyes: { yaw: 0.52, pitch: 0.08, size: [0.105, 0.14], iris: '#8a5a24' },
    mouth: { from: [0, 0.66, 0.82], pitch: -0.2, width: 0.13, wrap: 0.26, deep: 0.085, smile: 0.6, jaw: 0.24 },
    cheeks: { yaw: 0.86, pitch: -0.2, size: 0.1, blush: 0.5 }
  };

  static body(clay) {
    clay.layer('body', '#ffc65c');
    clay.ball('hips', [0, 0.71, -0.25], [0.43, 0.47, 0.47]);
    clay.ball('chest', [0, 0.6, 0.12], [0.34, 0.33, 0.33], { melt: 0.28 });
    clay.ball('head', [0, 0.79, 0.6], [0.43, 0.38, 0.37], { taper: -0.08, melt: 0.09 });
    clay.ball('head', [0, 0.66, 0.88], [0.26, 0.17, 0.18], { melt: 0.12 });
    for (const foot of FEET) this.leg(clay, foot);
    const tail = [[0, 0.68, -0.62], [0, 0.56, -0.96], [0, 0.52, -1.24], [0, 0.6, -1.46]];
    const swing = { parent: 'hips', bones: 4, melt: 0.18, stiff: 1.9, drag: 0.42 };
    clay.swing('tail', tail, [0.28, 0.17, 0.11, 0.075], swing);
    PLATES.forEach((plate, i) => this.plate(clay, plate, i));
    clay.layer('spike', '#fff1d6', { keep: true });
    clay.both((s) => {
      clay.limb(['tail3'], [[0.04 * s, 0.6, -1.42], [0.25 * s, 0.82, -1.5]], [0.07, 0.036], { melt: 0.01 });
      clay.limb(['tail2'], [[0.05 * s, 0.55, -1.25], [0.29 * s, 0.73, -1.27]], [0.075, 0.036], { melt: 0.01 });
    });
    claws(clay, FEET, { wide: 0.065, ahead: 0.17, r: [0.036, 0.04, 0.036] });
  }

  static leg(clay, { name, from, front, x, z }) {
    const { high, radii, paw } = front
      ? { high: 0.42, radii: [0.14, 0.12], paw: [0.135, 0.09, 0.15] }
      : { high: 0.48, radii: [0.19, 0.14], paw: [0.155, 0.09, 0.17] };
    clay.limb([from, name], [[x * 0.92, high, z], [x, 0.13, z + 0.01]], radii, { melt: 0.09 });
    clay.ball(name, [x, 0.085, z + 0.03], paw, { melt: 0.06 });
  }

  static plate(clay, { bone, z, y, lean, r }, i) {
    const name = `plate${i}`;
    const side = i % 2 ? 0.08 : -0.08;
    const at = (high) => [side * (1 + high * 4), y + cos(lean) * high, z + sin(lean) * high];
    const swing = { parent: bone, bones: 1, melt: 0.02, stiff: 2.4, drag: 0.16, flat: { along: [1, 0, 0], by: 0.52 } };
    clay.layer(name, '#3fb6a8');
    clay.swing(name, [at(-0.05), at(r * 0.75), at(r * 1.55)], [r * 0.7, r * 0.9, max(0.07, r * 0.4)], swing);
    clay.paint('#86ded0', at(r * 0.8), [0.2, r * 0.4, r * 0.4], { on: name });
  }

  static marks(clay) {
    clay.paint(SAND, [0, 0.27, -0.08], [0.17, 0.13, 0.13]);
    clay.paint(SAND, [0, 0.5, 0.47], [0.17, 0.21, 0.11]);
    clay.paint(SAND, [0, 0.62, 0.98], [0.25, 0.14, 0.18]);
    clay.paint('#a8682a', [0.065, 0.725, 1.04], [0.022, 0.018, 0.05], { both: true });
    for (const [x, y, z, r] of SPOTS) clay.paint('#ffdd92', [x, y, z], r, { both: true });
  }

  lead(rope) {
    if (!rope.name.startsWith('plate')) return super.lead(rope);
    const at = Number(rope.name.slice(5));
    const idle = 0.035 + 0.05 * min(1, this.pace);
    const shiver = sin(this.time * 13 - at * 0.9) * this.now.jelly;
    return () => [0, 0, shiver + sin(this.sway * 0.8 - at * 0.8) * idle];
  }

  *trick() {
    const way = sign(-this.x) || 1;
    this.stand = 0.45 * way;
    yield this.hold(0.45, { wag: 1.2, tail: 0.6, pupil: 1.2, smile: 0.9, heed: 0 });
    yield* this.wiggle();
    const up = this.feet.filter(({ side }) => side === 1);
    for (const foot of up) foot.hold([foot.rest[0] * 1.6, 0.46, foot.rest[1]], -0.6);
    this.stand = 0.15 * way;
    this.set({ jelly: 0.25, tilt: 0.58, side: -0.22, crouch: 0.55, twist: 0, headRoll: -0.25, headYaw: 0 });
    yield this.hold(0.6, { lid: 0, bend: 0, pupil: 0.5, open: 0.8, round: 0.8, smile: 0 });
    this.letGo();
    this.set({ jelly: 0, tilt: 0, side: 0, crouch: 0.55, lean: -0.2, headRoll: 0 });
    this.kick('stretch', -1.4);
    yield this.hold(0.4, { headPitch: -0.12, round: 0, open: 0, pupil: 1 });
    this.set({ lid: 1, bend: 1, smile: 1, open: 0.55, blush: 0.95 });
    yield this.hold(0.75, { headRoll: 0.2, lean: -0.1, crouch: 0.3 });
    this.relax();
    yield 0.2;
  }

  *wiggle() {
    for (let i = 0; i < 10; i++) {
      const much = (i + 1) / 10;
      const by = i % 2 ? much : -much;
      const shut = much > 0.5 ? 1 : 0;
      this.set({ jelly: 0.42 * much, open: 0.5 * much, lid: shut, bend: shut });
      this.set({ twist: 0.2 * by, side: 0.09 * by, tilt: -0.15 * by, headRoll: 0.16 * by, headYaw: -0.22 * by });
      yield 0.14 - 0.04 * much;
    }
  }
}
