// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { cos, min, sign, sin } from '../math.js';
import { Body } from './body.js';

export const HAPPY = { lid: 1, bend: 1, smile: 0.95 };

const APPROACH = 0.95;
const FULL = 0.9;

export class Eater extends Body {
  static bow = { ahead: 0.95, wait: 0.26, pose: { crouch: 0.8, lean: 0.42, headPitch: 0.3 } };

  *have(snack) {
    yield* this.come(snack);
    snack.taken = true;
    yield* this.take(snack);
    yield* this.chew();
    yield* this.swallow();
  }

  *come(snack, gap = this.constructor.bow.ahead + 0.1) {
    const side = sign(this.x - snack.x) || 1;
    const turn = -side * APPROACH;
    this.watch = () => snack;
    this.set({ ears: 0.9, pupil: 1.2, wag: 1, open: 0.35, smile: 0.9 });
    yield () => snack.touched;
    this.kick('stretch', 1.4);
    yield 0.14;
    const x = snack.x + side * gap * sin(APPROACH);
    yield* this.walkTo(x, { run: true, z: snack.z - gap * cos(APPROACH), face: turn });
    this.stand = turn;
    yield () => snack.rest;
  }

  *take(snack) {
    yield* this.sniffAt();
    yield* this.flick(snack);
  }

  *sniffAt(times = 2) {
    const { pose, wait } = this.constructor.bow;
    yield this.hold(wait, { ...pose, open: 0, ears: 0.2, heed: 0, smile: 0.5 });
    for (let i = 0; i < times; i++) {
      yield this.hold(0.09, { headPitch: pose.headPitch + 0.1 });
      yield this.hold(0.09, { headPitch: pose.headPitch - 0.03 });
    }
  }

  *flick(snack, high = 0.9) {
    const { pose } = this.constructor.bow;
    yield this.hold(0.11, { crouch: min(1, pose.crouch + 0.12), headPitch: pose.headPitch + 0.14, squint: 0.35 });
    this.set({ lean: -0.1, crouch: 0, headPitch: -0.24, squint: 0 });
    this.kick('stretch', 1.4);
    yield* this.lob(snack, high);
  }

  *lob(snack, high) {
    snack.fly(() => this.lips(0.02, 0.02), high);
    this.set({ heed: 0.5, pupil: 1.24, open: 0.25, ears: 0.9 });
    yield () => snack.left < 0.28;
    this.set({ open: 1.2, gape: 0.9, headPitch: -0.42, crouch: 0.12, heed: 0 });
    yield () => !snack.flight;
    yield* this.snap(snack);
  }

  *snap(snack) {
    snack.vanish(() => this.lips(-0.1, 0.02));
    this.watch = null;
    this.set({ open: 0, gape: 0, round: 0, headPitch: 0.14, crouch: 0.3, lean: 0 });
    this.set({ squint: 0.5, heed: 0, cheekL: FULL, cheekR: FULL, pupil: 1, ears: -0.2 });
    this.kick('stretch', -1.6);
    this.stand *= 0.45;
    yield 0.05;
    this.crumbs(snack, 9);
    yield 0.16;
  }

  *pick(snack, { size = 0.66, ahead = 0.1, down = 0.12 } = {}) {
    yield this.hold(0.13, { open: 0.7 });
    snack.hold(() => this.lips(ahead, down), size);
    this.watch = null;
    yield this.hold(0.1, { open: 0.12, heed: 0, pupil: 1 });
    this.stand *= 0.45;
  }

  *chew(times = 5) {
    this.set({ ...HAPPY, lean: 0, crouch: 0, squint: 0, smile: 0.6, ears: 0.1, wag: 0.9 });
    for (let i = 0; i < times; i++) {
      const left = i % 2 === 1;
      const full = left ? { cheekL: 1, cheekR: 0.2 } : { cheekL: 0.2, cheekR: 1 };
      yield this.hold(0.1, { ...full, headRoll: left ? 0.08 : -0.08, headPitch: -0.04, open: 0.14 });
      this.kick('stretch', -0.5);
      yield this.hold(0.11, { headPitch: 0.06, open: 0 });
    }
  }

  *swallow() {
    this.set({ cheekL: 0, cheekR: 0, headRoll: 0, headYaw: 0, headPitch: -0.2 });
    yield this.hold(0.16, { lid: 0, bend: 0, pupil: 1.12, smile: 0.3, stretch: 0.05, open: 0 });
    this.expression.gulp(0.45, 0.075);
    yield this.hold(0.42, { headPitch: 0.1, lid: 1, bend: -0.4, stretch: -0.04 });
  }

  *savor(thanks) {
    this.stand = 0;
    this.set({ lid: 0, bend: 0, pupil: 1.2, smile: 0.9, yum: 1 });
    yield this.hold(0.5, { headRoll: 0.16, headPitch: -0.04, stretch: 0 });
    this.say(thanks);
    this.hearts(4);
    this.set({ ...HAPPY, yum: 0, headRoll: 0, headPitch: 0, wag: 1.1, blush: 0.95, ears: 0.6 });
    yield* this.hop(0.24);
    this.set(HAPPY);
    for (let i = 0; i < 4; i++) {
      const side = i % 2 ? 1 : -1;
      yield this.hold(0.17, { tilt: 0.09 * side, headRoll: -0.12 * side, side: 0.04 * side });
    }
    this.relax();
    yield 0.2;
  }

  crumbs({ look }, count = 3) {
    this.world.bits.crumbs(this.lips(0.06), look.crumbs, count);
  }

  hearts(count) {
    this.world.bits.hearts(this.top(), count);
  }

  say(text, seconds) {
    if (text) this.world.say(this, text, seconds);
  }
}
