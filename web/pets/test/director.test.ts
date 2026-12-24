// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { beforeEach, expect, test } from 'bun:test';
import { Director } from '../src/director.js';

const gift = { act: 'snack', snack: 'cookie', bits: 50, by: 'Moonbeam' };
let log: string[];

function fakePet(name: string) {
  const story = (act: string) => (...told: unknown[]) => [name, act, ...told].join(' ');
  return {
    x: 0,
    free: () => {},
    run(told: string) { log.push(told); },
    arrive: () => `${name} arrives`,
    leave: () => `${name} leaves`,
    hello: story('greets'),
    life: story('idles'),
    pat: story('pat'),
    trick: story('trick'),
    play: story('play'),
    eat: (_: unknown, thanks = '') => `${name} eats ${thanks}`.trim()
  };
}

function fakeWorld() {
  return { reach: 4, things: [], add: (pet: unknown) => pet, remove() {}, snack: () => 'snack', ball: () => 'ball' };
}

function open(manner = {}) {
  return new Director(fakeWorld(), { lively: true, instant: false, ...manner });
}

function call(name: string) {
  return { started: () => log.push(`${name} started`), done: () => log.push(`${name} done`) };
}

beforeEach(() => { log = []; });

test('a pet arrives, greets once and then lives its life', () => {
  const pet = fakePet('rex');
  open().enter(pet);
  pet.free();
  pet.free();
  expect(log).toEqual(['rex arrives', 'rex greets', 'rex idles']);
});

test('acts wait for the pet and Bits snacks go first', () => {
  const pet = fakePet('rex');
  const director = open();
  director.ask({ act: 'pat', count: 3 });
  director.ask({ ...gift, ...call('gift') });
  director.enter(pet);
  director.ask({ act: 'pat', count: 2 });
  for (let i = 0; i < 3; i++) pet.free();
  expect(log).toEqual(['rex arrives', 'rex eats Moonbeam!', 'gift started', 'gift done', 'rex pat 5', 'rex idles']);
});

test('a new animal repeats the Bits snack its predecessor did not finish', () => {
  const [rex, cat] = [fakePet('rex'), fakePet('cat')];
  const director = open();
  director.ask(gift);
  director.enter(rex);
  rex.free();
  director.enter(cat);
  rex.free();
  cat.free();
  expect(log).toEqual(['rex arrives', 'rex eats Moonbeam!', 'rex leaves', 'cat arrives', 'cat eats Moonbeam!']);
});

test('a preview shows the last pressed act at once', () => {
  const pet = fakePet('rex');
  const director = open({ instant: true });
  director.enter(pet);
  director.ask({ act: 'pat' });
  director.ask({ act: 'trick' });
  pet.free();
  director.ask({ act: 'pat' });
  expect(log).toEqual(['rex arrives', 'rex trick', 'rex pat 1']);
});

test('with reduced motion the pet only moves for an act', () => {
  const pet = fakePet('rex');
  const director = open({ lively: false });
  director.enter(pet);
  director.ask({ act: 'trick' });
  pet.free();
  expect(log).toEqual(['rex trick']);
});
