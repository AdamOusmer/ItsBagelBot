// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { Walker } from '../body/walker.js';
import { hypot, max, min, sin } from '../math.js';
import { fourFeet, standing } from './parts.js';

const FEET = fourFeet([0.25, 0.2], [0.25, -0.32], 0.07);
const GILLS = [
  [[0.47, 1.19], [0.66, 1.37], [0.79, 1.5]],
  [[0.53, 0.98], [0.76, 1.05], [0.95, 1.08]],
  [[0.49, 0.77], [0.69, 0.71], [0.83, 0.62]]
];
const FRINGE = [
  [0, 0.72],
  [1, 0.2],
  [1, 0.68]
];

export class Axolotl extends Walker {
  static parts = { thrill: [1.8, 0] };
  static gait = {
    ...Walker.gait,
    walk: { ...Walker.gait.walk, speed: 0.9, stride: 0.54, lift: 0.09, twist: 0.14 },
    run: { ...Walker.gait.run, speed: 2.5, stride: 1, lift: 0.14, bob: 0.09 }
  };
  static bow = { ...Walker.bow, pose: { crouch: 0.55, lean: 0.34, headPitch: 0.3 } };
  static bones = [
    ['hips', null, [0, 0.45, -0.22]],
    ['chest', 'hips', [0, 0.48, 0.04]],
    ['head', 'chest', [0, 0.66, 0.16]],
    ...standing(FEET)
  ];
  static face = {
    from: [0, 0.93, 0.22],
    top: 1.5,
    eyes: { yaw: 0.64, pitch: 0.16, size: [0.102, 0.126], iris: '#4a2438' },
    mouth: { pitch: -0.18, width: 0.18, smile: 0.85, deep: 0.1, wrap: 0.5, jaw: 0.2 },
    cheeks: { yaw: 0.88, pitch: -0.16, size: 0.11, color: '#ff6c8e', blush: 0.55 }
  };

  ripple = 0;

  static body(clay) {
    clay.layer('body', '#ffb3c7');
    clay.ball('hips', [0, 0.45, -0.24], [0.31, 0.29, 0.35]);
    clay.ball('chest', [0, 0.48, 0.05], [0.33, 0.31, 0.3], { melt: 0.28 });
    clay.ball('head', [0, 0.93, 0.22], [0.6, 0.45, 0.45], { taper: -0.08, melt: 0.1 });
    for (const foot of FEET) this.leg(clay, foot);
    const tail = [[0, 0.45, -0.46], [0, 0.45, -0.74], [0, 0.48, -1.02], [0, 0.52, -1.26]];
    const flat = { along: [1, 0, 0], by: 0.55 };
    clay.swing('tail', tail, [0.2, 0.15, 0.11, 0.07], { parent: 'hips', bones: 4, melt: 0.14, stiff: 3, drag: 0.45, flat });
    const fin = [[0, 0.51, -0.5], [0, 0.51, -0.78], [0, 0.52, -1.04], [0, 0.55, -1.27]];
    const thin = { melt: 0.05, flat: { along: [1, 0, 0], by: 0.34 } };
    clay.rope(['tail0', 'tail1', 'tail2', 'tail3'], fin, [0.15, 0.22, 0.19, 0.12], thin);
    clay.layer('gill', '#f4648f');
    clay.both((s, n) => {
      GILLS.forEach((line, row) => this.gill(clay, `gill${n}${row}`, line.map(([x, y], i) => [x * s, y, 0.14 - i * 0.07])));
    });
  }

  static leg(clay, { name, from, x, z }) {
    const toes = [[0.07, 0.17], [-0.07, 0.17], [0, 0.2]];
    clay.limb([from, name], [[x * 0.85, 0.34, z], [x * 1.08, 0.1, z + 0.03]], [0.125, 0.09], { melt: 0.09 });
    clay.ball(name, [x * 1.1, 0.065, z + 0.08], [0.12, 0.065, 0.13], { melt: 0.05 });
    for (const [side, ahead] of toes) clay.ball(name, [x * 1.1 + side, 0.055, z + ahead], 0.048, { melt: 0.04 });
  }

  static gill(clay, name, points) {
    clay.swing(name, points, [0.066, 0.05, 0.036], { parent: 'head', bones: 2, melt: 0.05, stiff: 2.6, drag: 0.34 });
    for (const [from, share] of FRINGE) {
      const [a, b] = [points[from], points[from + 1]];
      const [x, y, z] = a.map((v, k) => v + (b[k] - v) * share);
      const long = hypot(b[0] - a[0], b[1] - a[1]);
      const [ax, ay] = [(b[0] - a[0]) / long, (b[1] - a[1]) / long];
      for (const up of [0.09, -0.09]) {
        const tip = [x - ay * up + ax * 0.13, y + ax * up + ay * 0.13, z];
        clay.limb([`${name}${from}`], [[x, y, z], tip], [0.044, 0.035], { melt: 0.022 });
      }
    }
  }

  static marks(clay) {
    clay.paint('#f5779f', [0, 0.53, -1.06], [0.4, 0.34, 0.52]);
    clay.paint('#fba2bb', [0, 0.47, -0.9], [0.4, 0.12, 0.4]);
    clay.paint('#ffd9e3', [0, 0.3, 0.3], [0.24, 0.34, 0.34]);
  }

  extra(dt) {
    this.ripple += dt * (3 + 13 * this.now.thrill);
  }

  lead({ name }) {
    return name.startsWith('gill') ? this.fanned(name) : this.waving();
  }

  fanned(name) {
    const side = name[4] === 'L' ? 1 : -1;
    const row = Number(name[5]);
    const { ears, thrill } = this.now;
    const flutter = 0.07 + 0.3 * thrill;
    return (i) => [0, 0, side * (ears * 0.34 + sin(this.ripple - row * 0.9 - i * 0.8) * flutter)];
  }

  waving() {
    const { lean, thrill, wag } = this.now;
    const up = max(0, -lean) * 0.8 + (this.air ? 0.16 : 0);
    const wide = 0.08 + 0.14 * wag;
    return (i) => [up, sin(this.sway - i * 0.9) * wide + sin(this.time * 17 - i * 1.3) * 0.34 * thrill, 0];
  }

  *trick() {
    this.stand = 0.95;
    yield this.hold(0.3, { crouch: 0.4, pupil: 1.2, smile: 1, ears: 0.6, heed: 0 });
    this.set({ crouch: 0.1, open: 0.45, ears: 1 });
    for (let i = 0; i < 10; i++) {
      const side = i % 2 ? 1 : -1;
      yield this.hold(0.07, { headYaw: 0.3 * side, headRoll: 0.14 * side, thrill: min(1, i / 3) });
      yield this.hold(0.07, { twist: 0.2 * side, side: 0.05 * side, tilt: -0.07 * side });
    }
    this.set({ headYaw: 0, headRoll: 0, twist: 0, side: 0, tilt: 0 });
    yield this.hold(0.16, { open: 0, crouch: 0.55, stretch: -0.1 });
    this.set({ crouch: 0, stretch: 0.08, lid: 1, bend: 1, open: 0.4, blush: 0.95 });
    this.jump(0.26);
    yield () => !this.air;
    this.hearts(2);
    yield this.hold(0.7, { thrill: 0, stretch: 0, open: 0, headRoll: 0.18, ears: 0.4 });
    this.relax();
    yield 0.2;
  }

  *take(snack) {
    this.set({ crouch: 0.35, lean: 0.12, headPitch: 0.16, headRoll: 0.2 });
    yield this.hold(0.45, { pupil: 1.24, open: 0, smile: 0.6, thrill: 0.3 });
    yield this.hold(0.16, { headRoll: 0, stretch: -0.1, crouch: 0.55, squint: 0.3 });
    this.set({ stretch: 0.06, crouch: 0.3, squint: 0, open: 1.2, gape: 1 });
    yield this.hold(0.2, { round: 0.7, ears: 1, thrill: 1, headOut: 0.05 });
    snack.fly(() => this.lips(0, 0.02), 0.1, { turns: 0, small: 0.45 });
    yield () => !snack.flight;
    this.set({ headOut: 0, stretch: 0 });
    yield* this.snap(snack);
    this.set({ thrill: 0.7 });
  }

  *savor(thanks) {
    this.set({ thrill: 0 });
    yield* super.savor(thanks);
  }
}
