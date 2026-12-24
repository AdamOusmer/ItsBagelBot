// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { max } from '../math.js';

const SIT = { lean: -0.6, crouch: 0.4, headPitch: 0.36 };

function grab(pet, near) {
  for (const foot of pet.feet.filter(({ front }) => front)) {
    const under = () => {
      const [x, y, z] = near();
      return [x + foot.side * 0.19, max(0.1, y - 0.07), z + 0.03];
    };
    foot.hold(under, -0.9);
  }
}

function* bites(pet, snack, { headPitch }) {
  for (let bite = 1; bite <= 3; bite++) {
    pet.set({ cheekL: 0.2 * bite, cheekR: 0.2 * bite });
    for (let i = 0; i < 6; i++) {
      if (i % 3 === 2) pet.crumbs(snack, 2);
      yield pet.hold(0.06, i % 2 ? { open: 0, headPitch: headPitch + 0.05 } : { open: 0.4, headPitch: headPitch - 0.03 });
    }
    snack.bite(bite);
    pet.set({ lid: bite === 2 ? 1 : 0, bend: 1 });
  }
}

export function* nibble(pet, snack, sit = SIT) {
  let spot = null;
  const near = () => spot ?? pet.toBody(pet.lips(0.1, 0.14));
  yield* pet.sniffAt(1);
  grab(pet, near);
  yield* pet.pick(snack);
  yield pet.hold(0.42, { ...sit, ears: 0.4 });
  spot = near();
  snack.hold(() => pet.toWorld(spot));
  yield pet.hold(0.24, { pupil: 1.12, smile: 0.5 });
  yield* bites(pet, snack, sit);
  yield 0.1;
  snack.clear();
  pet.letGo();
  yield pet.hold(0.24, { open: 0, headPitch: 0.05, lean: 0, crouch: 0.2, cheekL: 0.8, cheekR: 0.8 });
}
