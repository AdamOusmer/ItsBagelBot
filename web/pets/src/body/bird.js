// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { Walker } from './walker.js';

export class Bird extends Walker {
  *take(snack) {
    const { stand } = this;
    let deep = 0;
    yield* this.sniffAt();
    yield* this.pick(snack, { size: 0.6, down: 0.02 });
    this.stand = stand * 1.05;
    snack.hold(() => this.lips(0.1 - 0.24 * deep, 0.01));
    this.set({ lean: -0.12, crouch: 0, headPitch: -0.8, open: 0.55 });
    yield this.hold(0.34, { lid: 0.9, bend: -0.2, armL: 0.35, armR: 0.35 });
    for (let i = 1; i <= 3; i++) {
      this.kick('stretch', 1.1);
      yield this.hold(0.1, { open: 1.1, headPitch: -0.98, armL: 0.6, armR: 0.6 });
      deep = i / 3;
      if (i === 3) snack.vanish(() => this.lips(-0.14, 0.01));
      yield this.hold(0.13, { open: 0.3, headPitch: -0.76, armL: 0.3, armR: 0.3 });
    }
    this.expression.gulp(0.6, 0.09);
    yield this.hold(0.25, { open: 0, headPitch: -0.5 });
    this.stand = stand * 0.4;
    this.relax('armL', 'armR');
    this.kick('stretch', -1.4);
    yield this.hold(0.3, { headPitch: 0.08, crouch: 0.25, lid: 1, bend: 1, smile: 1 });
  }

  *chew() {}

  *swallow() {}
}
