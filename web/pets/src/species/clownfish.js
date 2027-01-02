// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { Swimmer } from '../body/swimmer.js';

const WHITE = '#fffaf2';
const DARK = '#3a2b38';
const STRIPES = [
  [0.02, 0.075],
  [-0.42, 0.055]
];

export class Clownfish extends Swimmer {
  static bones = [
    ['hips', null, [0, 0.62, -0.1]],
    ['head', 'hips', [0, 0.64, 0.12]]
  ];
  static face = {
    from: [0, 0.66, 0.2],
    top: 1.35,
    eyes: { yaw: 0.52, pitch: 0.14, size: [0.115, 0.145], iris: '#7a4a2a' },
    mouth: { pitch: -0.2, width: 0.13, smile: 0.8, deep: 0.08, wrap: 0.34, jaw: 0.2 },
    cheeks: { yaw: 0.8, pitch: -0.14, size: 0.09, color: '#ff5f4a' }
  };

  static body(clay) {
    const thin = (by) => ({ along: [1, 0, 0], by });
    clay.layer('body', '#ff8a3c');
    clay.ball('head', [0, 0.66, 0.22], [0.42, 0.5, 0.46]);
    clay.ball('hips', [0, 0.66, -0.16], [0.34, 0.45, 0.44], { melt: 0.3 });
    const tail = [[0, 0.64, -0.5], [0, 0.64, -0.72], [0, 0.64, -0.92], [0, 0.64, -1.12]];
    clay.swing('tail', tail, [0.2, 0.13, 0.17, 0.24], { parent: 'hips', melt: 0.12, stiff: 3, drag: 0.5, flat: thin(0.42) });
    const back = [[0, 1.08, 0.12], [0, 1.2, -0.08], [0, 1.1, -0.34]];
    clay.rope(['hips'], back, [0.12, 0.16, 0.08], { melt: 0.08, flat: thin(0.4) });
    clay.rope(['hips'], [[0, 0.22, -0.08], [0, 0.12, -0.26]], [0.1, 0.07], { melt: 0.08, flat: thin(0.45) });
    clay.both((s, n) => {
      const fin = [[0.36 * s, 0.56, 0.12], [0.55 * s, 0.5, 0], [0.7 * s, 0.46, -0.1]];
      const flat = { along: [0.4 * s, 0.75, 0.55], by: 0.42 };
      clay.swing(`fin${n}`, fin, [0.09, 0.15, 0.1], { parent: 'head', bones: 2, melt: 0.06, stiff: 4, drag: 0.45, flat });
    });
  }

  static marks(clay) {
    for (const [z, wide] of STRIPES) {
      clay.paint(DARK, [0, 0.66, z], [0.9, 0.9, wide + 0.028]);
      clay.paint(WHITE, [0, 0.66, z], [0.9, 0.9, wide]);
    }
    clay.paint(DARK, [0, 0.64, -1.26], [0.4, 0.4, 0.1]);
    clay.paint(DARK, [0, 1.42, -0.1], [0.3, 0.17, 0.5]);
    clay.paint(DARK, [0.82, 0.44, -0.18], [0.14, 0.2, 0.2], { both: true });
  }

  *trick() {
    yield this.hold(0.25, { crouch: 0.6, lean: 0.25, pupil: 1.2 });
    this.tumble(-1, 0.75);
    this.effort = 1;
    yield this.hold(0.75, { crouch: 0, lean: 0, lift: 0.5, open: 0.5, smile: 1, armL: 0.7, armR: 0.7 });
    this.kick('stretch', -1.2);
    this.hearts(2);
    yield this.hold(0.7, { lift: 0, open: 0, lid: 1, bend: 1 });
    this.relax();
    yield 0.2;
  }
}
