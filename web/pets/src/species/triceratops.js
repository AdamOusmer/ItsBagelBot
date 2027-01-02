// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { Walker } from '../body/walker.js';
import { abs, cos, sign, sin } from '../math.js';
import { claws, fourFeet, standing } from './parts.js';

const CREAM = '#fff0cc';
const FEET = fourFeet([0.24, 0.16], [0.26, -0.44]);
const LEANING = { turn: [-0.28, 0, 0] };
const FRILL = [
  [0, 1.55, 0.09, 0.09],
  [0.31, 1.46, 0.11, 0.075],
  [-0.31, 1.46, 0.11, 0.075],
  [0.49, 1.19, 0.19, 0.065],
  [-0.49, 1.19, 0.19, 0.065]
];
const SPOTS = [
  [0.26, 0.86, -0.42, 0.075],
  [0.34, 0.7, -0.14, 0.055],
  [0.12, 0.92, -0.2, 0.05]
];

export class Triceratops extends Walker {
  static gait = {
    ...Walker.gait,
    walk: { ...Walker.gait.walk, speed: 0.9, stride: 0.56, lift: 0.1, roll: 0.09 },
    run: { ...Walker.gait.run, stride: 1, lift: 0.15, bob: 0.09 }
  };
  static bow = { ...Walker.bow, ahead: 1.3 };
  static shadow = 0.68;
  static bones = [
    ['hips', null, [0, 0.52, -0.3]],
    ['chest', 'hips', [0, 0.54, 0.02]],
    ['head', 'chest', [0, 0.76, 0.2]],
    ...standing(FEET)
  ];
  static face = {
    from: [0, 0.99, 0.36],
    top: 1.8,
    eyes: { yaw: 0.53, pitch: 0.04, size: [0.11, 0.145], iris: '#3d5aa8' },
    mouth: { from: [0, 0.82, 0.62], pitch: -0.22, width: 0.13, wrap: 0.27, deep: 0.09, smile: 0.6, jaw: 0.24 },
    cheeks: { yaw: 0.88, pitch: -0.2, size: 0.11, blush: 0.45 }
  };

  static body(clay) {
    clay.layer('body', '#86abf8');
    clay.ball('hips', [0, 0.55, -0.32], [0.4, 0.37, 0.41]);
    clay.ball('chest', [0, 0.54, 0.02], [0.37, 0.34, 0.33], { melt: 0.3 });
    clay.ball('chest', [0, 0.54, 0.19], [0.22, 0.21, 0.22], { melt: 0.09 });
    clay.ball('head', [0, 0.99, 0.36], [0.47, 0.42, 0.41], { taper: -0.08, melt: 0.12 });
    clay.ball('head', [0, 0.82, 0.69], [0.27, 0.19, 0.2], { melt: 0.14 });
    for (const { name, from, x, z } of FEET) {
      clay.limb([from, name], [[x * 0.92, 0.4, z], [x, 0.13, z + 0.01]], [0.17, 0.135], { melt: 0.09 });
      clay.ball(name, [x, 0.085, z + 0.03], [0.15, 0.09, 0.165], { melt: 0.06 });
    }
    const swing = { parent: 'hips', melt: 0.16, stiff: 2.2, drag: 0.42 };
    clay.swing('tail', [[0, 0.58, -0.62], [0, 0.48, -0.88], [0, 0.45, -1.12]], [0.21, 0.12, 0.05], swing);
    this.frill(clay);
    this.horns(clay);
    claws(clay, FEET, { wide: 0.075, ahead: 0.18, r: [0.038, 0.042, 0.038] });
  }

  static frill(clay) {
    clay.layer('frill', '#ff9078');
    clay.ball('head', [0, 1.16, 0.12], [0.5, 0.49, 0.1], { ...LEANING, melt: 0.05 });
    for (const a of [-1.75, -1.17, -0.585, 0, 0.585, 1.17, 1.75]) {
      const up = cos(a) * 0.46;
      const at = [sin(a) * 0.47, 1.16 + up * 0.96, 0.12 - up * 0.28];
      clay.ball('head', at, [0.13, 0.14, 0.085], { ...LEANING, melt: 0.035 });
    }
    for (const [x, y, z, r] of FRILL) clay.paint('#ffd36b', [x, y, z], [r, r, 0.2], { on: 'frill' });
  }

  static horns(clay) {
    clay.layer('horn', '#fff1d6', { keep: true });
    clay.both((s) => {
      const horn = [[0.2 * s, 1.27, 0.61], [0.235 * s, 1.37, 0.69], [0.248 * s, 1.44, 0.72]];
      clay.rope(['head'], horn, [0.098, 0.079, 0.056], { melt: 0.02 });
    });
    clay.limb(['head'], [[0, 0.945, 0.855], [0, 1.005, 0.905]], [0.056, 0.042], { melt: 0.02 });
  }

  static marks(clay) {
    clay.paint(CREAM, [0, 0.22, -0.14], [0.16, 0.13, 0.14]);
    clay.paint(CREAM, [0, 0.52, 0.46], [0.16, 0.19, 0.11]);
    clay.paint(CREAM, [0, 0.78, 0.84], [0.25, 0.155, 0.19]);
    clay.paint('#4a63b8', [0.07, 0.885, 0.88], [0.022, 0.018, 0.05], { both: true });
    for (const [x, y, z, r] of SPOTS) clay.paint('#a9c5ff', [x, y, z], r, { both: true });
  }

  *trick() {
    const way = sign(-this.x) || 1;
    this.stand = 0.8 * way;
    yield this.hold(0.3, { headPitch: 0.16, lean: 0.04, angry: 0.3, smile: 0.2, heed: 0 });
    yield* this.scrape(this.foot(way > 0 ? 'footFR' : 'footFL'));
    yield this.hold(0.4, { crouch: 0.6, lean: 0.14, headPitch: 0.4, angry: 0.5, tail: 1.2 });
    const end = this.x + way * 1.4;
    this.set({ crouch: 0.2 });
    this.go(end, { run: true, face: 0.55 * way });
    yield () => abs(end - this.x) < 0.5;
    yield* this.brake();
    this.stand = 0.2 * way;
    this.set({ lean: -0.06, crouch: 0, headPitch: -0.14, lid: 0, bend: 0 });
    this.kick('stretch', 1.6);
    yield this.hold(0.6, { pupil: 0.55, open: 0.55, round: 0.9, smile: 0, tail: 0 });
    this.set({ ...this.calm, lid: 1, bend: 1, smile: 0.95, blush: 0.9 });
    yield this.hold(0.75, { headRoll: 0.18, headPitch: -0.08, wag: 1.1, heed: 0 });
    this.relax();
    yield 0.2;
  }

  *scrape(paw) {
    const [x, z] = paw.rest;
    for (let i = 0; i < 2; i++) {
      paw.hold([x * 1.15, 0.24, z + 0.22], -0.4);
      yield 0.17;
      paw.hold([x * 1.15, 0.085, z - 0.14], 0.4);
      yield 0.11;
      this.dust(paw);
      yield 0.09;
    }
    paw.release();
  }

  *brake() {
    const fronts = this.feet.filter(({ front }) => front);
    this.set({ lean: -0.2, crouch: 0.45, headPitch: 0.06, angry: 0, lid: 0.9, bend: -0.3, open: 0.4 });
    for (const paw of fronts) paw.hold([paw.rest[0] * 1.25, 0.2, paw.rest[1] + 0.17], -0.35);
    for (let i = 0; i < 3; i++) {
      for (const paw of fronts) this.dust(paw);
      yield 0.11;
    }
    this.letGo();
  }

  dust(paw) {
    this.world.bits.dust(paw, { force: 0.25, wide: 0.3 });
  }
}
