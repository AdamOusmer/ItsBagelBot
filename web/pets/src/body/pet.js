// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { Vector3 } from 'three';
import { GRAVITY, TAU, between, clamp, jitter, max, min, pick, random, sign } from '../math.js';
import { Eater, HAPPY } from './eater.js';

const EAGER = { ears: 0.9, pupil: 1.2, wag: 1, open: 0.45, smile: 0.95, lid: 0, bend: 0, heed: 1 };
const NUDGE = { wait: 0.14, pose: { lean: 0.26, crouch: 0, headPitch: 0.1 } };
const OUTSIDE = 2.2;

const either = () => (random() < 0.5 ? 1 : -1);

export class Pet extends Eater {
  *life() {
    yield between(0.4, 1.2);
    for (;;) {
      if (random() < 0.36) yield* this.stroll();
      else yield* pick(this.pastimes()).call(this);
      this.relax();
      yield between(1, 2.6);
    }
  }

  pastimes() {
    const { peek, wonder, sniff, shakeOff, yawn, trick, skip } = this;
    return [peek, peek, wonder, wonder, sniff, shakeOff, yawn, trick, skip];
  }

  *stroll() {
    const { reach } = this.world;
    yield* this.walkTo(clamp(this.x + jitter(2.6), -reach, reach), { z: jitter(0.3) });
  }

  *skip() {
    yield* this.hop(0.2);
    yield* this.hop(0.28);
  }

  *peek() {
    const side = either();
    this.gaze.dx = 0.16 * side;
    yield this.hold(between(0.8, 1.3), { headYaw: 0.7 * side, headPitch: -0.05, ears: 0.6, heed: 0 });
    this.gaze.dx = -0.16 * side;
    yield this.hold(between(0.8, 1.3), { headYaw: -0.65 * side });
    this.relax();
    yield 0.3;
  }

  *wonder() {
    const side = either();
    yield this.hold(between(0.9, 1.5), { headRoll: 0.36 * side, ears: 0.8, pupil: 1.14, smile: 0.25 });
    yield this.hold(between(0.7, 1.1), { headRoll: -0.3 * side });
    this.relax();
    yield 0.3;
  }

  *sniff() {
    yield this.hold(0.35, { lean: 0.2, headPitch: 0.42, crouch: 0.35, ears: 0.3, heed: 0 });
    for (let i = 0; i < 4; i++) {
      yield this.hold(0.16, { headPitch: 0.36 + 0.1 * (i % 2), headYaw: i % 2 ? 0.16 : -0.16 });
    }
    this.relax();
    yield 0.35;
  }

  *shakeOff() {
    this.set({ crouch: 0.15, lid: 0.9, bend: -0.3, smile: 0.2, heed: 0 });
    for (let i = 0; i < 9; i++) {
      const by = (i % 2 ? 1 : -1) * (1 - i / 11);
      yield this.hold(0.075, { headRoll: 0.42 * by, twist: -0.32 * by, tilt: 0.12 * by });
    }
    this.relax();
    yield 0.25;
  }

  *yawn() {
    yield this.hold(0.18, { headPitch: -0.32, ears: -0.7, squint: 0.6, heed: 0.2 });
    yield this.hold(0.95, { open: 1.15, round: 0.5, lid: 0.85, bend: -0.2, stretch: 0.05 });
    yield this.hold(0.25, { open: 0, round: 0, stretch: 0, headPitch: 0.06 });
    this.relax();
    yield 0.35;
  }

  *trick() {
    yield* this.hop(0.4, TAU);
  }

  *arrive(side) {
    this.place(side * (this.world.reach + OUTSIDE), 0, -side * 1.3);
    yield* this.walkTo(side * 0.4, { run: true });
  }

  *hello() {
    yield* this.hop(0.34);
    yield* this.greet();
    yield* this.life();
  }

  *leave(side) {
    this.set({ smile: 0.8, wag: 0.8 });
    yield this.go(side * (this.world.reach + OUTSIDE), { run: true });
    this.world.remove(this);
  }

  *greet() {
    this.stand = 0;
    this.set({ smile: 0.95, ears: 0.7, wag: 1, pupil: 1.12, open: 0.55 });
    yield* this.wave();
    yield this.hold(0.7, { ...HAPPY, open: 0, headRoll: 0.14, wag: 1 });
    this.relax();
    yield 0.25;
  }

  *wave() {
    yield this.hold(0.13, { crouch: 0.35, stretch: -0.06 });
    this.set({ crouch: 0, stretch: 0, headRoll: -0.14, swish: -0.5 });
    this.raise(true);
    yield 0.3;
    for (let i = 0; i < 6; i++) yield this.hold(0.17, { swish: i % 2 ? -1 : 1, headRoll: i % 2 ? -0.16 : -0.1 });
    yield this.hold(0.12, { swish: 0 });
    this.raise(false);
    this.relax('headRoll');
  }

  raise(up) {
    this.set({ hail: up ? 1 : 0, tilt: up ? 0.05 : 0 });
  }

  *pat(count = 1) {
    const love = min(6, 2 + count);
    this.stand = 0;
    this.set({ ...HAPPY, crouch: 0.22, stretch: -0.04, headPitch: -0.12 });
    this.set({ ears: -0.55, wag: 0.9, blush: 0.95, heed: 0 });
    this.hearts(love);
    for (let i = 0; i < 6; i++) {
      const side = i % 2 ? 1 : -1;
      if (i === 3) this.hearts(love);
      yield this.hold(0.36, { headRoll: 0.22 * side, headYaw: 0.14 * side, tilt: 0.05 * side, side: 0.035 * side });
    }
    yield this.hold(0.3, { headRoll: 0, headYaw: 0, tilt: 0, side: 0, crouch: 0, stretch: 0.05, ears: 0.5 });
    this.relax();
    yield 0.2;
  }

  *eat(snack, thanks) {
    yield* this.have(snack);
    yield* this.savor(thanks);
  }

  *feast(drops, thanks) {
    for (const drop of drops) {
      yield* this.have(drop());
      this.relax();
      yield 0.15;
    }
    yield* this.party(thanks);
  }

  *party(thanks) {
    this.stand = 0;
    this.set({ pupil: 1.2, open: 0.7, smile: 1, ears: 0.9, wag: 1 });
    this.world.bits.confetti(this);
    this.say(thanks, 3.4);
    yield* this.hop(0.62, TAU);
    yield* this.dance(8);
    yield* this.hop(0.3);
    this.relax();
    yield 0.2;
  }

  *dance(beats) {
    this.set({ smile: 1, wag: 1, heed: 0.3 });
    for (let i = 0; i < beats; i++) {
      const side = i % 2 ? 1 : -1;
      this.set(i % 4 > 1 ? HAPPY : { lid: 0, bend: 0, open: 0.4 });
      this.set({ armL: side > 0 ? 1 : 0.35, armR: side > 0 ? 0.35 : 1 });
      yield this.hold(0.13, { crouch: 0.42, tilt: 0.13 * side, side: 0.07 * side, headRoll: -0.2 * side, ears: -0.3 });
      this.kick('stretch', 1.1);
      yield this.hold(0.15, { crouch: 0, ears: 0.6 });
    }
    this.relax();
  }

  *play(ball) {
    const high = this.headAt(new Vector3()).y + this.skull.y;
    const pass = (side) => {
      const up = ball.speedTo(high + 0.55);
      const room = max(0, this.world.reach - 0.2 - side * ball.x);
      ball.hit(side * min(1.9, (room * GRAVITY) / (2 * up)), up);
    };
    this.watch = () => ball;
    this.set(EAGER);
    this.kick('stretch', 1.2);
    yield () => ball.touched;
    yield* this.header(ball, high, pass);
    yield* this.header(ball, high, pass);
    yield* this.header(ball, high, () => ball.hit(0, 8));
    yield* this.finale(ball);
  }

  *header(ball, high, send) {
    const side = sign(ball.x - this.x) || 1;
    const gap = max(this.constructor.girth, this.skull.front) + 0.38;
    const landing = () => side * (ball.x + ball.vx * ball.due(high)) - gap;
    const beside = () => [side * max(side * this.x, landing()), ball.z - 0.08];
    yield this.chase(beside, { run: true, face: side * 1.2, near: 0.12 });
    yield () => ball.due(high) < 0.2;
    yield this.hold(0.12, { lean: -0.14, crouch: 0.35, headPitch: -0.16 });
    const low = !ball.due(high);
    const { pose, wait } = low ? this.constructor.bow : NUDGE;
    this.set({ ...pose, headOut: 0.14, open: 0.1 });
    yield this.touching(ball, wait + 0.06);
    send(side);
    if (low) yield this.hold(0.11, { lean: pose.lean * 0.6, headPitch: pose.headPitch * 0.5, crouch: 0.2 });
    yield this.hold(0.16, { ...EAGER, tail: 0, lean: -0.06, crouch: 0, headPitch: -0.2, headOut: 0.05 });
    this.set({ lean: 0, headPitch: 0, headOut: 0 });
  }

  touching(ball, wait) {
    const late = this.time + wait;
    ball.on = null;
    return () => ball.on === this || this.time > late;
  }

  *finale(ball) {
    this.go(ball.x, { run: true, z: ball.z - this.clay.at('head')[2] - this.skull.z, face: 0 });
    yield () => ball.vy < 0;
    ball.on = null;
    yield () => ball.on === this || ball.rest;
    ball.hit(this.x > 0 ? -0.9 : 0.9, 5.2);
    this.kick('stretch', -2.6);
    yield this.hold(0.16, { ...HAPPY, crouch: 0.3 });
    ball.leave(1.5);
    this.watch = null;
    this.set({ crouch: 0 });
    yield* this.hop(0.42, TAU);
    yield this.hold(0.7, { ...HAPPY, wag: 1.1 });
    this.relax();
    yield 0.2;
  }
}
