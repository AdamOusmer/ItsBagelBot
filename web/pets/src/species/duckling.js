// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { Bird } from '../body/bird.js';
import { cos, sin } from '../math.js';
import { twoFeet } from './parts.js';

const TOES = [-0.6, 0, 0.6];

export class Duckling extends Bird {
  static parts = { flutter: [1.8, 0], shake: [3.6, 0] };
  static tempo = 1.1;
  static gait = {
    ...Bird.gait,
    walk: { ...Bird.gait.walk, speed: 0.85, stride: 0.42, lift: 0.09, roll: 0.19, twist: 0.14, bob: 0.035 },
    run: { ...Bird.gait.run, speed: 2.3, stride: 0.74, lift: 0.14, roll: 0.14, bob: 0.08 }
  };
  static bow = { ...Bird.bow, ahead: 0.82, pose: { crouch: 0.8, lean: 0.45, headPitch: 0.25 } };
  static shadow = 0.58;
  static bones = [
    ['hips', null, [0, 0.52, -0.05]],
    ['chest', 'hips', [0, 0.72, 0.02]],
    ['head', 'chest', [0, 0.94, 0.08]],
    ['jaw', 'head', [0, 1.11, 0.48]],
    ...twoFeet([0.2, 0.07, 0.02], [0.36, 0.8, 0])
  ];
  static face = {
    from: [0, 1.26, 0.12],
    top: 1.75,
    beak: [0, 1.1, 0.76],
    eyes: { yaw: 0.52, pitch: 0.13, size: [0.112, 0.145], iris: '#7a4a22' },
    cheeks: { yaw: 0.82, pitch: -0.17, size: 0.11, color: '#ff8550', blush: 0.6 }
  };

  beat = 0;

  static body(clay) {
    clay.layer('body', '#ffdf5e');
    clay.ball('hips', [0, 0.55, -0.07], [0.43, 0.39, 0.43]);
    clay.ball('chest', [0, 0.7, 0.04], [0.34, 0.32, 0.33], { melt: 0.24 });
    clay.ball('head', [0, 1.26, 0.12], [0.48, 0.44, 0.44], { melt: 0.1 });
    const tail = { parent: 'hips', bones: 1, melt: 0.12, stiff: 4, drag: 0.35 };
    clay.swing('tail', [[0, 0.6, -0.42], [0, 0.7, -0.56], [0, 0.84, -0.64]], [0.17, 0.11, 0.05], tail);
    const tuft = { parent: 'head', bones: 2, melt: 0.05, stiff: 2.6, drag: 0.3 };
    clay.swing('tuft', [[0, 1.64, 0.12], [0, 1.8, 0.1], [0.05, 1.93, 0.16]], [0.075, 0.058, 0.036], tuft);
    for (const [high, end] of [[1.76, [0.21, 1.8, 0.13]], [1.75, [-0.2, 1.77, 0.11]]]) {
      const middle = [end[0] > 0 ? 0.1 : -0.1, high, 0.1];
      clay.rope(['tuft0'], [[0, 1.64, 0.12], middle, end], [0.065, 0.055, 0.036], { melt: 0.05 });
    }
    clay.layer('wing', '#ffd445');
    clay.both((s, n) => {
      const wing = [[0.37 * s, 0.8, 0.02], [0.49 * s, 0.68, -0.04], [0.53 * s, 0.57, -0.17]];
      clay.rope([`arm${n}`], wing, [0.1, 0.125, 0.06], { melt: 0.05, flat: { along: [1, 0.35 * s, 0], by: 0.6 } });
    });
    this.legs(clay);
    this.bill(clay);
  }

  static legs(clay) {
    clay.layer('foot', '#ff962e', { keep: true });
    clay.both((s, n) => {
      const x = 0.2 * s;
      const foot = `foot${n}`;
      clay.limb(['hips', foot], [[x * 0.95, 0.3, 0], [x, 0.07, 0.02]], [0.07, 0.062], { melt: 0.04 });
      clay.ball(foot, [x, 0.06, 0.15], [0.12, 0.036, 0.11], { melt: 0.05 });
      for (const a of TOES) {
        const toe = [x + sin(a) * 0.19, 0.065, 0.1 + cos(a) * 0.16];
        clay.limb([foot], [[x, 0.07, 0.04], toe], [0.05, 0.043], { melt: 0.04 });
      }
    });
  }

  static bill(clay) {
    clay.layer('bill', '#ff9f2c', { shine: true, keep: true });
    clay.ball('head', [0, 1.147, 0.585], [0.19, 0.066, 0.165], { melt: 0.03 });
    clay.ball('head', [0, 1.18, 0.53], [0.12, 0.075, 0.1], { melt: 0.06 });
    clay.both((s) => {
      clay.limb(['head'], [[0.14 * s, 1.14, 0.57], [0.215 * s, 1.17, 0.52]], [0.045, 0.036], { melt: 0.04 });
    });
    clay.layer('chin', '#f07f1f', { line: 0.7, keep: true });
    clay.ball('jaw', [0, 1.09, 0.575], [0.14, 0.045, 0.13], { melt: 0.02 });
  }

  static marks(clay) {
    clay.paint('#a8432c', [0, 1.085, 0.54], [0.12, 0.055, 0.1]);
    clay.paint('#fff0a8', [0, 0.6, 0.42], [0.26, 0.29, 0.26], { fur: [16, 0.06] });
  }

  extra(dt) {
    const { flutter } = this.now;
    this.beat += dt * (10 + 26 * flutter);
    const stroke = sin(this.beat) * 0.75 * flutter;
    this.bone.armL.rotation.z += stroke;
    this.bone.armR.rotation.z -= stroke;
  }

  lead(rope) {
    const held = super.lead(rope);
    if (!rope.name.startsWith('tail')) return held;
    return (i) => {
      const [x, y, z] = held(i);
      return [x, y + sin(this.time * 27) * 0.75 * this.now.shake, z];
    };
  }

  *trick() {
    this.stand = 0.3;
    this.set({ crouch: 0.3, pupil: 1.15, smile: 0.4, heed: 0, angry: 0.25 });
    yield this.hold(0.35, { flutter: 0.3, armL: 0.35, armR: 0.35 });
    yield this.hold(0.35, { flutter: 0.65, crouch: 0.45, armL: 0.5, armR: 0.5 });
    this.set({ flutter: 1, armL: 0.65, armR: 0.65 });
    yield this.hold(0.35, { crouch: 0.6, lid: 0.9, bend: -0.2, angry: 0.5 });
    this.set({ crouch: 0, lid: 0, bend: 0, angry: 0, stretch: 0.08 });
    this.set({ pupil: 0.62, open: 0.7, headPitch: 0.4, headRoll: 0.14 });
    this.hover(0.36, 1.05);
    this.kick('stretch', 1.3);
    yield 0.55;
    yield this.hold(0.45, { headPitch: -0.12, headRoll: -0.1, pupil: 1.2, open: 0.9, smile: 1 });
    this.set({ flutter: 0, pupil: 0.55, open: 0.6, armL: 0.9, armR: 0.9, smile: 0 });
    yield () => !this.air;
    this.set({ crouch: 0.75, stretch: 0, armL: 0, armR: 0, open: 0 });
    yield this.hold(0.22, { headPitch: 0.1, headRoll: 0, pupil: 1, lid: 0.9, bend: -0.3 });
    yield this.hold(0.4, { shake: 1, crouch: 0.15, lid: 0, bend: 0, lean: 0.12 });
    this.set({ shake: 0, crouch: 0, lean: -0.14, stretch: 0.06, headPitch: -0.22, armL: 0.2, armR: 0.2 });
    this.hearts(2);
    yield this.hold(0.55, { lid: 1, bend: 1, smile: 1, blush: 0.9, open: 0.25 });
    this.relax();
    yield 0.2;
  }

  *savor(thanks) {
    yield this.hold(0.45, { shake: 1, crouch: 0.1, lean: 0.1, lid: 0, bend: 0, pupil: 1.2 });
    this.set({ shake: 0, lean: 0 });
    yield* super.savor(thanks);
  }
}
