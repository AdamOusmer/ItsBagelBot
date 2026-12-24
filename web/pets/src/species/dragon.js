// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { Walker } from '../body/walker.js';
import { abs, clamp, ease, hypot, sin } from '../math.js';
import { twoFeet } from './parts.js';

const GOLD = '#ffd36b';
const SPIKES = [
  { bone: 'head', y: 1.82, z: 0.04, dy: 1, dz: -0.2, r: 0.09 },
  { bone: 'head', y: 1.66, z: -0.24, dy: 0.7, dz: -0.72, r: 0.095 },
  { bone: 'head', y: 1.4, z: -0.35, dy: 0.15, dz: -1, r: 0.09 },
  { bone: 'chest', y: 0.96, z: -0.27, dy: 0.2, dz: -1, r: 0.085 },
  { bone: 'hips', y: 0.7, z: -0.44, dy: 0.55, dz: -0.85, r: 0.085 },
  { bone: 'tail0', y: 0.6, z: -0.66, dy: 0.95, dz: -0.2, r: 0.07 }
];
const BANDS = [
  [0.82, 0.19, 0.37],
  [0.64, 0.23, 0.41],
  [0.46, 0.19, 0.36]
];

export class Dragon extends Walker {
  static parts = { spread: [2.4, 0.2] };
  static gait = { ...Walker.gait, walk: { ...Walker.gait.walk, roll: 0.11, stride: 0.6 } };
  static bones = [
    ['hips', null, [0, 0.58, -0.04]],
    ['chest', 'hips', [0, 0.84, 0]],
    ['head', 'chest', [0, 1.05, 0.08]],
    ...twoFeet([0.24, 0.08, 0.04], [0.27, 0.9, 0.2])
  ];
  static face = {
    from: [0, 1.37, 0.1],
    top: 2,
    eyes: { yaw: 0.52, pitch: 0.08, size: [0.122, 0.163], iris: '#b4641f' },
    mouth: {
      from: [0, 1.21, 0.38],
      pitch: -0.18,
      width: 0.15,
      wrap: 0.31,
      deep: 0.11,
      smile: 0.6,
      teeth: 0.032,
      toothed: 2,
      jaw: 0.28
    },
    cheeks: { yaw: 0.86, pitch: -0.17, size: 0.12, blush: 0.6, color: '#ffa8b8' }
  };

  effort = 0;
  flap = 0;

  static body(clay) {
    clay.layer('body', '#f2625a');
    clay.ball('hips', [0, 0.58, -0.05], [0.42, 0.45, 0.41], { taper: -0.1 });
    clay.ball('chest', [0, 0.87, 0.03], [0.32, 0.33, 0.3], { melt: 0.24 });
    clay.ball('head', [0, 1.37, 0.1], [0.53, 0.46, 0.46], { melt: 0.13 });
    clay.ball('head', [0, 1.21, 0.43], [0.32, 0.21, 0.25], { melt: 0.16 });
    clay.both((s, n) => {
      const foot = `foot${n}`;
      clay.limb(['hips', foot], [[0.22 * s, 0.38, -0.03], [0.25 * s, 0.12, 0.04]], [0.19, 0.14], { melt: 0.12 });
      clay.ball(foot, [0.26 * s, 0.09, 0.11], [0.155, 0.095, 0.2], { melt: 0.07 });
      clay.limb(['chest', `arm${n}`], [[0.27 * s, 0.91, 0.2], [0.37 * s, 0.76, 0.41]], [0.095, 0.075], { melt: 0.05 });
    });
    const tail = [[0, 0.5, -0.32], [0, 0.4, -0.68], [0, 0.46, -0.96], [0, 0.66, -1.1]];
    const swing = { parent: 'hips', bones: 4, melt: 0.18, stiff: 1.7, drag: 0.42 };
    clay.swing('tail', tail, [0.23, 0.14, 0.09, 0.06], swing);
    const heart = { melt: 0.04, flat: { along: [0, 0.45, 1], by: 0.55 } };
    clay.layer('tip', '#ffc24a', { keep: true });
    clay.both((s) => clay.limb(['tail3'], [[0, 0.69, -1.12], [0.11 * s, 0.85, -1.17]], [0.066, 0.105], heart));
    this.horns(clay);
    clay.both((s, n) => this.wing(clay, s, `wing${n}`));
    this.claws(clay);
  }

  static horns(clay) {
    clay.layer('horn', '#fff1d6', { keep: true });
    clay.both((s) => {
      const horn = [[0.23 * s, 1.73, 0.06], [0.3 * s, 1.89, -0.01], [0.34 * s, 1.98, -0.11]];
      clay.rope(['head'], horn, [0.1, 0.075, 0.042], { melt: 0.02 });
    });
    clay.layer('spike', '#ffc24a', { keep: true });
    for (const { bone, y, z, dy, dz, r } of SPIKES) {
      const l = hypot(dy, dz);
      const at = (far) => [0, y + (dy / l) * far, z + (dz / l) * far];
      clay.limb([bone], [at(-0.04), at(0.12)], [r, 0.042], { melt: 0.01, flat: { along: [1, 0, 0], by: 0.85 } });
    }
  }

  static wing(clay, s, name) {
    const bone = `${name}0`;
    const flat = { along: [0, 0, 1], by: 0.45 };
    const wing = [[0.2 * s, 0.93, -0.22], [0.5 * s, 1.09, -0.32], [0.77 * s, 1.17, -0.34]];
    clay.layer(name, '#ffab45');
    clay.swing(name, wing, [0.08, 0.16, 0.085], { parent: 'chest', bones: 1, melt: 0.04, stiff: 4, drag: 0.32, flat });
    clay.ball(bone, [0.49 * s, 0.96, -0.31], [0.12, 0.11, 0.045], { melt: 0.035 });
    clay.ball(bone, [0.68 * s, 1.04, -0.33], [0.11, 0.105, 0.042], { melt: 0.035 });
  }

  static claws(clay) {
    clay.layer('claw', '#fff1d6', { line: 0.6, keep: true });
    clay.both((s, n) => {
      for (const x of [-0.08, 0, 0.08]) {
        clay.ball(`foot${n}`, [0.26 * s + x, 0.065, 0.29 - abs(x) * 0.3], [0.036, 0.038, 0.048], { melt: 0.01 });
      }
    });
  }

  static marks(clay) {
    clay.paint(GOLD, [0, 0.64, 0.34], [0.28, 0.45, 0.34]);
    clay.paint(GOLD, [0, 0.98, 0.3], [0.2, 0.18, 0.22]);
    for (const [y, wide, z] of BANDS) clay.paint('#f2ac3f', [0, y, z], [wide, 0.022, 0.2]);
    clay.paint('#a52f3a', [0.07, 1.3, 0.66], [0.022, 0.018, 0.05], { both: true });
  }

  extra(dt) {
    this.effort = ease(this.effort, this.air ? 1 : clamp(this.pace / 2), 7, dt);
    this.flap += dt * (3 + 17 * this.effort);
  }

  lead(rope) {
    if (!rope.name.startsWith('wing')) return super.lead(rope);
    const side = rope.name.endsWith('L') ? 1 : -1;
    const { armL, armR, spread } = this.now;
    const beat = sin(this.flap) * (0.13 + 0.55 * this.effort);
    return () => [0, side * beat * 0.45, side * (beat + spread * 0.55 + (armL + armR) * 0.075)];
  }

  flame(count, strength, rise) {
    this.world.bits.flame(this.lips(0.2, 0.02), { heading: this.heading, count, strength, rise });
  }

  *trick() {
    this.stand = 0.7;
    this.set({ lean: -0.2, headPitch: -0.3, stretch: 0.1, open: 0.45, round: 0.9, puff: 0.3 });
    yield this.hold(0.5, { smile: 0.2, armL: 0.6, armR: 0.6, spread: 0.6, heed: 0 });
    this.set({ open: 0, round: 0, puff: 1.4, lid: 0.9, bend: -0.2 });
    yield this.hold(0.45, { angry: 0.3, blush: 1, armL: 0.9, armR: 0.9, spread: 1 });
    this.set({ lean: 0.2, headPitch: 0.04, headOut: 0.1, stretch: -0.05, puff: 0, lid: 0, bend: 0 });
    yield this.hold(0.2, { open: 0.55, round: 1, angry: 0.5, spread: -0.2 });
    this.flame(9, 1);
    yield 0.45;
    this.set({ ...this.calm, headPitch: 0.14, open: 0.15, round: 0.8, smile: 0 });
    yield this.hold(0.35, { pupil: 0.6, heed: 0 });
    yield* this.hiccup();
    yield* this.giggle();
    this.relax();
    yield 0.2;
  }

  *hiccup() {
    for (let i = 0; i < 2; i++) {
      yield this.hold(0.11, { lid: 1 });
      yield this.hold(0.2, { lid: 0 });
    }
    this.set({ open: 0.7, round: 0.9, headPitch: -0.2, armL: 0.7, armR: 0.7 });
    this.kick('stretch', 2);
    this.jump(0.14);
    yield 0.07;
    this.flame(3, 0.7);
    yield () => !this.air;
    yield 0.2;
  }

  *giggle() {
    this.set({ lid: 1, bend: 1, round: 0, smile: 1, open: 0.8 });
    this.set({ headPitch: -0.14, armL: 0.3, armR: 0.3, blush: 0.9, wag: 1 });
    for (let i = 0; i < 4; i++) {
      this.kick('stretch', 0.8);
      yield this.hold(0.15, i % 2 ? { headRoll: 0.14, open: 0.45 } : { headRoll: -0.14, open: 0.85 });
    }
  }

  *take(snack) {
    yield* this.sniffAt(1);
    this.set({ lean: -0.14, headPitch: -0.2, crouch: 0.1, stretch: 0.06, puff: 1.2 });
    yield this.hold(0.38, { lid: 0.9, bend: -0.2, blush: 0.9, armL: 0.5, armR: 0.5, spread: 0.8 });
    this.set({ lean: 0.24, headPitch: 0.5, headOut: 0.06, stretch: -0.04, puff: 0 });
    yield this.hold(0.15, { lid: 0, squint: 0.4, open: 0.6, round: 1, spread: -0.1 });
    this.flame(8, 0.8, -1);
    yield 0.2;
    snack.toast();
    yield 0.42;
    this.set({ open: 0, round: 0, headOut: 0, squint: 0, armL: 0, armR: 0 });
    yield this.hold(0.12, { spread: 0, pupil: 1.2, smile: 0.9 });
    yield* this.flick(snack);
  }
}
