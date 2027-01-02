// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { max } from '../math.js';
import { HAPPY } from './eater.js';

const LOW = 0.07;
const SIZE = 0.68;
const UNDER = 0.05;
const MOUTH = [0.1, 0.17];
const LAP = [0.16, 0.34];
const CHIN = [0.06, 0.1];

class Grip {
  constructor(pet, snack) {
    this.pet = pet;
    this.snack = snack;
    this.wide = 0.3;
    this.near = 0.2;
    this.paws = pet.feet.filter(({ front }) => front);
    this.spot = () => pet.toBody(snack);
    for (const paw of this.paws) paw.hold(() => this.beside(paw), -0.55, -paw.side * 0.9);
  }

  beside({ side }) {
    const [x, y, z] = this.spot();
    return [x + side * this.wide, max(LOW, y - UNDER + side * 0.045 * this.pet.now.swish), z - this.near];
  }

  between() {
    const [left, right] = this.paws.map(({ bone }) => bone.position);
    const [x, y, z] = this.pet.toBody(left.clone().add(right).multiplyScalar(0.5));
    return this.pet.toWorld([x, y + UNDER, z + this.near]);
  }

  lift() {
    this.wide = this.snack.look.grip;
    this.near = 0.05;
    this.snack.hold(() => this.between(), SIZE);
    this.bring(LAP);
  }

  bring([ahead, down]) {
    this.spot = () => this.pet.toBody(this.pet.lips(ahead, down));
  }

  *finish() {
    const { pet, snack } = this;
    this.bring(MOUTH);
    yield pet.hold(0.14, { open: 1.1, gape: 0.6 });
    snack.vanish(() => pet.lips(-0.1, 0.04));
    this.wide = 0.13;
    this.bring(CHIN);
    yield 0.1;
    pet.crumbs(snack, 5);
    yield pet.hold(0.3, { open: 0, gape: 0, cheekL: 0.9, cheekR: 0.9 });
  }
}

function* gnaw(pet, snack, { times, time }) {
  const { headPitch } = pet.constructor.sit;
  for (let i = 0; i < times; i++) {
    yield pet.hold(time, { open: 0.45, headPitch: headPitch - 0.02 });
    yield pet.hold(time, { open: 0, headPitch: headPitch + 0.07 });
    if (i % 2) pet.crumbs(snack, 2);
  }
}

function* munch(pet, full) {
  pet.set({ ...HAPPY, smile: 0.5, headPitch: pet.constructor.sit.headPitch - 0.14 });
  for (let i = 0; i < 4; i++) {
    const side = i % 2 ? 1 : -1;
    const cheeks = side > 0 ? { cheekL: full, cheekR: full * 0.5 } : { cheekL: full * 0.5, cheekR: full };
    yield pet.hold(0.11, { ...cheeks, swish: side, headRoll: 0.05 * side, open: i % 2 ? 0 : 0.12 });
  }
  pet.set({ lid: 0, bend: 0, swish: 0, headRoll: 0 });
}

export function* nibble(pet, snack, bites) {
  yield* pet.sniffAt(1);
  const grip = new Grip(pet, snack);
  yield 0.24;
  grip.lift();
  pet.watch = null;
  pet.stand *= 0.45;
  yield pet.hold(0.4, { ...pet.constructor.sit, ears: 0.5, pupil: 1.2, smile: 0.6, open: 0, heed: 0 });
  for (let bite = 1; bite <= 2; bite++) {
    grip.bring(MOUTH);
    yield pet.hold(0.13, { open: 0.5 });
    yield* gnaw(pet, snack, bites);
    snack.bite(bite);
    grip.bring(LAP);
    yield* munch(pet, 0.3 * bite);
  }
  yield* grip.finish();
  pet.letGo();
  yield pet.hold(0.24, { open: 0, headPitch: 0.05, lean: 0, crouch: 0.2, cheekL: 0.8, cheekR: 0.8 });
}
