// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { TAU, abs, clamp, cos, ease, hypot, min, sin, sqrt } from '../math.js';
import { Pet } from './pet.js';

const STOP = { near: 0.08, slow: 0.4, most: 0.5 };

export class Swimmer extends Pet {
  static swim = { cruise: 1.15, dash: 2.8, push: 3.4, turn: 5.5, high: 0.42, bob: 0.07, beat: 1.1, sway: 0.16 };
  static bow = { ...Pet.bow, ahead: 0.85, pose: { crouch: 0.55, lean: 0.5, headPitch: 0 } };
  static shadow = 0.55;

  stand = 0.35;
  beat = 0;
  effort = 0;
  paddle = 0;

  get legs() {
    return this.constructor.swim.high + 0.02;
  }

  move(dt) {
    const { swim } = this.constructor;
    const face = this.steer(swim.push * dt, STOP);
    this.glide(dt);
    this.veer(face, swim.turn, dt, 6);
    this.pace = hypot(this.vx, this.vz);
    this.swayAlong(dt, swim);
  }

  speedTo(left, off) {
    const { cruise, dash, push } = this.constructor.swim;
    const most = min(this.goal.run ? dash : cruise, sqrt(1.5 * push * left) + 0.09);
    return most * clamp(1.3 - off, 0.06, 1) * (1 + 0.14 * sin(this.beat * 2));
  }

  swayAlong(dt, { dash, beat, high, bob, sway }) {
    const strain = clamp(this.pace / dash + (this.air ? 0.5 : 0)) + min(0.35, abs(this.spin) * 0.08);
    this.effort = ease(this.effort, strain, 6, dt);
    this.beat += dt * TAU * beat * (1 + 2 * this.effort);
    this.paddle += dt * (3.2 + 5 * this.effort);
    const wave = sin(this.time * 1.7) * bob + sin(this.time * 0.9 + 2) * bob * 0.4;
    const nose = 0.05 * this.effort - this.rise * 0.09 - cos(this.time * 1.7) * 0.03;
    this.floor = high + wave * (1 - this.now.crouch);
    this.flow(dt, {
      roll: [clamp(-this.spin * 0.07, -0.3, 0.3), 8],
      pitch: [clamp(nose, -0.5, 0.5), 9],
      twist: [sin(this.beat + 0.9) * sway * (0.25 + 0.75 * this.effort), 30]
    });
  }

  landed(speed) {
    this.kick('stretch', -min(3, speed * 0.6));
  }

  lead({ name }) {
    if (name.startsWith('tail')) return this.beating();
    if (name.startsWith('fin')) return this.paddling(name.endsWith('L') ? 1 : -1);
    return null;
  }

  beating() {
    const { now, effort, beat } = this;
    const { sway } = this.constructor.swim;
    return (i) => [now.tail * 0.24, sin(beat - (i + 1) * 0.75) * (sway + (0.26 + 0.07 * i) * (0.25 + effort)), 0];
  }

  paddling(side) {
    const { now, effort, paddle } = this;
    const up = side > 0 ? now.armL : now.armR;
    const hail = side > 0 ? 0 : now.hail;
    const lift = 0.12 + up * 1.35 + hail * (0.42 + 0.3 * now.swish);
    const stroke = (1 - hail) * (0.2 + 0.1 * effort);
    return (i) => [0, -side * 0.45 * hail, side * (lift + sin(paddle - i * 0.6) * stroke)];
  }
}
