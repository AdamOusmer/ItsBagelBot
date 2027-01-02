// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { Swimmer } from '../body/swimmer.js';
import { sign } from '../math.js';

const BLUE = '#6b93bf';
const BLADE = { melt: 0.07, flat: { along: [1, 0, 0], by: 0.45 } };

export class Shark extends Swimmer {
  static bones = [
    ['hips', null, [0, 0.62, -0.12]],
    ['head', 'hips', [0, 0.66, 0.1]]
  ];
  static face = {
    from: [0, 0.7, 0.2],
    top: 1.4,
    eyes: { yaw: 0.54, pitch: 0.24, size: [0.127, 0.16], iris: '#2f5d8c' },
    mouth: { pitch: -0.17, width: 0.22, smile: 0.8, deep: 0.12, wrap: 0.36, jaw: 0.22, teeth: 0.042, toothed: 3 },
    cheeks: { yaw: 0.86, pitch: -0.06, size: 0.1, color: '#ff8f9a', blush: 0.45 }
  };

  static body(clay) {
    clay.layer('body', BLUE);
    clay.ball('head', [0, 0.7, 0.18], [0.49, 0.47, 0.47]);
    clay.ball('head', [0, 0.72, 0.42], [0.33, 0.29, 0.34], { melt: 0.2 });
    clay.ball('hips', [0, 0.65, -0.2], [0.36, 0.37, 0.45], { melt: 0.3 });
    const tail = [[0, 0.65, -0.46], [0, 0.65, -0.72], [0, 0.66, -0.94], [0, 0.68, -1.08]];
    clay.swing('tail', tail, [0.23, 0.14, 0.09, 0.08], { parent: 'hips', melt: 0.14, stiff: 3, drag: 0.5 });
    clay.rope(['tail2'], [[0, 0.68, -1.04], [0, 0.88, -1.18], [0, 1.08, -1.34]], [0.14, 0.12, 0.08], BLADE);
    clay.rope(['tail2'], [[0, 0.66, -1.04], [0, 0.52, -1.16], [0, 0.4, -1.24]], [0.12, 0.1, 0.08], BLADE);
    const back = [[0, 0.98, -0.06], [0, 1.2, -0.17], [0, 1.34, -0.34]];
    clay.rope(['hips'], back, [0.2, 0.145, 0.085], { melt: 0.09, flat: { along: [1, 0, 0], by: 0.42 } });
    clay.layer('flipper', BLUE);
    clay.both((s, n) => {
      const fin = [[0.36 * s, 0.46, 0.08], [0.57 * s, 0.37, -0.03], [0.73 * s, 0.33, -0.18]];
      const flat = { along: [0.3 * s, 0.9, 0.3], by: 0.44 };
      clay.swing(`fin${n}`, fin, [0.11, 0.14, 0.085], { parent: 'head', bones: 2, melt: 0.07, stiff: 4, drag: 0.45, flat });
    });
  }

  static marks(clay) {
    for (const z of [0.07, -0.025, -0.12]) {
      clay.paint('#3f5d85', [0.45, 0.65, z], [0.14, 0.085, 0.017], { both: true, turn: [-0.16, 0, 0] });
    }
    clay.paint('#fffaf4', [0, 0.14, 0.42], [0.8, 0.475, 1.05]);
    clay.paint('#33517a', [0.075, 0.82, 0.76], [0.022, 0.016, 0.05], { both: true });
  }

  *trick() {
    const way = sign(-this.x) || 1;
    yield* this.sneak(way);
    this.stand = 0.1 * way;
    yield this.hold(0.2, { crouch: 1, stretch: -0.1 });
    this.set({ crouch: 0, stretch: 0.06, lean: -0.16, headPitch: -0.14, squint: 0, lid: 0 });
    this.set({ open: 1.25, round: 0, smile: 0.5, pupil: 0.75, armL: 1, armR: 1, gape: 1 });
    this.jump(0.34);
    this.kick('stretch', 1.8);
    yield 0.75;
    this.set({ lean: 0.04, stretch: 0, headPitch: 0.08, headRoll: 0.24, open: 0.5, gape: 0, smile: 1 });
    yield this.hold(0.85, { blush: 1, pupil: 1.2, armL: 0.1, armR: 0.1, crouch: 0.15 });
    this.hearts(2);
    yield this.hold(0.5, { lid: 1, bend: 1, wag: 1 });
    this.relax();
    yield 0.2;
  }

  *sneak(way) {
    this.set({ crouch: 0.95, lean: 0.08, squint: 0.85, lid: 0.45, pupil: 0.85, smile: 0.05, wag: 0, heed: 0 });
    this.go(this.x + way * 0.6, { face: 0.5 * way });
    this.gaze.dx = 0.22 * way;
    yield 0.45;
    this.gaze.dx = -0.22 * way;
    yield 0.45;
  }

  *come(snack) {
    yield* super.come(snack, 1.75);
  }

  *take(snack) {
    const way = sign(snack.x - this.x) || 1;
    this.set({ crouch: 0.5, lean: 0.06, stretch: -0.1, squint: 0.55, angry: 0.4, smile: 0.1, open: 0, pupil: 0.9 });
    for (let i = 0; i < 5; i++) yield this.hold(0.09, i % 2 ? { twist: 0.14, side: 0.04 } : { twist: -0.14, side: -0.04 });
    this.set({ twist: 0, side: 0, stretch: 0.08, squint: 0, angry: 0.2, open: 1.25, gape: 1 });
    this.set({ crouch: 0.95, lean: 0.04, heed: 0.4, armL: 0.5, armR: 0.5 });
    this.effort = 1;
    this.vx = way * 1.2;
    this.go(snack.x + way * 0.7, { run: true, z: snack.z - 0.1, face: way * 0.7 });
    yield () => way * (snack.x - this.lips(0, 0).x) < 0.42 || !this.goal;
    snack.hold(() => this.lips(0.04, 0.02), 0.7);
    yield 0.09;
    yield* this.snap(snack);
    this.set({ crouch: 0, armL: 0, armR: 0, angry: 0, smile: 1 });
    yield () => !this.goal;
  }
}
