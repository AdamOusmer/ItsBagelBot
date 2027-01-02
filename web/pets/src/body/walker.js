// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { Quaternion, Vector3 } from 'three';
import { TAU, clamp, cos, ease, fract, hypot, lerp, max, min, sin, smooth, sqrt } from '../math.js';
import { Foot } from './foot.js';
import { Pet } from './pet.js';

const TWO_FEET = { start: 0.15, roll: 1, side: 1, twist: 1, nod: 0 };
const FOUR_FEET = { start: 0.12, roll: 0.5, side: 0.4, twist: 0.55, nod: 0.03 };
const STOP = { near: 0.05, slow: 0.35, most: 0.45 };
const ARMS = [['armL', 1], ['armR', -1]];

const joint = new Vector3();
const high = new Vector3();
const lifted = new Quaternion();
const SHRUG = new Vector3(-0.08, 0.06, 0.05);

function reachOf(feelers) {
  const far = feelers.reduce((best, { at }) => (at.lengthSq() > best.lengthSq() ? at : best), new Vector3());
  return far.clone().normalize();
}

export class Walker extends Pet {
  static gait = {
    walk: { speed: 1.05, stride: 0.72, lift: 0.12, duty: 0.6, bob: 0.03, roll: 0.075, twist: 0.1, lean: 0.03 },
    run: { speed: 2.7, stride: 1.18, lift: 0.2, duty: 0.4, bob: 0.13, roll: 0.05, twist: 0.12, lean: 0.17 },
    push: 7,
    turn: 7
  };
  static sit = { lean: -0.5, crouch: 0.45, headPitch: 0.34 };
  static hi = { elbow: [0.4, 0.12, 0.36], arm: 0.27, out: 0.42, wide: 0.5 };

  constructor(world, model) {
    super(world, model);
    this.phase = 0;
    this.fast = 0;
    this.speed = 0;
    this.four = !!this.bone.footFL;
    if (this.bone.armR) this.hand = reachOf(this.feelers.armR);
    this.feet = Object.keys(this.bone).filter((name) => name.startsWith('foot')).map((name) => new Foot(this, name));
  }

  get legs() {
    return max(0, this.clay.at('hips')[1] - this.sit - 0.03) + 0.16 * this.sit;
  }

  toBody({ x, y, z }) {
    const c = cos(this.heading);
    const s = sin(this.heading);
    const dx = x - this.x;
    const dz = z - this.z;
    return [dx * c - dz * s, y, dx * s + dz * c];
  }

  toWorld([x, y, z]) {
    const c = cos(this.heading);
    const s = sin(this.heading);
    return new Vector3(this.x + x * c + z * s, y, this.z - x * s + z * c);
  }

  foot(name) {
    return this.feet.find((foot) => foot.name === name);
  }

  letGo() {
    for (const foot of this.feet) foot.release();
  }

  run(story) {
    this.letGo();
    super.run(story);
  }

  place(x, z, heading) {
    super.place(x, z, heading);
    for (const foot of this.feet) foot.stand();
  }

  landed(speed) {
    super.landed(speed);
    for (const foot of this.feet) foot.land();
  }

  raise(up) {
    if (!this.four) return super.raise(up);
    const paw = this.foot('footFR');
    if (!up) {
      paw.release();
      this.relax('lean', 'crouch', 'headPitch', 'side', 'tilt');
      return;
    }
    const { sit, hi } = this.constructor;
    const bent = () => hi.out + hi.wide * this.now.swish;
    paw.hold(() => this.beside(paw.side, bent()), -1.45, () => -paw.side * bent() * 1.25);
    this.set({ ...sit, side: 0.05, tilt: 0.05 });
  }

  beside(side, angle) {
    const { elbow: [x, y, z], arm } = this.constructor.hi;
    const [cx, cy, cz] = this.toBody(joint.setFromMatrixPosition(this.bone.chest.matrixWorld));
    return [cx + side * (x + arm * sin(angle)), cy + y + arm * cos(angle), cz + z];
  }

  move(dt) {
    const { gait } = this.constructor;
    const going = !!this.goal;
    const face = this.steer(gait.push * dt, STOP);
    if (going || !this.air) this.glide(dt);
    this.veer(face, gait.turn, dt);
    this.pace = hypot(this.vx, this.vz);
    this.fast = ease(this.fast, smooth(gait.walk.speed * 1.05, gait.run.speed * 0.8, this.pace), 9, dt);
    this.stride(dt);
    this.swayAlong(dt);
  }

  speedTo(left, off) {
    const { walk, run, push } = this.constructor.gait;
    const { speed } = this.goal.run ? run : walk;
    return min(speed, sqrt(2 * push * 0.55 * left) + 0.05) * clamp(1.35 - off * 1.1);
  }

  mix(name) {
    const { walk, run } = this.constructor.gait;
    return lerp(walk[name], run[name], this.fast);
  }

  stride(dt) {
    const long = this.mix('stride');
    const rate = this.pace / long;
    const moving = this.pace > 0.12;
    if (moving && !this.air) this.phase = fract(this.phase + rate * dt);
    const { phase } = this;
    const tread = { phase, long, rate, moving, running: this.fast > 0.5, duty: this.mix('duty'), lift: this.mix('lift') };
    for (const foot of this.feet) foot.tick(tread, dt);
  }

  swayAlong(dt) {
    const feet = this.four ? FOUR_FEET : TWO_FEET;
    const go = smooth(0.1, 0.7, this.pace) * (this.air ? 0.2 : 1);
    const p = this.phase * TAU;
    const beat = fract(this.phase * 2 + feet.start);
    const wave = lerp(0.5 - 0.5 * cos(TAU * beat), 4 * beat * (1 - beat), this.fast);
    const nod = sin(p * 2) * feet.nod * this.fast;
    this.flow(dt, {
      bob: [wave * this.mix('bob') * go, 40],
      stretch: [(wave - 0.45) * lerp(0.03, 0.1, this.fast) * go, 40],
      roll: [sin(p + 0.5) * this.mix('roll') * feet.roll * go, 24],
      side: [-sin(p + 0.5) * 0.03 * feet.side * go, 24],
      twist: [-sin(p + 0.2) * this.mix('twist') * feet.twist * go, 24],
      pitch: [(this.mix('lean') + nod) * go + this.braking(dt), 13]
    });
  }

  braking(dt) {
    const before = this.speed;
    this.speed = this.vx * sin(this.heading) + this.vz * cos(this.heading);
    return clamp(((this.speed - before) / max(dt, 1e-3)) * 0.022, -0.2, 0.16);
  }

  squash(high, pitch) {
    return lerp(1, clamp((high - 0.03) / this.sit, 0.6, 1), max(0, cos(pitch)) ** 2);
  }

  pose(dt) {
    super.pose(dt);
    if (this.flip) this.flipFeet(this.flip.angle);
    if (this.bone.armL) this.poseArms();
  }

  flipFeet(angle) {
    const turn = new Quaternion().setFromAxisAngle(new Vector3(cos(this.heading), 0, -sin(this.heading)), angle);
    const middle = new Vector3(this.x, this.floor + this.bone.hips.position.y, this.z);
    for (const foot of this.feet) foot.flip(middle, turn);
  }

  poseArms() {
    const { now, bone } = this;
    const reach = lerp(0.35, 0.8, this.fast) * smooth(0.1, 0.8, this.pace) * sin(this.phase * TAU);
    for (const [name, side] of ARMS) {
      const out = side * (now[name] * 2.1 + 0.05 * sin(this.time * 2.1));
      bone[name].rotation.set(side * reach - now.armFront, side * now[name] * 0.5, out, 'ZXY');
    }
    if (now.hail > 0.001) this.hailing(bone.armR);
  }

  hailing(arm) {
    const { hail, swish } = this.now;
    const angle = 0.8 + 0.5 * swish;
    high.set(-sin(angle), cos(angle), 0.35).normalize();
    arm.quaternion.slerp(lifted.setFromUnitVectors(this.hand, high), clamp(hail));
    arm.position.copy(arm.rest).addScaledVector(SHRUG, hail);
    arm.scale.setScalar(1 + 0.3 * hail);
  }

  settle() {
    super.settle();
    for (const foot of this.feet) foot.settle(this);
  }

  lead({ name, links }) {
    if (name.startsWith('tail')) return this.wagging(min(1, 3 / links.length));
    if (name.startsWith('ear')) return this.perked(name.endsWith('L') ? 1 : -1);
    return null;
  }

  wagging(share) {
    const { now, sway, phase, pace } = this;
    const wide = (0.1 + 0.42 * now.wag) * share;
    const go = 0.16 * clamp(pace);
    return (i) => [now.tail * 0.32, sin(sway - i * 0.7) * wide + sin(phase * TAU - i * 0.6) * go, 0];
  }

  perked(side) {
    const { ears } = this.now;
    const out = side * ears * (ears < 0 ? 0.75 : 0.16) + this.expression.twitch.of(side);
    return () => [-min(0, ears) * 0.5, 0, out];
  }
}
