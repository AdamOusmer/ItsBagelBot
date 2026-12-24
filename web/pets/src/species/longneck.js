// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { Walker } from '../body/walker.js';
import { TAU, clamp, max, min, sign, sin } from '../math.js';
import { claws, fourFeet, standing } from './parts.js';

const BELLY = '#d5f6e8';
const NECK = ['neck0', 'neck1', 'neck2'];
const FEET = fourFeet([0.23, 0.14], [0.25, -0.44]);
const SPOTS = [
  [0.1, 1.04, -0.3, 0.105],
  [-0.2, 0.98, -0.1, 0.075],
  [-0.22, 0.94, -0.48, 0.08],
  [0.32, 0.86, -0.36, 0.075],
  [0.3, 0.9, -0.03, 0.055],
  [0.04, 0.86, -0.66, 0.07],
  [0, 1.24, 0.21, 0.055],
  [0, 1.03, 0.15, 0.065]
];

export class Longneck extends Walker {
  static parts = { wave: [1.6, 0], headPitch: [1.8, 0.2], headYaw: [2, 0.15], headRoll: [2, 0.2] };
  static tempo = 0.9;
  static gait = {
    ...Walker.gait,
    walk: { ...Walker.gait.walk, speed: 0.9, stride: 0.6, lift: 0.11, roll: 0.06, bob: 0.025 },
    run: { ...Walker.gait.run, stride: 1.1, lift: 0.16, bob: 0.08, lean: 0.1 }
  };
  static bow = { ahead: 1.79, wait: 0.44, pose: { crouch: 0.55, lean: 0.3, headPitch: 0.92, tail: 0.8 } };
  static shadow = 0.68;
  static bones = [
    ['hips', null, [0, 0.62, -0.24]],
    ['chest', 'hips', [0, 0.66, 0.06]],
    ['neck0', 'chest', [0, 0.84, 0.24]],
    ['neck1', 'neck0', [0, 1.07, 0.33]],
    ['neck2', 'neck1', [0, 1.3, 0.36]],
    ['head', 'neck2', [0, 1.52, 0.4]],
    ...standing(FEET)
  ];
  static face = {
    from: [0, 1.77, 0.48],
    top: 2.12,
    eyes: { yaw: 0.52, pitch: 0.06, size: [0.1, 0.137], iris: '#1f6f78' },
    mouth: { from: [0, 1.65, 0.68], pitch: -0.2, width: 0.125, wrap: 0.25, deep: 0.08, smile: 0.65, jaw: 0.22 },
    cheeks: { yaw: 0.84, pitch: -0.18, size: 0.11, blush: 0.65, color: '#ff8fa0' }
  };

  static body(clay) {
    clay.layer('body', '#62d0c9');
    clay.ball('hips', [0, 0.65, -0.26], [0.42, 0.39, 0.45]);
    clay.ball('chest', [0, 0.66, 0.06], [0.37, 0.36, 0.34], { melt: 0.3 });
    const neck = [[0, 0.64, 0.1], [0, 0.96, 0.3], [0, 1.19, 0.35], [0, 1.41, 0.37], [0, 1.64, 0.43]];
    clay.rope(['chest', ...NECK, 'head'], neck, [0.28, 0.215, 0.19, 0.18, 0.19], { melt: 0.14 });
    clay.ball('head', [0, 1.77, 0.48], [0.39, 0.35, 0.35], { melt: 0.09 });
    clay.ball('head', [0, 1.65, 0.75], [0.25, 0.17, 0.2], { melt: 0.12 });
    for (const { name, from, x, z } of FEET) {
      clay.limb([from, name], [[x * 0.9, 0.52, z], [x, 0.13, z]], [0.165, 0.14], { melt: 0.08 });
      clay.ball(name, [x, 0.085, z + 0.025], [0.155, 0.09, 0.165], { melt: 0.06 });
    }
    const tail = [[0, 0.64, -0.6], [0, 0.48, -0.95], [0, 0.42, -1.25], [0, 0.52, -1.5]];
    const swing = { parent: 'hips', bones: 4, melt: 0.18, stiff: 1.6, drag: 0.45 };
    clay.swing('tail', tail, [0.26, 0.15, 0.085, 0.045], swing);
    claws(clay, FEET, { wide: 0.075, ahead: 0.17, r: [0.037, 0.042, 0.037] });
  }

  static marks(clay) {
    clay.paint(BELLY, [0, 0.68, 0.45], [0.18, 0.34, 0.2]);
    clay.paint(BELLY, [0, 1.05, 0.52], [0.13, 0.52, 0.17]);
    clay.paint(BELLY, [0, 1.6, 0.84], [0.24, 0.13, 0.18]);
    clay.paint('#2b7f86', [0.065, 1.72, 0.93], [0.022, 0.018, 0.05], { both: true });
    for (const [x, y, z, r] of SPOTS) clay.paint('#ffe08a', [x, y, z], r);
  }

  get throat() {
    return ['head', ...[...NECK].reverse(), 'chest', 'hips'].map((name) => this.clay.at(name));
  }

  poseHead(posture) {
    super.poseHead(posture);
    const { now, gaze, bone, motion } = this;
    const down = max(0, now.headPitch) * 0.72 + min(0, now.headPitch) * 0.17;
    const yaw = now.headYaw + gaze.yaw;
    const side = this.poseNeck(down, yaw);
    const own = clamp(now.headPitch, -0.4, 0.5) * 0.45 + gaze.pitch * 0.8;
    const nod = own - down * 3 - posture.pitch * 0.3 - bone.chest.rotation.x * 0.7;
    const roll = now.headRoll - side * 0.85 - (now.tilt + motion.roll) * 0.4;
    bone.head.rotation.set(nod, yaw * (1 - 0.13 * NECK.length), roll, 'YXZ');
  }

  poseNeck(down, yaw) {
    const { now, time, phase, bone } = this;
    const go = min(1, this.pace);
    const lean = now.headRoll * 0.08 - yaw * 0.035;
    const swings = NECK.map((name, i) => {
      const step = phase * TAU;
      const side = sin(time * 7.2 - i * 1.7) * now.wave + sin(step - i * 0.9) * 0.045 * go + lean;
      const nod = down + sin(step * 2 - i * 0.8) * 0.03 * go;
      bone[name].rotation.set(nod, yaw * 0.13 + now.twist * 0.1, side);
      return side;
    });
    return swings.reduce((sum, side) => sum + side, 0);
  }

  *trick() {
    const way = sign(-this.x) || 1;
    this.stand = 0.55 * way;
    yield this.hold(0.35, { lid: 1, bend: 0.6, smile: 0.8, headPitch: -0.2, heed: 0 });
    this.stand = 0.15 * way;
    yield this.hold(1.5, { wave: 0.52 });
    this.stand = 0.05 * way;
    this.set({ wave: 0, lid: 0, bend: 0, pupil: 1.24, headPitch: 0.44 });
    yield this.hold(0.55, { lean: 0.2, crouch: 0.2, headOut: 0.14, tail: 0.8 });
    yield this.hold(0.45, { headRoll: 0.46, open: 0.3, blush: 0.8 });
    this.hearts(2);
    yield this.hold(0.8, { lid: 1, bend: 1, smile: 1, blush: 1, open: 0.5 });
    this.relax();
    yield 0.2;
  }

  *take(snack) {
    let deep = 0;
    yield* this.sniffAt();
    yield* this.pick(snack);
    snack.hold(() => this.lips(0.1 - 0.2 * deep, 0.12 - 0.1 * deep));
    yield this.hold(0.62, { lean: -0.04, crouch: 0, headPitch: -0.55, tail: 0 });
    for (let i = 1; i <= 2; i++) {
      yield this.hold(0.12, { open: 1.1, headPitch: -0.75 });
      deep = i / 2;
      this.crumbs(snack);
      yield this.hold(0.14, { open: 0.25, headPitch: -0.55 });
    }
    yield* this.snap(snack);
  }

  *swallow() {
    this.set({ cheekL: 0, cheekR: 0, headRoll: 0, headPitch: -0.45 });
    yield this.hold(0.3, { lid: 1, bend: -0.4, smile: 0.3, open: 0 });
    this.expression.gulp(1.15, 0.11);
    yield 0.55;
    yield this.hold(0.6, { headPitch: 0.1, lid: 0, pupil: 1.15 });
  }
}
