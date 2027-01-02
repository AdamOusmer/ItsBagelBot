// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { Group, Matrix4, Vector3 } from 'three';
import { GRAVITY, TAU, abs, atan2, ease, exp, hypot, max, min, round, sign, sin, sqrt } from '../math.js';
import { BITTEN, SNACKS } from './snacks.js';

const SKY = 5.8;
const BUMP = 0.9;

const spot = new Vector3();
const back = new Matrix4();

class Thing {
  constructor(world, node, { x, z, lift, bounce }) {
    this.world = world;
    this.node = node;
    this.x = x;
    this.y = SKY;
    this.z = z;
    this.vx = 0;
    this.vy = 0;
    this.lift = lift;
    this.bounce = bounce;
    this.size = 1;
    this.want = 1;
    this.wobble = 0;
    this.shaken = 0;
    this.touched = false;
    this.rest = false;
    this.held = null;
    world.scene.add(node);
  }

  shake(wobble) {
    this.wobble = wobble;
    this.shaken = 0;
  }

  fall(dt) {
    this.vy -= GRAVITY * dt;
    this.x += this.vx * dt;
    this.y += this.vy * dt;
    if (this.y >= this.lift) return;
    this.y = this.lift;
    this.land(-this.vy);
    this.rub(dt);
  }

  land(speed) {
    this.rest = speed <= BUMP;
    this.vy = this.rest ? 0 : speed * this.bounce;
    if (this.rest) return;
    this.shake(min(0.24, speed * 0.035));
    if (!this.touched) this.world.bits.dust(this, { force: 0.35, wide: 0.3 });
    this.touched = true;
  }

  settle(dt) {
    this.shaken += dt;
    this.size = ease(this.size, this.want, 14, dt);
    const wobble = this.wobble * exp(-7 * this.shaken) * sin(30 * this.shaken);
    const wide = this.size * (1 + wobble);
    this.node.scale.set(wide, this.size * (1 - wobble), wide);
    this.node.position.set(this.x, this.y, this.z);
  }

  clear() {
    this.world.clear(this);
  }
}

export class Snack extends Thing {
  constructor(world, kind, { x, z = 0, by }) {
    const look = SNACKS[kind];
    const states = BITTEN.map((bitten) => world.shelf.take(`${kind}${bitten}`));
    super(world, new Group().add(...states), { x, z, lift: look.lift, bounce: 0.24 });
    this.look = look;
    this.states = states;
    this.by = by;
    this.spin = look.upright ? 0 : 2.5;
    this.face = look.upright ? 0.12 : 0.9;
    this.turn = 0;
    this.flight = null;
    this.grip = 0;
    this.taken = false;
    this.show(0);
  }

  get left() {
    return this.flight ? this.flight.time - this.flight.t : 0;
  }

  show(bitten) {
    this.states.forEach((state, i) => {
      state.visible = i === bitten;
    });
  }

  bite(count) {
    const next = this.look.upright ? null : this.look.bites[count];
    this.show(count);
    this.size *= 1.18;
    if (next) this.turn = atan2(next.at[0], -next.at[2]);
    if (!BITTEN.includes(count)) this.want = 0;
  }

  fly(to, high, { turns = 1, small = 0.6 } = {}) {
    const { x, y, z, node } = this;
    this.held = null;
    this.flight = { from: { x, y, z }, to, high, turns, small, t: 0, time: sqrt((8 * high) / GRAVITY), roll: node.rotation.x };
  }

  hold(to, size = this.want) {
    this.flight = null;
    this.held = to;
    this.want = size;
  }

  vanish(to) {
    this.hold(to, 0);
    this.world.after(0.4, () => this.clear());
  }

  tap() {
    this.vy = 1.5;
    this.rest = false;
    this.shake(0.2);
  }

  toast() {
    for (const state of this.states) {
      state.material = state.material.clone();
      state.material.uniforms.uToast.value = 1;
    }
    this.world.bits.smoke(this);
  }

  tick(dt) {
    if (this.flight) this.soar(this.flight, dt);
    else if (this.held) this.ride(dt);
    else this.drop(dt);
    this.settle(dt);
  }

  soar(flight, dt) {
    const { from, to, high, turns, small, time, roll } = flight;
    flight.t = min(time, flight.t + dt);
    const k = flight.t / time;
    const goal = to();
    this.x = from.x + (goal.x - from.x) * k;
    this.y = from.y + (goal.y - from.y) * k + 4 * high * k * (1 - k);
    this.z = from.z + (goal.z - from.z) * k;
    this.want = 1 + (small - 1) * k;
    this.node.rotation.x = roll + (this.face + turns * TAU) * k;
    if (k >= 1) this.flight = null;
  }

  ride(dt) {
    const { rotation } = this.node;
    this.grip += dt;
    const goal = this.held();
    const k = 1 - exp(-(26 + 500 * this.grip) * dt);
    this.x += (goal.x - this.x) * k;
    this.y += (goal.y - this.y) * k;
    this.z += (goal.z - this.z) * k;
    rotation.x += (this.face - rotation.x) * k * 0.4;
    rotation.y += (round(rotation.y / TAU) * TAU + this.turn - rotation.y) * k * 0.4;
  }

  drop(dt) {
    this.fall(dt);
    this.node.rotation.y += this.spin * dt;
  }

  rub() {
    this.spin *= 0.35;
  }
}

export class Ball extends Thing {
  constructor(world, { x, z = 0.2 }) {
    const core = world.shelf.take('ball');
    super(world, new Group().add(core), { x, z, lift: 0.27, bounce: 0.66 });
    this.core = core;
    this.on = null;
    this.free = 0;
  }

  due(high) {
    const left = this.vy * this.vy + 2 * GRAVITY * (this.y - high);
    return left > 0 ? max(0, (this.vy + sqrt(left)) / GRAVITY) : 0;
  }

  speedTo(high) {
    return sqrt(2 * GRAVITY * max(0.3, high - this.y));
  }

  hit(vx, vy) {
    this.vx = vx;
    this.vy = vy;
    this.rest = false;
    this.free = this.world.clock + 0.3;
    this.shake(0.18);
  }

  leave(seconds) {
    this.world.after(seconds, () => {
      this.want = 0;
      this.world.after(0.35, () => this.clear());
    });
  }

  tick(dt) {
    this.fall(dt);
    if (abs(this.x) > this.world.reach && this.x * this.vx > 0) this.vx *= -0.75;
    if (this.world.clock > this.free) for (const pet of this.world.pets) this.meet(pet);
    this.core.rotation.z -= (this.vx * dt) / this.lift;
    this.settle(dt);
  }

  rub(dt) {
    this.vx *= exp(-1.1 * dt);
  }

  meet(pet) {
    this.nudge(pet);
    this.bump(pet);
  }

  nudge(pet) {
    const wide = pet.constructor.girth + this.lift;
    const deep = this.z - pet.z;
    const side = sign(this.x - pet.x) || 1;
    const room = sqrt(max(0, wide * wide - deep * deep));
    if (abs(this.x - pet.x) > room || this.y > pet.top().y) return;
    this.x = pet.x + side * room;
    if ((this.vx - pet.vx) * side < 0) this.vx = pet.vx + side * 0.6;
  }

  bump(pet) {
    const { matrixWorld } = pet.bone.head;
    const { y, z, half } = pet.skull;
    const [a, b, c] = half.map((size) => size + this.lift);
    spot.set(this.x, this.y, this.z).applyMatrix4(back.copy(matrixWorld).invert());
    const k = hypot(spot.x / a, (spot.y - y) / b, (spot.z - z) / c);
    if (k >= 1 || k < 0.01) return;
    spot.set(spot.x / (a * a * k), (spot.y - y) / (b * b * k), (spot.z - z) / (c * c * k));
    const deep = (1 - k) / spot.length();
    spot.transformDirection(matrixWorld);
    const flat = hypot(spot.x, spot.y);
    const push = min(0.12, deep / max(0.2, flat));
    this.rebound(pet, { nx: spot.x / flat, ny: spot.y / flat, push });
  }

  rebound(pet, { nx, ny, push }) {
    this.x += nx * push;
    this.y = max(this.lift, this.y + ny * push);
    this.on = pet;
    const speed = (this.vx - pet.vx) * nx + this.vy * ny;
    if (speed >= 0) return;
    this.vx -= 1.45 * speed * nx;
    this.vy -= 1.45 * speed * ny;
    this.rest = false;
    if (speed < -1.2) this.shake(min(0.2, -speed * 0.035));
  }
}
