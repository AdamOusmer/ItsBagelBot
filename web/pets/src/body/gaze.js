// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { Vector3 } from 'three';
import { atan2, between, clamp, ease, jitter, max, sqrt, wrap } from '../math.js';

const AHEAD = { yaw: 0, pitch: 0 };

const head = new Vector3();

export class Gaze {
  constructor(pet) {
    this.pet = pet;
    this.x = 0;
    this.y = 0;
    this.dx = 0;
    this.dy = 0;
    this.next = 1;
    this.yaw = 0;
    this.pitch = 0;
    this.twist = 0;
  }

  towards({ x, y, z }) {
    this.pet.headAt(head);
    const dx = x - head.x;
    const dz = z - head.z;
    return {
      yaw: clamp(wrap(atan2(dx, dz) - this.pet.heading), -1.5, 1.5),
      pitch: clamp(-atan2(y - head.y, max(0.6, sqrt(dx * dx + dz * dz))), -0.6, 0.6)
    };
  }

  wander(dt, busy) {
    this.next -= dt;
    if (this.next >= 0) return;
    this.next = between(0.5, 2.4);
    this.dx = jitter(busy ? 0.04 : 0.18);
    this.dy = jitter(busy ? 0.025 : 0.07);
  }

  step(dt) {
    const { now, twirl, watch, world } = this.pet;
    const target = watch ? watch() : world.interest();
    const { yaw, pitch } = target && !twirl ? this.towards(target) : AHEAD;
    this.wander(dt, !!target);
    const left = yaw - this.yaw - this.twist - now.headYaw - now.twist;
    const down = pitch - this.pitch - now.headPitch;
    this.x = ease(this.x, clamp(left * 0.55, -0.27, 0.27) + this.dx, 26, dt);
    this.y = ease(this.y, clamp(-down * 0.5, -0.2, 0.2) + this.dy, 26, dt);
    this.yaw = ease(this.yaw, clamp(yaw * 0.72, -0.95, 0.95) * now.heed, 7, dt);
    this.pitch = ease(this.pitch, pitch * 0.62 * now.heed, 7, dt);
    this.twist = ease(this.twist, clamp(yaw * 0.2, -0.25, 0.25) * now.heed, 4.5, dt);
  }
}
