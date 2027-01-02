// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { Vector3 } from 'three';
import { Swimmer } from '../body/swimmer.js';
import { PI, TAU, clamp, cos, hypot, sin } from '../math.js';

const HANDS = ['leg0', 'leg7'];
const GRAB = [1.25, 0.2, 0.25];
const WAVER = 'leg6';
const HAIL = [1.35, 0.1, -0.1];
const PULSE = 0.075;
const CUPS = [
  { far: 0.33, high: 0.195, size: 1 },
  { far: 0.46, high: 0.075, size: 0.82 },
  { far: 0.6, high: 0.1, size: 0.64 }
];
const SPOTS = [
  [0.2, 1.44, 0.14, 0.09],
  [-0.06, 1.52, -0.02, 0.07],
  [0.34, 1.34, -0.12, 0.06],
  [-0.3, 1.38, 0.02, 0.08]
];

const around = (i) => {
  const a = PI / 8 + (i * PI) / 4;
  return (far, high) => [sin(a) * far, high, cos(a) * far];
};
const LEGS = Array.from({ length: 8 }, (_, i) => ({ name: `leg${i}`, at: around(i) }));

export class Octopus extends Swimmer {
  static parts = { grab: [2.4, 0.2] };
  static swim = { cruise: 0.85, dash: 2, push: 2.6, turn: 5, high: 0.34, bob: 0.1, beat: 0.5, sway: 0.03 };
  static bones = [
    ['hips', null, [0, 0.52, 0]],
    ['head', 'hips', [0, 0.62, 0]]
  ];
  static face = {
    from: [0, 0.96, 0],
    top: 1.55,
    eyes: { yaw: 0.44, pitch: -0.02, size: [0.115, 0.15], iris: '#4a3f8f' },
    mouth: { pitch: -0.32, width: 0.09, smile: 0.7, deep: 0.08, wrap: 0.4, jaw: 0.14 },
    cheeks: { yaw: 0.78, pitch: -0.2, size: 0.1, blush: 0.6 }
  };

  static body(clay) {
    clay.layer('body', '#b094ff');
    clay.ball('head', [0, 1.02, -0.02], [0.53, 0.54, 0.5]);
    clay.ball('hips', [0, 0.56, 0], [0.34, 0.2, 0.32], { melt: 0.2 });
    for (const { name, at } of LEGS) {
      const leg = [at(0.2, 0.5), at(0.36, 0.28), at(0.5, 0.14), at(0.66, 0.2)];
      clay.swing(name, leg, [0.14, 0.12, 0.09, 0.055], { parent: 'hips', melt: 0.09, stiff: 1.8, drag: 0.5 });
    }
    clay.layer('cup', '#ffd9ec', { line: 0 });
    for (const { name, at } of LEGS) {
      CUPS.forEach(({ far, high, size }, i) => {
        clay.ball(`${name}${i}`, at(far, high), [0.04 * size, 0.03 * size, 0.04 * size], { melt: 0.005 });
      });
    }
  }

  static marks(clay) {
    for (const [x, y, z, r] of SPOTS) clay.paint('#cbb6ff', [x, y, z], r);
  }

  constructor(world, model) {
    super(world, model);
    this.hinges = new Map(this.ropes.map(({ name, links }) => {
      const { x, z } = links[0].axis;
      const long = hypot(x, z);
      return [name, { x: z / long, z: -x / long, shift: Number(name.slice(3)) * 1.7 }];
    }));
  }

  swayAlong(dt, swim) {
    super.swayAlong(dt, swim);
    this.flow(dt, {
      stretch: [PULSE * sin(this.beat) * (0.45 + this.effort), 16],
      pitch: [clamp((0.34 * this.pace) / swim.dash - this.rise * 0.03, -0.3, 0.4), 6]
    });
  }

  lead({ name }) {
    const { now, beat, effort, time } = this;
    const { x, z, shift } = this.hinges.get(name);
    const grab = HANDS.includes(name) ? now.grab : 0;
    const hail = name === WAVER ? now.hail : 0;
    return (i) => {
      const squeeze = sin(beat - 0.9 - i * 0.7) * (0.1 + 0.2 * effort);
      const wave = sin(time * 1.3 + shift - i * 0.8) * 0.09;
      const up = hail * (HAIL[i] + 0.3 * now.swish);
      return [x, 0, z, squeeze + wave - now.tail * 0.2 - now.crouch * 0.22 - grab * GRAB[i] - up];
    };
  }

  *take(snack) {
    const [left, right] = HANDS.map((name) => this.ropes.find((rope) => rope.name === name).links.at(-1));
    this.set({ crouch: 0.75, lean: 0.16, headPitch: 0.1, pupil: 1.2, open: 0 });
    yield this.hold(0.42, { smile: 0.7, heed: 0.6 });
    snack.hold(() => new Vector3().addVectors(left.tip, right.tip).multiplyScalar(0.5), 0.7);
    this.watch = null;
    this.stand *= 0.45;
    yield this.hold(0.6, { grab: 1, crouch: 0, lean: 0, headPitch: 0.06, heed: 0 });
    for (let bite = 1; bite <= 3; bite++) {
      yield this.hold(0.17, { open: 1, headPitch: 0.16, grab: 1.14, lid: 0, headRoll: bite % 2 ? 0.06 : -0.06 });
      snack.bite(bite);
      this.crumbs(snack, 4);
      this.kick('stretch', -0.9);
      this.set({ cheekL: 0.3 * bite, cheekR: 0.3 * bite });
      yield this.hold(0.22, { open: 0, headPitch: 0, grab: 0.98, lid: 1, bend: 1 });
    }
    snack.clear();
    yield this.hold(0.1, { grab: 0, headRoll: 0 });
  }

  *trick() {
    yield this.hold(0.3, { crouch: 0.4, stretch: -0.1, tail: -0.8, squint: 0.4 });
    this.set({ crouch: 0, stretch: 0.08, tail: 2.2, open: 0.5, smile: 1, heed: 0 });
    this.hover(0.6, 0.9, 2 * TAU);
    yield () => !this.air;
    this.set({ tail: 0.4, dizzy: 1.1, pupil: 0.6, open: 0.25, round: 0.8, smile: 0.2 });
    for (let i = 0; i < 6; i++) {
      const by = (i % 2 ? 1 : -1) * (1 - i / 9);
      yield this.hold(0.25, { tilt: 0.18 * by, headRoll: 0.14 * by });
    }
    yield this.hold(0.7, { ...this.calm, lid: 1, bend: 1, smile: 0.9 });
    this.relax();
    yield 0.2;
  }
}
