// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { expect, test } from 'bun:test';
import { readdirSync } from 'node:fs';
import { Color, Vector3 } from 'three';
import { sculpt } from '../src/body/model.js';
import { SPECIES } from '../src/species/index.js';
import { PROPS } from '../src/world/props.js';
import { pack } from './packs';

const NEAR = 0.012;
const SAMPLES = 400;
const table = Bun.file(new URL('../../../internal/domain/overlays/testdata/widget-settings.json', import.meta.url));
const menu = Bun.file(new URL('../../../overlays/pet-menu.json', import.meta.url));
const pictures = readdirSync(new URL('../../../overlays/assets/pets/', import.meta.url));
const props = await pack('props');

function solid(clay) {
  return clay.layers.filter((layer) => layer.parts.length);
}

function away(clay, { attributes: { position, aMark } }) {
  const fields = solid(clay).map((layer) => clay.field(layer));
  const step = Math.max(1, Math.floor(position.count / SAMPLES));
  const spot = new Vector3();
  let off = 0;
  for (let i = 0; i < position.count; i += step) {
    spot.fromBufferAttribute(position, i);
    if (Math.abs(fields[aMark.getX(i)](spot.x, spot.y, spot.z)) > NEAR) off += step / position.count;
  }
  return off;
}

function matches(clay, geometry) {
  const layers = solid(clay);
  const { aMark, aTint } = geometry.attributes;
  const uneaten = [...new Set(aMark.array)];
  const tints = uneaten.map((layer) => new Color().fromBufferAttribute(aTint, aMark.array.indexOf(layer)).getHexString());
  expect(geometry.userData.layers).toEqual(layers.map((layer) => layer.name));
  expect(tints).toEqual(uneaten.map((layer) => new Color(layers[layer].color).getHexString()));
  expect(away(clay, geometry)).toBeLessThan(0.02);
}

async function choices(name) {
  const { kinds } = await table.json();
  return kinds.pet.fields.find(({ key }) => key === name).options;
}

test('every animal a streamer can pick has a species', async () => {
  const animals = await choices('animal');
  expect(Object.keys(SPECIES).sort()).toEqual(animals.sort());
});

test('every animal, act and snack has its pictures', async () => {
  const colors = await choices('color');
  const { touch, acts, snacks } = await menu.json();
  const pets = Object.keys(SPECIES).flatMap((animal) => colors.map((color) => `${animal}-${color}`));
  const played = [touch, ...acts, ...snacks].map(({ id }) => `act-${id}`);
  const missing = [...pets, ...played].filter((name) => !pictures.includes(`${name}.webp`));
  expect(missing).toEqual([]);
});

test.each(Object.keys(SPECIES))('%s is baked from its current shape', async (animal) => {
  const clay = sculpt(SPECIES[animal]);
  const geometry = (await pack(animal)).get(animal);
  matches(clay, geometry);
  expect(Math.max(...geometry.attributes.skinIndex.array)).toBeLessThan(clay.bones.length);
});

test.each(Object.keys(PROPS))('the %s is baked from its current shape', (name) => {
  matches(PROPS[name].sculpt(), props.get(name));
});
