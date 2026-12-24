// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { GRAVITY, abs, atan2, clamp, hypot, max, min, round, sqrt, wrap } from '../math.js';
import { Walker } from './walker.js';

const STOP = { near: 0.04, slow: 1, most: 0.45 };
const LANDED = 0.06;

export class Hopper extends Walker {
  static gait = {
    ...Walker.gait,
    turn: 8,
    hop: { long: 0.72, high: 0.2, pause: 0.13 },
    dash: { long: 1.25, high: 0.3, pause: 0.05 }
  };

  load = 0;
  pause = null;
  way = null;

  move(dt) {
    const face = this.leap(dt);
    this.glide(dt);
    this.veer(face, this.constructor.gait.turn, dt);
    this.stride(dt);
    this.swayAlong(dt);
  }

  leap(dt) {
    const { stand } = this;
    this.load = 0;
    if (!this.air) this.vx = this.vz = 0;
    if (!this.goal) return stand;
    const { dx, dz, left } = this.distance();
    const way = clamp(atan2(dx, dz), -1.32, 1.32);
    if (this.air) return this.way ?? way;
    if (this.reached(left, STOP)) {
      this.pause = 0;
      return stand;
    }
    this.way = way;
    this.gather({ dx, dz, left }, dt);
    return way;
  }

  gather({ dx, dz, left }, dt) {
    const { hop, dash } = this.constructor.gait;
    const { long, high, pause } = this.goal.run ? dash : hop;
    this.pause = (this.pause ?? pause) - dt;
    this.load = this.pause < 0.1 ? 1 : 0.3;
    if (this.pause > 0 || abs(wrap(this.way - this.heading)) >= 0.9) return;
    const step = left / max(1, round(left / long));
    const up = high * clamp(0.45 + (0.55 * step) / long, 0.4, 1.15);
    const time = 2 * sqrt((2 * up) / GRAVITY);
    this.jump(up);
    this.vx = (dx / left) * (step / time);
    this.vz = (dz / left) * (step / time);
    this.pause = pause;
  }

  landed(speed) {
    super.landed(speed);
    const { goal } = this;
    if (goal && hypot(goal.x - this.x, goal.z - this.z) < LANDED) {
      this.x = goal.x;
      this.z = goal.z;
    }
    this.vx = this.vz = 0;
  }

  swayAlong(dt) {
    const drive = min(1, hypot(this.vx, this.vz));
    this.flow(dt, {
      roll: [0, 12],
      side: [0, 12],
      twist: [0, 12],
      bob: [-0.075 * this.load, 26],
      stretch: [-0.07 * this.load, 26],
      pitch: [clamp(-this.rise * 0.075, -0.24, 0.24) * drive, 16]
    });
  }
}
