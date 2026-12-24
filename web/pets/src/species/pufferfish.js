// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { Swimmer } from '../body/swimmer.js';
import { TAU, abs, cos, sign, sin, sqrt } from '../math.js';

const MIDDLE = [0, 0.68, 0];
const SPIKES = 46;

function spikeWay(i) {
  const y = 1 - (2 * (i + 0.5)) / SPIKES;
  const r = sqrt(1 - y * y);
  const a = i * TAU * 0.382;
  return [sin(a) * r, y, cos(a) * r];
}

function bare([x, y, z]) {
  const face = z > 0.42 && y > -0.75;
  const tail = y < -0.86 || z < -0.86;
  const fins = abs(x) > 0.82 && abs(y) < 0.4;
  return face || tail || fins;
}

export class Pufferfish extends Swimmer {
  static parts = { full: [3.2, 0.5] };
  static mood = { round: 1, open: 0.42, smile: 0.1 };
  static swim = { ...Swimmer.swim, dash: 3.4, push: 6.5, sway: 0.1 };
  static girth = 0.55;
  static bones = [
    ['hips', null, MIDDLE],
    ['head', 'hips', MIDDLE],
    ['spikes', 'head', MIDDLE]
  ];
  static face = {
    from: MIDDLE,
    top: 1.3,
    eyes: { yaw: 0.5, pitch: 0.13, size: [0.135, 0.165], iris: '#7a5326' },
    mouth: { pitch: -0.2, width: 0.064, smile: 0.1, deep: 0.13, wrap: 0.4, jaw: 0.14 },
    cheeks: { yaw: 0.82, pitch: -0.14, size: 0.11, color: '#ff8a70', blush: 0.55 }
  };

  static body(clay) {
    const thin = (by) => ({ along: [1, 0, 0], by });
    clay.layer('body', '#f5c86a');
    clay.ball('head', MIDDLE, [0.52, 0.5, 0.5]);
    clay.ball('head', [0, 0.64, -0.3], [0.27, 0.27, 0.3], { melt: 0.3 });
    const tail = [[0, 0.66, -0.46], [0, 0.68, -0.66], [0, 0.7, -0.82]];
    const swing = { parent: 'head', bones: 2, melt: 0.07, stiff: 3.4, drag: 0.5, flat: thin(0.42) };
    clay.swing('tail', tail, [0.12, 0.09, 0.15], swing);
    clay.both((s, n) => {
      const fin = [[0.45 * s, 0.56, 0.02], [0.6 * s, 0.54, -0.04], [0.71 * s, 0.53, -0.12]];
      const flat = { along: [0.3 * s, 0.6, 0.75], by: 0.45 };
      clay.swing(`fin${n}`, fin, [0.07, 0.12, 0.09], { parent: 'head', bones: 1, melt: 0.05, stiff: 4.5, drag: 0.45, flat });
    });
    const back = [[0, 1.06, -0.24], [0, 1.13, -0.36], [0, 1.09, -0.46]];
    clay.rope(['head'], back, [0.08, 0.095, 0.08], { melt: 0.06, flat: thin(0.44) });
    clay.layer('spike', '#fbe2a6', { line: 0.8 });
    const ways = Array.from({ length: SPIKES }, (_, i) => spikeWay(i)).filter((way) => !bare(way));
    for (const [x, y, z] of ways) {
      const at = (far) => [x * 0.52 * far, MIDDLE[1] + y * 0.5 * far, z * 0.5 * far];
      clay.limb(['spikes'], [at(0.9), at(1.12)], [0.082, 0.035], { melt: 0.01 });
    }
  }

  static marks(clay) {
    clay.paint('#fffaf0', [0, 0.14, 0.2], [0.75, 0.42, 0.8]);
    clay.paint('#d08f45', [0, 1.14, -0.2], [0.56, 0.4, 0.55], { spots: { scale: 6.5, size: 0.36, seed: 3 } });
    clay.paint('#e0a24b', [0.73, 0.53, -0.1], [0.11, 0.14, 0.14], { both: true });
    clay.paint('#e0a24b', [0, 0.7, -0.84], [0.2, 0.25, 0.12]);
  }

  extra() {
    const { hips, spikes } = this.bone;
    const { full } = this.now;
    hips.scale.multiplyScalar(1 + 0.45 * full);
    spikes.scale.setScalar(0.955 + 0.135 * full);
  }

  *trick() {
    const way = sign(-this.x) || 1;
    const home = this.x;
    yield this.hold(0.35, { crouch: 0.4, stretch: -0.1, lid: 0.7, bend: -0.2, open: 0.7, round: 1, smile: 0, heed: 0 });
    this.set({ full: 1, cross: 1, crouch: 0, stretch: 0, lid: 0, bend: 0 });
    this.kick('stretch', 1.2);
    yield this.hold(0.75, { open: 0.45, pupil: 0.55, armL: 0.9, armR: 0.9, blush: 0.9 });
    this.set({ full: 0, cross: 0, dizzy: 0.9, open: 0.55, armL: 0.2, armR: 0.2, wag: 1.2 });
    this.effort = 1;
    yield* this.zoom(home + way * 1.4, { high: 0.5, turns: 1, time: 0.55 });
    yield* this.zoom(home - way * 0.9, { high: 0.3, turns: -1, time: 0.45 });
    this.go(home, { run: true, face: 0.1 });
    this.effort = 1;
    yield 0.45;
    yield* this.reel();
    this.set({ dizzy: 0, headRoll: 0.12, tilt: 0, lid: 1, bend: 1 });
    this.hearts(2);
    yield this.hold(0.45, { smile: 1, open: 0, round: 0, blush: 0.95 });
    this.relax();
    yield 0.2;
  }

  *zoom(x, { high, turns, time }) {
    this.jump(high);
    this.tumble(turns, time);
    this.go(x, { run: true });
    yield time + 0.02;
  }

  *reel() {
    this.halt();
    this.stand = 0;
    this.set({ dizzy: 1.2, pupil: 0.62, open: 0.3, round: 0.3, smile: 0.5, armL: 0, armR: 0 });
    for (let i = 0; i < 6; i++) {
      const by = (i % 2 ? 1 : -1) * (1 - i / 8);
      yield this.hold(0.2, { headRoll: 0.26 * by, tilt: -0.12 * by });
    }
  }

  *swallow() {
    yield* super.swallow();
    this.set({ full: 1, cross: 1, lid: 0, bend: 0, pupil: 0.6, headPitch: 0, stretch: 0 });
    this.kick('stretch', 1.2);
    yield this.hold(0.75, { lift: 0.25, armL: 0.8, armR: 0.8, blush: 0.95 });
    yield this.hold(0.1, { open: 0.9, round: 1, headPitch: -0.12 });
    this.world.bits.bubble(this.lips(0.12));
    yield this.hold(0.45, { full: 0, cross: 0, pupil: 1.2, lift: 0, armL: 0, armR: 0 });
  }
}
