// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { Scene } from 'three';
import { ceil, max } from '../math.js';
import { Bits } from './bits.js';
import { Shelf } from './shelf.js';
import { Ball, Snack } from './things.js';

const STEP = 0.0125;

export class World {
  constructor(shapes) {
    this.scene = new Scene();
    this.shelf = new Shelf(shapes);
    this.bits = new Bits(this.scene, shapes);
    this.reach = 4;
    this.clock = 0;
    this.pets = [];
    this.things = [];
    this.timers = [];
    this.bubble = null;
  }

  add(pet) {
    this.pets.push(pet);
    return pet;
  }

  remove(pet) {
    this.pets = this.pets.filter((one) => one !== pet);
    if (this.bubble?.pet === pet) this.bubble = null;
    pet.dispose();
  }

  snack(kind, spot) {
    return this.drop(new Snack(this, kind, spot));
  }

  ball(spot) {
    return this.drop(new Ball(this, spot));
  }

  drop(thing) {
    this.things.push(thing);
    return thing;
  }

  clear(thing) {
    this.things = this.things.filter((one) => one !== thing);
    this.scene.remove(thing.node);
  }

  interest() {
    return this.things.at(-1);
  }

  say(pet, text, seconds = 2.6) {
    const bubble = { pet, text, leaving: false };
    this.bubble = bubble;
    this.after(seconds, () => {
      bubble.leaving = true;
      this.after(0.25, () => this.hush(bubble));
    });
  }

  hush(bubble) {
    if (this.bubble === bubble) this.bubble = null;
  }

  after(seconds, done) {
    this.timers.push({ at: this.clock + seconds, done });
  }

  tick(dt) {
    const steps = max(1, ceil(dt / STEP));
    for (let i = 0; i < steps; i++) this.step(dt / steps);
  }

  step(dt) {
    this.clock += dt;
    this.ring();
    for (const pet of [...this.pets]) pet.tick(dt);
    for (const thing of [...this.things]) thing.tick(dt);
    this.bits.tick(dt);
  }

  ring() {
    const due = this.timers.filter(({ at }) => at <= this.clock);
    if (!due.length) return;
    this.timers = this.timers.filter(({ at }) => at > this.clock);
    for (const { done } of due) done();
  }
}
