// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { Quaternion, Vector3 } from 'three';
import { Walker } from '../body/walker.js';
import { cos, exp, max, sin, sqrt } from '../math.js';
import { fourFeet, standing } from './parts.js';

const DARK = '#7d523d';
const FEET = fourFeet([0.25, 0.14], [0.28, -0.52]);
const ORANGE = [0, 1.49, 0.27];
const FALL = 5;
const TOSS = 0.85;

const crown = new Vector3();
const slip = new Vector3();
const level = new Quaternion();

export class Capybara extends Walker {
  static mood = { lid: 0.4, bend: -0.25, smile: 0.35, wag: 0, heed: 0.6 };
  static tempo = 0.75;
  static gait = {
    ...Walker.gait,
    walk: { ...Walker.gait.walk, speed: 0.75, stride: 0.5, lift: 0.08, duty: 0.66, bob: 0.02, roll: 0.06, twist: 0.07 },
    run: { ...Walker.gait.run, speed: 2.4, stride: 1, lift: 0.13, bob: 0.08 }
  };
  static bow = { ...Walker.bow, ahead: 1.1 };
  static shadow = 0.72;
  static bones = [
    ['hips', null, [0, 0.55, -0.34]],
    ['chest', 'hips', [0, 0.6, 0.02]],
    ['head', 'chest', [0, 0.84, 0.2]],
    ['orange', 'head', ORANGE],
    ...standing(FEET)
  ];
  static face = {
    from: [0, 1.02, 0.33],
    top: 1.72,
    eyes: { yaw: 0.53, pitch: 0.28, size: [0.1, 0.126], iris: '#6b4028', flat: 0.72, roll: -0.2 },
    mouth: {
      from: [0, 0.93, 0.56],
      pitch: -0.3,
      width: 0.1,
      cat: 0.8,
      smile: 0.35,
      wrap: 0.25,
      deep: 0.08,
      jaw: 0.22
    },
    cheeks: { yaw: 0.95, pitch: -0.14, size: 0.11, blush: 0.4 }
  };

  toss = null;
  hit = 9;
  trail = null;

  static body(clay) {
    clay.layer('body', '#c1916a');
    clay.ball('hips', [0, 0.6, -0.37], [0.43, 0.43, 0.44]);
    clay.ball('chest', [0, 0.58, 0.02], [0.4, 0.39, 0.38], { melt: 0.32 });
    clay.ball('head', [0, 1.04, 0.27], [0.4, 0.36, 0.36], { soft: 2.3, melt: 0.16 });
    clay.ball('head', [0, 0.93, 0.59], [0.235, 0.215, 0.235], { soft: 2.6, melt: 0.11 });
    clay.both((s, n) => {
      const flat = { along: [0.3 * s, 0, 1], by: 0.6 };
      const swing = { parent: 'head', bones: 1, melt: 0.04, stiff: 5, drag: 0.35, flat };
      clay.swing(`ear${n}`, [[0.27 * s, 1.31, 0.12], [0.3 * s, 1.385, 0.1]], [0.095, 0.085], swing);
    });
    for (const { name, from, x, z } of FEET) {
      clay.limb([from, name], [[x * 0.92, 0.4, z], [x, 0.12, z + 0.01]], [0.15, 0.11], { melt: 0.08 });
      clay.ball(name, [x, 0.07, z + 0.06], [0.125, 0.075, 0.15], { melt: 0.05 });
    }
    this.fruit(clay);
  }

  static fruit(clay) {
    const leaf = [[0.01, 1.63, 0.27], [0.1, 1.67, 0.29], [0.2, 1.63, 0.3]];
    const flat = { along: [0, 1, 0.2], by: 0.55 };
    clay.layer('orange', '#ff9b2f', { shine: true, keep: true }).ball('orange', ORANGE, [0.15, 0.132, 0.15]);
    clay.layer('stem', '#7a5a30', { keep: true });
    clay.limb(['orange'], [[0, 1.6, 0.27], [0, 1.66, 0.27]], [0.035, 0.036], { melt: 0.01 });
    clay.layer('leaf', '#57b35a', { keep: true }).rope(['orange'], leaf, [0.036, 0.078, 0.036], { melt: 0.01, flat });
  }

  static marks(clay) {
    clay.paint('#8a5f45', [0, 1.045, 0.8], [0.12, 0.072, 0.11]);
    clay.paint('#4f3226', [0.058, 1.047, 0.815], [0.022, 0.016, 0.06], { both: true, turn: [0, 0, 0.45] });
    clay.paint('#dcb48e', [0, 0.81, 0.66], [0.22, 0.12, 0.22]);
    clay.paint(DARK, [0.295, 1.385, 0.17], [0.038, 0.048, 0.07], { both: true });
    clay.paint(DARK, [0, 0, 0.18], [0.6, 0.13, 0.2]);
    clay.paint(DARK, [0, 0, -0.48], [0.6, 0.13, 0.2]);
  }

  extra(dt) {
    const { head, orange } = this.bone;
    head.getWorldPosition(crown);
    head.getWorldQuaternion(level).invert();
    if (!this.trail || this.trail.distanceToSquared(crown) > 1) this.trail = crown.clone();
    this.trail.lerp(crown, 1 - exp(-16 * dt));
    slip.copy(this.trail).sub(crown).multiplyScalar(0.7).clampLength(0, 0.06);
    slip.y = max(0, slip.y) + this.tossed(dt);
    orange.position.copy(orange.rest).add(slip.applyQuaternion(level));
    this.hit += dt;
    const squash = 0.28 * exp(-7 * this.hit) * cos(17 * this.hit);
    const spin = this.toss?.spin ?? 0;
    orange.scale.set(1 + squash, 1 - squash, 1 + squash);
    orange.rotation.set(0, spin, sin(spin) * 0.35);
  }

  tossed(dt) {
    const { toss } = this;
    if (!toss) return 0;
    toss.speed -= FALL * dt;
    toss.high += toss.speed * dt;
    toss.spin += dt * 7;
    if (toss.high > 0 || toss.speed >= 0) return toss.high;
    this.toss = null;
    this.hit = 0;
    this.kick('stretch', -1.3).kick('headPitch', 1.2);
    return 0;
  }

  *trick() {
    this.stand = 0.45;
    yield this.hold(0.45, { lid: 0.45, heed: 0, smile: 0.3 });
    yield this.hold(0.3, { headPitch: 0.24, crouch: 0.18 });
    yield this.hold(0.1, { headPitch: -0.14, crouch: 0 });
    this.toss = { high: 0, speed: sqrt(2 * FALL * TOSS), spin: 0 };
    this.watch = () => {
      const { x, y, z } = this.bone.orange.getWorldPosition(crown);
      return { x, y, z: z + 1.2 };
    };
    yield this.hold(0.3, { lid: 0.2, bend: 0, headPitch: 0 });
    this.set({ heed: 0.8, headPitch: -0.16 });
    yield () => !this.toss;
    this.watch = null;
    yield this.hold(0.45, { heed: 0, headPitch: 0.04, lid: 0.45, bend: -0.25 });
    yield this.hold(1, { lid: 1, bend: 0.85, smile: 0.7, blush: 0.75, headRoll: 0.08 });
    this.relax();
    yield 0.2;
  }

  *take(snack) {
    let deep = 0;
    yield* this.sniffAt(1);
    yield* this.pick(snack, { size: 0.8, ahead: 0.2, down: 0.05 });
    snack.hold(() => this.lips(0.2 - 0.34 * deep, 0.05));
    yield this.hold(0.5, { lean: 0, crouch: 0, headPitch: 0.02, lid: 0.5, bend: -0.25, open: 0 });
    for (let i = 1; i <= 10; i++) {
      const side = i % 2 ? 1 : -1;
      deep = i / 10;
      if (i % 3 === 0) this.crumbs(snack, 2);
      this.set({ open: side > 0 ? 0.24 : 0.04, cheekL: 0.09 * i, cheekR: 0.09 * i });
      yield this.hold(0.17, { headRoll: 0.05 * side, headYaw: 0.04 * side });
    }
    snack.vanish(() => this.lips(-0.16, 0.05));
    yield this.hold(0.1, { open: 0 });
  }

  *chew() {
    yield* super.chew(3);
  }
}
