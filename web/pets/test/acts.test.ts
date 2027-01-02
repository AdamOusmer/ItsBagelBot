// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { expect, test } from 'bun:test';
import { modelOf } from '../src/body/model.js';
import { Director } from '../src/director.js';
import { SPECIES } from '../src/species/index.js';
import { World } from '../src/world/world.js';
import { pack } from './packs';

const TICK = 1 / 30;
const LONGEST = 40;
const EDGE = 3;
const TIME_LIMIT_MS = 30_000;
const EATS_WITH_PAWS = ['bunny', 'cat', 'redpanda'];
const IN_PAWS = 0.34;
const SHORTEST_MEAL = 30;
const SLACK = 3;
const menu = await Bun.file(new URL('../../../overlays/pet-menu.json', import.meta.url)).json();
const snacks = menu.snacks.map(({ id }) => ({ act: 'snack', snack: id, by: 'Moonbeam' }));
const acts = [{ ...menu.touch.act, count: 12 }, ...menu.acts.map(({ act }) => act), ...snacks];
const props = await pack('props');

function sane(pet, world) {
  const numbers = Object.values(pet.bone).flatMap((bone) => bone.matrixWorld.elements);
  return numbers.every(Number.isFinite) && Math.abs(pet.x) < world.reach + EDGE;
}

function watch(world, pet, over) {
  for (let time = 0; time < LONGEST; time += TICK) {
    world.tick(TICK);
    if (!sane(pet, world)) return 'broken';
    if (over()) return 'over';
  }
  return 'stuck';
}

test.each(Object.keys(SPECIES))('%s finishes every act', async (animal) => {
  const model = modelOf(SPECIES[animal], (await pack(animal)).get(animal));
  const world = new World(props);
  const director = new Director(world, { lively: true, instant: false });
  const pet = new SPECIES[animal](world, model);
  director.enter(pet);
  const played = acts.map((act) => {
    let over = false;
    director.ask({ ...act, bits: 100, done: () => { over = true; } });
    return watch(world, pet, () => over);
  });
  expect(played).toEqual(acts.map(() => 'over'));
  expect(watch(world, pet, () => !world.things.length)).toBe('over');
}, TIME_LIMIT_MS);

function held(pet, snack) {
  return pet.feet.filter(({ front }) => front).every(({ bone }) => bone.position.distanceTo(snack.node.position) < IN_PAWS);
}

test.each(EATS_WITH_PAWS)('%s keeps both paws on its snack', async (animal) => {
  const model = modelOf(SPECIES[animal], (await pack(animal)).get(animal));
  const world = new World(props);
  const pet = world.add(new SPECIES[animal](world, model));
  let over = false;
  pet.free = () => { over = true; };
  for (const { snack: kind } of snacks.filter(({ snack }) => snack !== 'feast')) {
    const snack = world.snack(kind, { x: 1.5 });
    const seen = [];
    over = false;
    pet.run(pet.eat(snack, ''));
    watch(world, pet, () => {
      if (snack.held && snack.want > 0) seen.push(held(pet, snack));
      return over;
    });
    expect(seen.length).toBeGreaterThan(SHORTEST_MEAL);
    expect(seen.filter((both) => !both).length).toBeLessThan(SLACK);
  }
}, TIME_LIMIT_MS);
