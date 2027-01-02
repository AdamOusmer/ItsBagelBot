// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { Matrix4, Quaternion, Vector3 } from 'three';
import { Follow, PI, TAU, abs, atan2, clamp, ease, exp, fract, hypot, lerp, max, min, sin, smooth, sqrt, wrap } from '../math.js';

const BEATS = {
  L: { walk: 0, run: 0, pair: 1 },
  R: { walk: 0.5, run: 0.5, pair: 0 },
  FL: { walk: 0.25, run: 0, pair: 0 },
  FR: { walk: 0.75, run: 0.5, pair: 1 },
  BL: { walk: 0, run: 0.5, pair: 1 },
  BR: { walk: 0.5, run: 0, pair: 0 }
};
const LONGEST = 1.12;
const TOGETHER = 0.2;
const SHOULDER = [0.05, 0.05, 0.03];

const waited = (feet) => max(...feet.map(({ late }) => late));
const asked = (want) => (typeof want === 'function' ? want() : want);

const end = new Vector3();
const gap = new Vector3();
const root = new Vector3();
const back = new Matrix4();
const pull = new Matrix4();
const turned = new Quaternion();

export class Foot {
  constructor(pet, name) {
    const place = name.slice(4);
    const at = pet.clay.at(name);
    this.pet = pet;
    this.name = name;
    this.beat = BEATS[place];
    this.side = place.endsWith('L') ? 1 : -1;
    this.front = place.startsWith('F');
    this.bone = pet.bone[name];
    this.shin = pet.bone[`shin${place}`];
    this.shin.matrixAutoUpdate = false;
    this.joint = pet.clay.at(`shin${place}`);
    this.way = new Vector3(...at).sub(new Vector3(...this.joint));
    this.long = this.way.length();
    this.way.normalize();
    this.rest = [at[0], at[2]];
    this.high = at[1];
    this.x = at[0];
    this.y = 0;
    this.z = at[2];
    this.turn = 0;
    this.pitch = 0;
    this.roll = 0;
    this.free = 0;
    this.step = null;
    this.late = 0;
    this.ready = true;
    this.last = null;
    this.to = null;
    this.tip = null;
    this.bank = 0;
    this.arm = null;
    this.shoulder = this.front ? this.socket(pet.clay) : null;
  }

  socket(clay) {
    const [x, y, z] = clay.at('chest');
    const [out, up, ahead] = SHOULDER;
    return new Vector3(this.joint[0] + this.side * out, y + up, z + ahead + (this.joint[2] - z) * 0.8)
      .sub(new Vector3(...this.joint));
  }

  home(ahead = 0) {
    const { pet, rest } = this;
    const { x, z } = pet.toWorld([rest[0] * (1 + 0.12 * pet.now.crouch), 0, rest[1]]);
    return [x + pet.vx * ahead, z + pet.vz * ahead];
  }

  stand() {
    [this.x, this.z] = this.home();
    this.y = 0;
    this.pitch = 0;
    this.roll = 0;
    this.turn = this.pet.heading;
    this.step = null;
  }

  land() {
    if (!this.to) this.stand();
  }

  hold(to, tip = null, bank = 0) {
    this.to = to;
    this.tip = tip;
    this.bank = bank;
  }

  release() {
    if (!this.to) return;
    this.hold(null);
    this.arm = null;
    this.begin(0.22, 0.02);
  }

  begin(time, high) {
    const { x, y, z, turn, pitch, roll } = this;
    this.step = { t: 0, time, high, x, y, z, turn, pitch, roll };
    this.late = 0;
  }

  tick(tread, dt) {
    const { pet, bone } = this;
    if (this.to) this.ride(dt);
    else if (pet.air) this.dangle(pet.air, dt);
    else this.walk(tread, dt);
    bone.position.set(this.x, pet.floor + this.high + this.y, this.z);
    bone.rotation.set(this.pitch, this.turn, this.roll, 'YZX');
    this.free = ease(this.free, this.to ? 1 : 0, 12, dt);
  }

  ride(dt) {
    const { pet, joint } = this;
    const quick = typeof this.to === 'function';
    const up = (quick ? 0 : pet.height - pet.now.crouch * pet.legs) - this.high;
    const from = pet.toBody({ x: this.x, y: this.y - up, z: this.z });
    const to = asked(this.to);
    this.arm ??= from.map((value) => new Follow(quick ? 7 : 3.4, 0.12, value));
    const [x, y, z] = this.arm.map((axis, i) => axis.step(quick ? lerp(from[i], to[i], this.free) : to[i], dt));
    const own = pet.toWorld([x, y, z]);
    const tip = asked(this.tip) ?? -clamp(atan2(z - joint[2], joint[1] - y), -0.4, 1.5);
    this.x = own.x;
    this.y = max(0, y + up);
    this.z = own.z;
    this.turn += wrap(pet.heading - this.turn) * (1 - exp(-14 * dt));
    this.pitch = ease(this.pitch, tip, 12, dt);
    this.roll = ease(this.roll, asked(this.bank), 16, dt);
    this.step = null;
    this.late = 0;
  }

  dangle({ y, vy }, dt) {
    const home = this.home();
    const [x, z] = this.last ?? home;
    const slack = exp(-16 * dt);
    const up = vy > 0;
    this.x = home[0] + (this.x - x) * slack;
    this.z = home[1] + (this.z - z) * slack;
    this.y = ease(this.y, up ? max(0, y - 0.05) : y + 0.03 * clamp(y * 6), 40, dt);
    this.pitch = ease(this.pitch, up ? 0.5 : -0.12, 14, dt);
    this.turn = this.pet.heading;
    this.last = home;
    this.step = null;
    this.late = 0;
    this.ready = false;
  }

  walk(tread, dt) {
    const local = fract(tread.phase + (tread.running ? this.beat.run : this.beat.walk));
    this.last = null;
    if (local < tread.duty) this.ready = true;
    if (!this.step) this.lift(local, tread);
    if (this.step) this.swing(tread, dt);
  }

  lift(local, tread) {
    const [x, z] = this.home();
    const off = hypot(x - this.x, z - this.z);
    const step = tread.moving ? this.stride(off, local, tread) : this.shuffle(off);
    if (!step) return;
    this.begin(...step);
    this.ready = false;
  }

  stride(off, local, { duty, long, rate, lift }) {
    const turn = local >= duty && this.ready;
    if (!turn && off <= long * 0.62) return null;
    return [clamp((1 - duty) / max(rate, 0.4), 0.1, 0.32), lift];
  }

  shuffle(off) {
    this.late = this.crooked(off) ? this.late + 1 : 0;
    return this.late && this.next() ? [0.17, 0.055 + min(0.05, off * 0.3)] : null;
  }

  crooked(off) {
    return off + abs(wrap(this.pet.heading - this.turn)) * 0.16 > 0.05;
  }

  next() {
    const mine = this.pet.feet.filter(({ beat }) => beat.pair === this.beat.pair);
    const others = this.pet.feet.filter(({ beat }) => beat.pair !== this.beat.pair);
    if (others.some(({ step }) => step)) return false;
    return mine.some(({ step }) => step && step.t < TOGETHER) || waited(mine) >= waited(others);
  }

  swing({ moving, duty, long }, dt) {
    const { step, pet } = this;
    step.t = min(1, step.t + dt / step.time);
    const half = moving ? (duty * long) / 2 / max(pet.pace, 0.3) : 0;
    const [x, z] = this.home((1 - step.t) * step.time + half);
    const k = smooth(0, 1, step.t);
    this.x = lerp(step.x, x, k);
    this.z = lerp(step.z, z, k);
    this.y = lerp(step.y, 0, k) + step.high * sin(PI * step.t ** 0.85);
    this.turn = step.turn + wrap(pet.heading - step.turn) * k;
    this.roll = step.roll * (1 - k);
    this.pitch = step.pitch * (1 - k) + sin(TAU * step.t) * 0.35 * min(1, step.high * 7);
    if (step.t < 1) return;
    this.step = null;
    this.y = 0;
    this.pitch = 0;
  }

  flip(middle, turn) {
    this.bone.position.sub(middle).applyQuaternion(turn).add(middle);
    this.bone.quaternion.premultiply(turn);
  }

  settle({ air, touch, feelers }) {
    if (air && !this.to) this.reel();
    if (air || this.to) touch.shift(this.bone, feelers[this.name]);
    this.follow();
  }

  reel() {
    const { bone, shin, long } = this;
    gap.copy(shin.rest).applyMatrix4(shin.parent.matrixWorld).sub(bone.position);
    const far = gap.length();
    if (far <= LONGEST * long) return;
    bone.position.addScaledVector(gap, 1 - (LONGEST * long) / far);
    bone.updateMatrixWorld(true);
  }

  follow() {
    const { bone, shin, way, long } = this;
    end.setFromMatrixPosition(bone.matrixWorld).applyMatrix4(back.copy(shin.parent.matrixWorld).invert()).sub(shin.rest);
    root.copy(shin.rest);
    if (this.shoulder) {
      gap.copy(this.shoulder).multiplyScalar(this.free * smooth(-0.6 * long, 0.5 * long, end.y));
      root.add(gap);
      end.sub(gap);
    }
    const short = 0.5 * long - end.length();
    if (short > 0) end.addScaledVector(way, short);
    const k = min(2.4, end.length() / long);
    const wide = clamp(1 / sqrt(k), 0.82, 1.2);
    const { x, y, z } = way;
    const s = k - wide;
    pull.set(
      wide + s * x * x, s * x * y, s * x * z, 0,
      s * x * y, wide + s * y * y, s * y * z, 0,
      s * x * z, s * y * z, wide + s * z * z, 0,
      0, 0, 0, 1
    );
    turned.setFromUnitVectors(way, end.normalize());
    shin.matrix.makeRotationFromQuaternion(turned).multiply(pull).setPosition(root);
    shin.updateMatrixWorld(true);
  }
}
