// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { Walker } from '../body/walker.js';
import { sign } from '../math.js';
import { fourFeet, standing } from './parts.js';

const WHITE = '#fff6ea';
const DARK = '#dd7a35';
const FEET = fourFeet([0.19, 0.2], [0.2, -0.36]);

export class Cat extends Walker {
  static shadow = 0.6;
  static bones = [
    ['hips', null, [0, 0.5, -0.26]],
    ['chest', 'hips', [0, 0.52, 0.06]],
    ['head', 'chest', [0, 0.72, 0.24]],
    ...standing(FEET)
  ];
  static face = {
    from: [0, 1, 0.3],
    top: 1.6,
    eyes: { yaw: 0.5, pitch: 0, size: [0.115, 0.15], iris: '#4b9a62' },
    mouth: { pitch: -0.32, width: 0.11, cat: 1, smile: 0.6, wrap: 0.3, deep: 0.09, jaw: 0.18 },
    cheeks: { yaw: 0.86, pitch: -0.26, size: 0.11 }
  };

  static body(clay) {
    clay.layer('body', '#ffb45c');
    clay.ball('hips', [0, 0.5, -0.28], [0.34, 0.34, 0.38]);
    clay.ball('chest', [0, 0.52, 0.08], [0.31, 0.32, 0.32], { melt: 0.3 });
    clay.ball('head', [0, 1, 0.3], [0.57, 0.47, 0.47], { taper: -0.12, melt: 0.1 });
    clay.both((s, n) => {
      const flat = { along: [0.25 * s, 0, 1], by: 0.58 };
      const swing = { parent: 'head', bones: 1, melt: 0.06, stiff: 4, drag: 0.35, flat };
      clay.ball('head', [0.095 * s, 0.86, 0.73], [0.12, 0.09, 0.1], { melt: 0.08 });
      clay.swing(`ear${n}`, [[0.32 * s, 1.28, 0.28], [0.42 * s, 1.58, 0.25]], [0.21, 0.055], swing);
    });
    for (const { name, from, x, z } of FEET) {
      clay.limb([from, name], [[x, 0.36, z], [x, 0.11, z + 0.02]], [0.14, 0.11], { melt: 0.1 });
      clay.ball(name, [x, 0.075, z + 0.06], [0.125, 0.08, 0.155], { melt: 0.06 });
    }
    const tail = [[0, 0.58, -0.58], [0, 0.6, -0.86], [0, 0.86, -1.06], [0.05, 1.2, -1]];
    const swing = { parent: 'hips', bones: 5, melt: 0.1, stiff: 1.7, drag: 0.4 };
    clay.swing('tail', tail, [0.1, 0.1, 0.095, 0.085], swing);
    clay.layer('nose', '#e8706f', { line: 0, shine: true }).ball('head', [0, 0.955, 0.805], [0.052, 0.036, 0.035]);
  }

  static marks(clay) {
    clay.paint(WHITE, [0, 0.42, 0.3], [0.21, 0.33, 0.3], { fur: [15, 0.09] });
    clay.paint(WHITE, [0, 0.8, 0.8], [0.27, 0.17, 0.26], { fur: [18, 0.05] });
    clay.paint(WHITE, [0, 0, 0.3], [0.6, 0.13, 0.16]);
    clay.paint(WHITE, [0, 0, -0.3], [0.6, 0.11, 0.16]);
    clay.paint(WHITE, [0.05, 1.27, -0.98], [0.2, 0.15, 0.2]);
    clay.paint('#ffc9c2', [0.38, 1.4, 0.38], [0.1, 0.14, 0.1], { both: true, turn: [0, 0, -0.2] });
    clay.paint(DARK, [0, 1.42, 0.45], [0.035, 0.17, 0.3]);
    clay.paint(DARK, [0.12, 1.4, 0.45], [0.03, 0.12, 0.3], { both: true, turn: [0, 0, -0.1] });
    for (const z of [-0.12, -0.32, -0.52]) clay.paint(DARK, [0, 0.86, z], [0.26, 0.16, 0.035]);
    clay.paint(DARK, [0.56, 0.98, 0.3], [0.1, 0.03, 0.16], { both: true });
    clay.paint(DARK, [0.54, 0.86, 0.3], [0.1, 0.028, 0.14], { both: true });
  }

  *trick() {
    const way = sign(-this.x) || 1;
    this.stand = 0.9 * way;
    this.set({ crouch: 0.85, lean: 0.12, headPitch: -0.12, tail: 0.4 });
    yield this.hold(0.7, { pupil: 1.24, ears: 0.8, smile: 0.2, heed: 0 });
    for (let i = 0; i < 9; i++) {
      const side = i % 2 ? 1 : -1;
      yield this.hold(0.085, { twist: 0.16 * side, side: 0.05 * side, wag: 0.8 });
    }
    this.set({ twist: 0, side: 0, crouch: 0, open: 0.5 });
    this.jump(0.55);
    this.go(this.x + way * 1.3, { run: true, face: 0.3 * way });
    yield () => !this.air;
    yield this.hold(0.3, { crouch: 0.7, open: 0, squint: 0.4, smile: 0.9 });
    yield this.hold(0.8, { ...this.calm, lid: 1, bend: 1, smile: 0.9, wag: 0.9 });
    this.relax();
    yield 0.2;
  }

  *take(snack) {
    const way = sign(this.stand) || 1;
    const spot = this.toBody(snack);
    const paw = this.foot(way > 0 ? 'footFR' : 'footFL');
    this.set({ lean: 0.08, crouch: 0.3, headPitch: 0.1, headRoll: 0.22 * way });
    yield this.hold(0.34, { open: 0, smile: 0.2, pupil: 1.24, heed: 0.8, ears: 0.9 });
    yield* this.prod(snack, { paw, spot, way });
    yield* this.toss(snack, paw, spot);
  }

  *prod(snack, { paw, spot: [x, y, z], way }) {
    for (const mood of [{ headRoll: -0.22 * way, ears: -0.2 }, { headRoll: 0.22 * way, ears: 0.9 }]) {
      paw.hold([x + paw.side * 0.05, y + 0.42, z - 0.12], -0.5);
      yield 0.2;
      paw.hold([x, y + 0.17, z - 0.06], 0.3);
      yield 0.1;
      snack.tap();
      yield this.hold(0.09, mood);
    }
  }

  *toss(snack, paw, [x, y, z]) {
    paw.hold([x, y - 0.02, z - 0.2], 0.6);
    yield this.hold(0.16, { crouch: 0.6, headRoll: 0 });
    paw.hold([x * 0.8, y + 0.75, z - 0.1], -0.9);
    this.set({ crouch: 0, lean: -0.06 });
    this.kick('stretch', 1.2);
    yield 0.04;
    const catching = this.lob(snack, 1.05);
    yield catching.next().value;
    paw.release();
    yield* catching;
  }
}
