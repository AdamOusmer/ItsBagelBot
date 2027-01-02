// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { Vector3 } from 'three';
import { Hopper } from '../body/hopper.js';
import { cos, exp, max, min, sign, sin } from '../math.js';
import { fourFeet, standing } from './parts.js';

const MOSS = '#86bd30';
const FEET = fourFeet([0.24, 0.3], [0.45, -0.06], 0.07);
const TONGUE = [0, 3, 0];
const FLY = [0.8, 3, 0];
const TONGUE_LONG = 0.7;
const TOES = [-0.65, 0, 0.65];
const HOVERING = { orbit: 0, speed: 0, wide: 0.62, high: 0.22, caught: false };
const TINY = 0.001;

const ahead = new Vector3(0, 0, 1);
const aim = new Vector3();
const goal = new Vector3();

export class Frog extends Hopper {
  static parts = { zap: [7, 0.15], fly: [2.4, 0] };
  static gait = {
    ...Hopper.gait,
    hop: { long: 0.8, high: 0.3, pause: 0.16 },
    dash: { long: 1.35, high: 0.42, pause: 0.06 }
  };
  static shadow = 0.66;
  static bones = [
    ['hips', null, [0, 0.47, -0.16]],
    ['chest', 'hips', [0, 0.55, 0.02]],
    ['head', 'chest', [0, 0.7, 0.08]],
    ['tongue', 'head', TONGUE],
    ['fly', 'head', FLY],
    ...standing(FEET)
  ];
  static face = {
    from: [0, 0.93, 0.11],
    top: 1.6,
    eyes: { from: [0.28, 1.27, 0.14], yaw: 0.24, pitch: 0.06, size: [0.12, 0.14], iris: '#6d5a1e', flat: 0.55, roll: -0.06 },
    mouth: { pitch: -0.14, width: 0.31, smile: 0.62, deep: 0.13, wrap: 0.48, jaw: 0.2 },
    cheeks: { yaw: 0.82, pitch: -0.12, size: 0.12, color: '#ff8a6a', blush: 0.5 }
  };

  spot = new Vector3();
  tip = new Vector3();
  prey = null;
  lure = HOVERING;

  static body(clay) {
    clay.layer('body', '#a4d63e');
    clay.ball('hips', [0, 0.49, -0.18], [0.41, 0.37, 0.39]);
    clay.ball('chest', [0, 0.57, 0.04], [0.4, 0.37, 0.34], { melt: 0.26 });
    clay.ball('head', [0, 0.93, 0.11], [0.59, 0.4, 0.46], { melt: 0.14 });
    clay.both((s) => clay.ball('head', [0.28 * s, 1.27, 0.14], 0.21, { melt: 0.07 }));
    for (const foot of FEET) this.leg(clay, foot);
    clay.layer('tongue', '#ff7096', { shine: true, keep: true });
    clay.limb(['tongue'], [TONGUE, [0, 3, 0.66]], [0.055, 0.055], { melt: 0.02 });
    clay.ball('tongue', [0, 3, 0.68], [0.09, 0.07, 0.09], { melt: 0.04 });
    clay.layer('fly', '#3a3346', { line: 0.5, keep: true }).ball('fly', FLY, [0.05, 0.045, 0.062], { melt: 0.01 });
    clay.layer('wing', '#e8f4ff', { line: 0.5, keep: true });
    clay.both((s) => {
      const turn = [0, 0.3 * s, 0.5 * s];
      clay.ball('fly', [0.8 + 0.055 * s, 3.045, -0.01], [0.055, 0.036, 0.036], { melt: 0.005, turn });
    });
  }

  static leg(clay, { name, side: s, front, x, z }) {
    if (front) {
      clay.limb(['chest', name], [[0.24 * s, 0.52, 0.18], [x, 0.1, z]], [0.11, 0.08], { melt: 0.06 });
    } else {
      clay.ball('hips', [0.37 * s, 0.37, -0.2], [0.18, 0.22, 0.31], { melt: 0.04, turn: [-0.45, 0.25 * s, 0] });
      clay.limb(['hips', name], [[0.45 * s, 0.31, -0.32], [x, 0.1, z]], [0.12, 0.08], { melt: 0.05 });
    }
    clay.ball(name, [x, 0.06, z + 0.06], [0.1, 0.055, 0.11], { melt: 0.05 });
    const { out, long } = front ? { out: 0, long: 0.17 } : { out: 0.3 * s, long: 0.22 };
    for (const a of TOES) {
      const tip = [x + sin(a + out) * 0.19, 0.055, z + 0.06 + cos(a + out) * long];
      clay.limb([name], [[x, 0.055, z + 0.06], tip], [0.042, 0.038], { melt: 0.025 });
      clay.ball(name, tip, 0.055, { melt: 0.02 });
    }
  }

  static marks(clay) {
    clay.paint('#fff3bd', [0, 0.51, 0.43], [0.28, 0.37, 0.32]);
    clay.paint('#6fa82f', [0.07, 1.02, 0.56], [0.022, 0.018, 0.06], { both: true });
    clay.paint(MOSS, [0.2, 1.03, -0.27], [0.11, 0.1, 0.12]);
    clay.paint(MOSS, [-0.12, 0.8, -0.43], [0.09, 0.09, 0.1]);
    clay.paint(MOSS, [0.5, 0.49, -0.26], [0.08, 0.08, 0.1], { both: true });
  }

  run(story) {
    this.prey = null;
    super.run(story);
  }

  extra(dt) {
    const { tongue, fly } = this.bone;
    const [x, y, z] = this.seats.mouth.map((v, i) => v - this.clay.at('head')[i]);
    const out = max(0, this.now.zap);
    const size = this.now.fly;
    const { caught } = this.lure;
    this.lure.orbit += dt * this.lure.speed;
    this.spot.lerp(this.target([x, y, z]), size < 0.01 ? 1 : 1 - exp(-14 * dt));
    tongue.position.set(x, y, z - 0.14 + 0.1 * min(1, out * 3));
    aim.copy(this.spot).sub(tongue.position);
    const long = aim.length();
    const thick = out > 0.02 ? 1 : TINY;
    tongue.quaternion.setFromUnitVectors(ahead, aim.divideScalar(long));
    tongue.scale.set(thick, thick, max(TINY, (out * long) / TONGUE_LONG));
    this.tip.copy(tongue.position).addScaledVector(aim, out * long);
    fly.position.copy(caught ? this.tip : this.spot);
    const shown = caught && out < 0.08 ? TINY : max(TINY, size);
    fly.scale.set(shown, shown * (1 + 0.12 * sin(this.time * 60)), shown);
  }

  target([, y, z]) {
    const { prey } = this;
    const { orbit, wide, high } = this.lure;
    if (prey) return this.bone.head.worldToLocal(goal.set(prey.x, prey.y, prey.z));
    return goal.set(sin(orbit) * wide, y + high + sin(orbit * 3) * 0.05, z + 0.12 + cos(orbit) * wide * 0.75);
  }

  *come(snack) {
    yield* super.come(snack, 1.65);
  }

  *take(snack) {
    this.set({ crouch: 0.5, headPitch: 0.14, lean: 0.06, angry: 0.25 });
    yield this.hold(0.42, { smile: 0.1, open: 0, pupil: 1.1, heed: 0.4 });
    this.prey = { x: snack.x, y: snack.y, z: snack.z };
    yield this.hold(0.14, { zap: 1, open: 0.9, angry: 0, pupil: 0.75, lean: 0.12 });
    snack.hold(() => this.bone.head.localToWorld(this.tip.clone()), 0.9);
    snack.tap();
    this.kick('stretch', 1.3);
    yield 0.1;
    snack.want = 0.5;
    yield this.hold(0.19, { zap: 0, open: 1.25, gape: 0.8, lean: -0.04, crouch: 0.2, headPitch: -0.06 });
    yield* this.snap(snack);
    this.prey = null;
  }

  *trick() {
    const way = sign(-this.x) || 1;
    this.stand = 0.55 * way;
    this.lure = { orbit: -1.6 * way, speed: 5.6, wide: 0.78, high: 0.72, caught: false };
    this.watch = () => this.bone.fly.getWorldPosition(new Vector3());
    yield this.hold(0.75, { fly: 1, pupil: 1.2, smile: 0.2, heed: 1, open: 0 });
    yield this.hold(0.45, { crouch: 0.4, headPitch: -0.08, angry: 0.3, smile: 0 });
    this.lure = { ...HOVERING, orbit: 0.55 * way };
    yield 0.32;
    yield this.hold(0.17, { zap: 1, open: 0.8, lean: -0.06, angry: 0, pupil: 0.8 });
    this.lure.caught = true;
    this.kick('stretch', 1.2);
    yield 0.05;
    yield this.hold(0.2, { zap: 0 });
    yield* this.gobble();
    this.relax();
    yield 0.2;
  }

  *gobble() {
    this.watch = null;
    this.set({ fly: 0, open: 0, lean: 0, crouch: 0.15, lid: 1, bend: -0.2 });
    yield this.hold(0.45, { puff: 0.8, pupil: 1, headPitch: -0.14, heed: 0, smile: 0.3 });
    this.kick('stretch', -1.6);
    yield this.hold(0.25, { puff: 0, headPitch: 0.16, crouch: 0.3 });
    this.hearts(2);
    yield this.hold(0.7, { headPitch: -0.04, headRoll: 0.16, bend: 1, smile: 1, blush: 0.95, crouch: 0 });
  }
}
