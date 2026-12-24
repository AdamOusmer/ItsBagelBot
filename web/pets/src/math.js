// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export const { PI, abs, atan2, ceil, cos, exp, floor, hypot, max, min, random, round, sign, sin, sqrt } = Math;

export const TAU = PI * 2;
export const GRAVITY = 15;

export const clamp = (value, low = 0, high = 1) => min(high, max(low, value));
export const lerp = (from, to, t) => from + (to - from) * t;
export const ease = (from, to, rate, dt) => from + (to - from) * (1 - exp(-rate * dt));
export const fract = (value) => value - floor(value);
export const wrap = (angle) => atan2(sin(angle), cos(angle));
export const pick = (list) => list[floor(random() * list.length)];
export const jitter = (size) => (random() - 0.5) * 2 * size;
export const between = (low, high) => low + random() * (high - low);

export function smooth(from, to, value) {
  const t = clamp((value - from) / (to - from));
  return t * t * (3 - 2 * t);
}

export function drift(time, seed) {
  return (sin(time * 1.1 + seed * 7.3) + sin(time * 1.93 + seed * 3.1) * 0.6 + sin(time * 0.47 + seed * 5.7)) / 2.6;
}

export class Follow {
  constructor(speed, bounce, value = 0) {
    const turns = TAU * speed;
    this.pull = turns * turns;
    this.drag = 2 * (1 - bounce) * turns;
    this.value = value;
    this.velocity = 0;
  }

  step(target, dt) {
    const push = (target - this.value) * this.pull * dt;
    this.velocity = (this.velocity + push) / (1 + this.drag * dt + this.pull * dt * dt);
    this.value += this.velocity * dt;
    return this.value;
  }

  kick(velocity) {
    this.velocity += velocity;
  }
}
