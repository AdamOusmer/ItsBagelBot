// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { TAU, between, clamp, floor, lerp, max, min, random, sin, smooth } from '../math.js';

class Blink {
  next = between(0.5, 3);
  age = 1;

  step(dt) {
    this.next -= dt;
    this.age += dt;
    if (this.next < 0) {
      this.age = 0;
      this.next = random() < 0.18 ? 0.28 : between(1.8, 5);
    }
    return this.age < 0.07 ? smooth(0, 0.07, this.age) : 1 - smooth(0.09, 0.2, this.age);
  }
}

class Twitch {
  next = between(1, 4);
  age = 1;
  side = 1;

  step(dt) {
    this.next -= dt;
    this.age += dt / 0.35;
    if (this.next >= 0) return;
    this.next = between(2, 6);
    this.age = 0;
    this.side = random() < 0.5 ? 1 : -1;
  }

  of(side) {
    if (this.age >= 1 || side !== this.side) return 0;
    return sin(this.age * TAU * 1.5) * 0.3 * (1 - this.age) * side;
  }
}

class Gulp {
  constructor(way, time, size) {
    this.way = way;
    this.time = time;
    this.size = size;
    this.t = 0;
  }

  step(dt, { uLump, uLumpTo }) {
    this.t += dt / this.time;
    const at = clamp(this.t) * (this.way.length - 1);
    const i = min(this.way.length - 2, floor(at));
    const [from, to] = [this.way[i], this.way[i + 1]];
    const size = this.size * smooth(0, 0.18, this.t) * (1 - smooth(0.8, 1.25, this.t));
    uLump.value.set(...from.map((v, k) => lerp(v, to[k], at - i)), size);
    uLumpTo.value.set(...from.map((v, k) => to[k] - v)).normalize();
    return this.t <= 1.25;
  }
}

export class Expression {
  constructor(pet) {
    this.pet = pet;
    this.uniforms = pet.mesh.material.uniforms;
    this.blink = new Blink();
    this.twitch = new Twitch();
    this.lump = null;
  }

  gulp(time, size) {
    this.lump = new Gulp(this.pet.throat, time, size);
  }

  step(dt) {
    this.eyes(this.blink.step(dt));
    if (this.pet.face.mouth) this.mouth();
    this.cheeks();
    this.shadow();
    this.twitch.step(dt);
    if (this.lump && !this.lump.step(dt, this.uniforms)) {
      this.lump = null;
      this.uniforms.uLump.value.w = 0;
    }
  }

  eyes(shut) {
    const { now, gaze, time } = this.pet;
    const { uLid, uGaze, uPupil, uDizzy } = this.uniforms;
    const lid = clamp(max(now.lid, shut * (1 - clamp(now.pupil - 1.2))));
    [1, -1].forEach((side, i) => {
      uLid.value[i].set(lid, clamp(now.squint), clamp(now.bend, -1, 1), now.angry * side);
      uGaze.value[i].set(gaze.x - 1.1 * now.cross * side, gaze.y);
    });
    uPupil.value = clamp(now.pupil, 0.25, 1.24);
    uDizzy.value = now.dizzy > 0.4 ? 1 + ((time * 1.6) % 1) : 0;
  }

  mouth() {
    const { now, face, seats } = this.pet;
    const { uMouth, uMouthMore, uMouthDeep, uJaw, uYum } = this.uniforms;
    const { width, jaw, cat = 0, teeth = 0, toothed = 3 } = face.mouth;
    const open = clamp(now.open, 0, 1.4);
    const wide = width * (1 + 0.12 * now.smile - 0.32 * now.round) * (1 + 0.18 * now.gape);
    uMouth.value.set(wide, now.smile, open, cat * (1 - clamp(now.open * 1.6)));
    uMouthMore.value.set(now.round, teeth, toothed);
    uMouthDeep.value = seats.lips.deep * (1 + 0.9 * now.gape);
    uJaw.value.w = open * jaw * (1 + 0.35 * now.gape);
    uYum.value = clamp(now.yum, 0, 1.2);
  }

  cheeks() {
    const { now } = this.pet;
    this.uniforms.uBlush.value = clamp(now.blush);
    this.uniforms.uFull.value.set(max(0, now.cheekL), max(0, now.cheekR));
  }

  shadow() {
    const { bone, skull } = this.pet;
    if (bone.chest) this.uniforms.uSkull.value.multiplyMatrices(bone.head.matrixWorld, skull.box).invert();
  }
}
