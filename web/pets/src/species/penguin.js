// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { Euler, Quaternion } from 'three';
import { Bird } from '../body/bird.js';
import { clamp, cos, sign, sin } from '../math.js';
import { twoFeet } from './parts.js';

const NAVY = '#4a5d8f';
const GOLD = '#ffb52e';
const WHITE = '#fffaf3';
const TOES = [-0.55, 0, 0.55];
const STILL = { bob: [0, 14], roll: [0, 14], pitch: [0, 14], twist: [0, 14], side: [0, 14], stretch: [0, 14] };

const ahead = new Quaternion();
const level = new Quaternion();
const angles = new Euler();

export class Penguin extends Bird {
  static parts = { slide: [2.4, 0], armL: [6, 0.3], armR: [6, 0.3] };
  static mood = { armL: 0.17, armR: 0.17 };
  static tempo = 0.95;
  static gait = {
    ...Bird.gait,
    walk: { ...Bird.gait.walk, speed: 0.66, stride: 0.42, lift: 0.08, roll: 0.19, twist: 0.12, bob: 0.025, duty: 0.66 },
    run: { ...Bird.gait.run, speed: 2.5, stride: 0.82, lift: 0.13, roll: 0.13, bob: 0.07, lean: 0.14 }
  };
  static bones = [
    ['hips', null, [0, 0.52, 0]],
    ['chest', 'hips', [0, 0.74, 0.02]],
    ['head', 'chest', [0, 0.96, 0.05]],
    ['jaw', 'head', [0, 1.1, 0.42]],
    ...twoFeet([0.21, 0.07, 0.05], [0.38, 0.86, 0])
  ];
  static face = {
    from: [0, 1.21, 0.06],
    top: 1.66,
    beak: [0, 1.08, 0.6],
    eyes: { yaw: 0.42, pitch: 0.08, size: [0.115, 0.15], iris: '#6b4226' },
    cheeks: { yaw: 0.68, pitch: -0.14, size: 0.1, color: '#ff7f98', blush: 0.65 }
  };

  spray = 0;

  static body(clay) {
    clay.layer('body', NAVY);
    clay.ball('hips', [0, 0.55, -0.01], [0.45, 0.45, 0.41]);
    clay.ball('chest', [0, 0.82, 0.02], [0.38, 0.36, 0.36], { melt: 0.3 });
    clay.ball('head', [0, 1.22, 0.05], [0.49, 0.45, 0.43], { melt: 0.2 });
    const tail = { parent: 'hips', bones: 1, melt: 0.1, stiff: 4.5, drag: 0.35 };
    clay.swing('tail', [[0, 0.32, -0.34], [0, 0.26, -0.55]], [0.13, 0.055], tail);
    clay.layer('flipper', NAVY);
    clay.both((s, n) => {
      const flipper = [[0.39 * s, 0.87, 0], [0.51 * s, 0.7, 0], [0.55 * s, 0.49, 0]];
      clay.rope([`arm${n}`], flipper, [0.09, 0.12, 0.072], { melt: 0.05, flat: { along: [1, 0.3 * s, 0], by: 0.52 } });
    });
    this.legs(clay);
    this.bill(clay);
  }

  static legs(clay) {
    clay.layer('foot', GOLD, { keep: true });
    clay.both((s, n) => {
      const x = 0.21 * s;
      const foot = `foot${n}`;
      clay.limb(['hips', foot], [[x * 0.95, 0.34, 0], [x, 0.09, 0.05]], [0.085, 0.062], { melt: 0.04 });
      clay.ball(foot, [x, 0.068, 0.12], [0.11, 0.052, 0.13], { melt: 0.04 });
      for (const a of TOES) {
        const toe = [x + sin(a) * 0.16, 0.061, 0.16 + cos(a) * 0.14];
        clay.limb([foot], [[x, 0.066, 0.12], toe], [0.052, 0.044], { melt: 0.03 });
      }
    });
  }

  static bill(clay) {
    const look = { melt: 0.02, flat: { along: [0, 1, 0], by: 0.76 } };
    clay.layer('bill', GOLD, { keep: true });
    clay.limb(['head'], [[0, 1.135, 0.43], [0, 1.115, 0.585]], [0.095, 0.048], look);
    clay.layer('chin', '#f2931d', { line: 0.7, keep: true });
    clay.limb(['jaw'], [[0, 1.078, 0.43], [0, 1.078, 0.545]], [0.07, 0.048], look);
  }

  static marks(clay) {
    clay.paint(WHITE, [0, 0.57, 0.36], [0.33, 0.48, 0.34]);
    clay.paint(WHITE, [0.16, 1.26, 0.42], [0.2, 0.21, 0.24], { both: true });
    clay.paint(WHITE, [0, 1.13, 0.42], [0.26, 0.17, 0.26]);
    clay.paint(WHITE, [0, 1.02, 0.42], [0.13, 0.12, 0.24]);
    clay.paint('#8a3b3a', [0, 1.075, 0.45], [0.075, 0.04, 0.08]);
  }

  swayAlong(dt) {
    if (this.want.slide) this.flow(dt, STILL);
    else super.swayAlong(dt);
  }

  extra(dt) {
    const { slide } = this.now;
    if (slide > 0.01) this.lookAhead(clamp(slide));
    this.spray -= dt;
    if (this.spray <= 0 && this.skids()) this.scatter();
  }

  skids() {
    return this.want.slide && !this.air && this.pace >= 0.5;
  }

  scatter() {
    this.spray = 0.09;
    this.world.bits.dust({ x: this.x - sin(this.heading) * 0.55, z: this.z }, { force: 0.3, wide: 0.3 });
  }

  lookAhead(share) {
    const { head } = this.bone;
    this.holder.updateMatrixWorld(true);
    head.parent.getWorldQuaternion(level).invert();
    ahead.setFromEuler(angles.set(-0.06, this.heading * 0.5, 0, 'YXZ'));
    head.quaternion.slerp(level.multiply(ahead), share);
  }

  *trick() {
    const way = sign(-this.x) || 1;
    yield this.hold(0.22, { crouch: 0.35, lean: -0.08, pupil: 1.2, smile: 0.8, armL: 0.55, armR: 0.55, heed: 0 });
    this.set({ crouch: 0, lean: 0.2 });
    this.go(this.x + way * 2.3, { run: true, face: 0.25 * way });
    yield 0.36;
    for (const foot of this.feet) foot.hold([foot.side * 0.2, 0.36, -0.52], 1.1);
    this.set({ slide: 1, lean: 1.36, lift: -0.11, headPitch: -0.16 });
    this.set({ armL: 0.6, armR: 0.6, open: 0.7, smile: 1, lid: 1, bend: 1 });
    this.jump(0.14);
    yield () => !this.goal;
    yield this.hold(0.2, { open: 0.15, lid: 0, bend: 0 });
    yield* this.standUp();
    this.stand = 0;
    this.set({ headRoll: 0, headYaw: 0 });
    this.hearts(2);
    yield* this.cheer(4);
  }

  *standUp() {
    this.letGo();
    this.set({ slide: 0, lean: 0, lift: 0, headPitch: 0, armL: 0.25, armR: 0.25, open: 0 });
    this.kick('stretch', 1.2);
    yield 0.34;
    this.set({ lid: 0.9, bend: -0.2 });
    for (let i = 0; i < 6; i++) {
      const side = i % 2 ? 1 : -1;
      yield this.hold(0.075, { headRoll: 0.3 * side, headYaw: -0.2 * side });
    }
  }

  *cheer(times) {
    this.set({ lid: 1, bend: 1, smile: 1, blush: 0.95, headPitch: -0.14, crouch: 0 });
    for (let i = 0; i < times; i++) {
      const side = i % 2 ? 1 : -1;
      this.kick('stretch', 0.9);
      yield this.hold(0.12, { armL: 0.95, armR: 0.95, headRoll: 0.1 * side, tilt: 0.04 * side });
      yield this.hold(0.13, { armL: 0.22, armR: 0.22 });
    }
    this.relax();
    yield 0.25;
  }

  *savor(thanks) {
    this.stand = 0;
    this.say(thanks);
    this.hearts(3);
    yield* this.cheer(6);
  }
}
