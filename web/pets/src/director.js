// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { clamp } from './math.js';

const BALL_FAR = 1.1;
const SNACK_FAR = 1.5;
const FEAST = ['pizza', 'cupcake', 'cookie'];

const ACTS = {
  pat: ({ pet }, { count }) => pet.pat(count),
  ball: (director) => director.pet.play(director.world.ball({ x: director.spot(BALL_FAR) })),
  trick: ({ pet }) => pet.trick(),
  snack: (director, { snack, by }) => director.serve(snack, by)
};

export class Director {
  constructor(world, { lively, instant }) {
    this.world = world;
    this.lively = lively;
    this.instant = instant;
    this.pet = null;
    this.now = null;
    this.busy = true;
    this.fresh = false;
    this.gifts = [];
    this.clicks = new Map();
  }

  enter(pet) {
    const old = this.pet;
    const side = old && old.x < 0 ? 1 : -1;
    if (this.now?.bits) this.gifts.unshift(this.now);
    this.now = null;
    this.sweep();
    if (old) this.dismiss(old, -side);
    this.pet = this.world.add(pet);
    this.fresh = true;
    pet.free = () => this.next();
    if (!this.lively) return this.next();
    this.busy = true;
    pet.run(pet.arrive(side));
  }

  dismiss(old, side) {
    old.free = () => {};
    if (this.lively) old.run(old.leave(side));
    else this.world.remove(old);
  }

  sweep() {
    for (const thing of [...this.world.things]) thing.clear();
  }

  ask(act) {
    const job = { count: 1, ...act };
    if (this.instant) this.replace(job);
    else this.queue(job);
    if (!this.busy) this.next();
  }

  replace(job) {
    this.clicks.clear();
    this.clicks.set(job.act, job);
    if (!this.now) return;
    this.sweep();
    this.busy = false;
  }

  queue(job) {
    if (job.bits) {
      this.gifts.push(job);
      return;
    }
    const waiting = this.clicks.get(job.act);
    if (waiting) waiting.count += job.count;
    else this.clicks.set(job.act, job);
  }

  next() {
    const last = this.now;
    this.now = null;
    this.busy = true;
    last?.done?.();
    const job = this.gifts.shift() ?? this.clicked();
    if (job) this.play(job);
    else this.rest();
  }

  clicked() {
    const [job] = this.clicks.values();
    if (job) this.clicks.delete(job.act);
    return job;
  }

  play(job) {
    this.now = job;
    this.fresh = false;
    this.pet.run(ACTS[job.act](this, job));
    job.started?.();
  }

  rest() {
    const { pet, fresh } = this;
    this.busy = false;
    this.fresh = false;
    if (this.lively) pet.run(fresh ? pet.hello() : pet.life());
  }

  serve(snack, by) {
    const thanks = by && `${by}!`;
    const drop = (kind) => () => this.world.snack(kind, { x: this.spot(SNACK_FAR), z: 0.25, by });
    if (snack === 'feast') return this.pet.feast(FEAST.map(drop), thanks);
    return this.pet.eat(drop(snack)(), thanks);
  }

  spot(far) {
    const { pet, world } = this;
    return clamp(pet.x + (pet.x > 0 ? -far : far), -world.reach, world.reach);
  }
}
