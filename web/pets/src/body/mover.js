// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { GRAVITY, TAU, abs, atan2, clamp, ease, hypot, min, random, sin, smooth, sqrt, wrap } from '../math.js';
import { Actor } from './actor.js';

const SIDEWAYS = 1.32;
const HARD_LANDING = 3.1;

export class Mover extends Actor {
  static girth = 0.45;

  constructor(world, face) {
    super(face);
    this.world = world;
    this.time = random() * 50;
    this.x = 0;
    this.z = 0;
    this.heading = 0;
    this.vx = 0;
    this.vz = 0;
    this.floor = 0;
    this.spin = 0;
    this.stand = 0;
    this.pace = 0;
    this.motion = { bob: 0, roll: 0, pitch: 0, twist: 0, side: 0, stretch: 0 };
    this.goal = null;
    this.air = null;
    this.twirl = null;
    this.flip = null;
  }

  get height() {
    return this.air?.y ?? 0;
  }

  get rise() {
    return this.air?.vy ?? 0;
  }

  run(story) {
    this.goal = null;
    super.run(story);
  }

  place(x, z = 0, heading = 0) {
    Object.assign(this, { x, z, heading, vx: 0, vz: 0, spin: 0 });
  }

  go(x, { z = this.z, ...how } = {}) {
    this.goal = { x, z, ...how };
    return () => !this.goal;
  }

  chase(at, how) {
    this.goal = { ...how, at };
    return () => !this.goal;
  }

  halt() {
    this.goal = null;
  }

  flow(dt, wanted) {
    for (const [name, [to, rate]] of Object.entries(wanted)) this.motion[name] = ease(this.motion[name], to, rate, dt);
  }

  distance() {
    const { goal } = this;
    if (goal.at) [goal.x, goal.z] = goal.at();
    const dx = goal.x - this.x;
    const dz = goal.z - this.z;
    return { dx, dz, left: hypot(dx, dz) };
  }

  reached(left, { near, slow, most }) {
    const { goal } = this;
    const close = left < (goal.near ?? near);
    const calm = goal.near || hypot(this.vx, this.vz) < slow;
    if (!close || !calm) return false;
    this.stand = goal.face ?? clamp(this.heading, -most, most);
    this.goal = null;
    return true;
  }

  course({ dx, dz, left }, { near }) {
    const side = clamp(atan2(dx, dz), -SIDEWAYS, SIDEWAYS);
    const speed = this.speedTo(left, abs(wrap(side - this.heading)));
    return { wx: (dx / left) * speed, wz: (dz / left) * speed, face: left < near ? this.heading : side };
  }

  steer(push, rule) {
    const still = { wx: 0, wz: 0, face: this.stand };
    const way = this.goal && this.distance();
    const { wx, wz, face } = way && !this.reached(way.left, rule) ? this.course(way, rule) : still;
    const off = hypot(wx - this.vx, wz - this.vz);
    if (off > 1e-5) {
      const gain = min(off, push) / off;
      this.vx += (wx - this.vx) * gain;
      this.vz += (wz - this.vz) * gain;
    }
    return face;
  }

  glide(dt) {
    this.x += this.vx * dt;
    this.z += this.vz * dt;
  }

  veer(face, most, dt, eager = 9) {
    if (this.twirl) return this.turnOn(this.twirl, dt);
    this.spin = ease(this.spin, clamp(wrap(face - this.heading) * eager, -most, most), 16, dt);
    this.heading += this.spin * dt;
  }

  turnOn(twirl, dt) {
    twirl.t = min(twirl.time, twirl.t + dt);
    this.heading = twirl.from + twirl.spin * smooth(0, 1, twirl.t / twirl.time);
    this.spin = 0;
    if (twirl.t < twirl.time) return;
    this.heading = wrap(this.heading);
    this.twirl = null;
  }

  jump(height = 0.4, spin = 0) {
    if (this.air) return;
    this.air = { y: 0, vy: sqrt(2 * GRAVITY * height), top: height, stay: 0 };
    if (spin) this.whirl(spin, 2 * sqrt((2 * height) / GRAVITY));
  }

  hover(height, seconds, spin = 0) {
    this.air = { y: this.height, vy: 0, top: height, stay: seconds };
    if (spin) this.whirl(spin, seconds + sqrt((2 * height) / GRAVITY));
  }

  whirl(spin, time) {
    this.twirl = { from: this.heading, spin, t: 0, time };
  }

  tumble(turns, seconds) {
    this.flip = { by: turns * TAU, t: 0, angle: 0, time: seconds };
  }

  tumbling(dt) {
    const { flip } = this;
    if (!flip) return 0;
    flip.t += dt;
    flip.angle = flip.by * smooth(0, 1, flip.t / flip.time);
    if (flip.t < flip.time) return flip.angle;
    this.flip = null;
    return 0;
  }

  fall(dt) {
    const { air } = this;
    if (!air) return;
    if (air.stay > 0) {
      air.stay -= dt;
      air.y = ease(air.y, air.top + sin(this.time * 9) * 0.02, 7, dt);
      return;
    }
    air.vy -= GRAVITY * dt;
    air.y += air.vy * dt;
    if (air.y <= 0 && air.vy <= 0) this.land(-air.vy);
  }

  land(speed) {
    this.air = null;
    this.landed(speed);
  }

  landed(speed) {
    this.kick('stretch', -min(3.4, speed * 0.75)).kick('ears', -speed * 0.8);
    if (speed <= HARD_LANDING) return;
    this.world.bits.dust(this, { force: min(1, speed / 5), wide: this.constructor.girth + 0.12 });
  }

  *walkTo(x, how) {
    yield this.go(x, how);
    yield 0.08;
  }

  *hop(height = 0.32, spin = 0) {
    yield this.hold(0.12, { crouch: 0.55, stretch: -0.12, ears: -0.5 });
    this.set({ crouch: 0, stretch: 0.08, ears: 0.6 });
    this.jump(height, spin);
    yield () => !this.air;
    yield this.hold(0.09, { stretch: 0, ears: 0, crouch: 0.18 });
    this.set({ crouch: 0 });
  }
}
