// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { modelOf } from './body/model.js';
import { Director } from './director.js';
import { openPack } from './pack.js';
import { SPECIES } from './species/index.js';
import { Stage } from './stage/stage.js';
import { World } from './world/world.js';

const COLORS = { own: '', pink: '#ff8fc0', mint: '#5fd0a8', blue: '#6fb4ff', purple: '#a98bff' };

class Show {
  constructor(shapes, { frame, load, ...manner }) {
    this.load = load;
    this.world = new World(shapes);
    this.stage = new Stage(frame, this.world);
    this.director = new Director(this.world, manner);
    this.models = new Map();
    this.color = 'own';
    this.wish = null;
    this.shown = null;
  }

  async dress({ animal, color, name }) {
    this.stage.name = name;
    this.color = color;
    this.wish = animal;
    const model = await this.model(animal);
    if (this.wish !== animal) return;
    if (this.shown !== animal) this.cast(animal, model);
    this.director.pet.dye(COLORS[this.color]);
  }

  model(animal) {
    if (!this.models.has(animal)) this.models.set(animal, this.hatch(animal));
    return this.models.get(animal);
  }

  async hatch(animal) {
    const shapes = await openPack(await this.load(animal));
    return modelOf(SPECIES[animal], shapes.get(animal));
  }

  cast(animal, model) {
    const pet = new SPECIES[animal](this.world, model);
    this.shown = animal;
    this.stage.pet = pet;
    this.director.enter(pet);
  }

  act(act) {
    this.director.ask(act);
  }

  play() {
    this.stage.play();
  }

  pause() {
    this.stage.pause();
  }
}

export async function openShow({ frame, load, lively, instant }) {
  const shapes = await openPack(await load('props'));
  return new Show(shapes, { frame, load, lively, instant });
}
