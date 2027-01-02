// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { writeFileSync } from 'node:fs';
import { lipsOn } from '../src/body/face.js';
import { sculpt } from '../src/body/model.js';
import { clamp } from '../src/math.js';
import { SPECIES } from '../src/species/index.js';
import { PROPS } from '../src/world/props.js';
import { bake } from './bake.js';
import { writePack } from './pack.js';

const OUT = new URL('../../../overlays/assets/pets/', import.meta.url);
const CELL = 0.045;

function lipsDetail(clay, face) {
  const { width } = face.mouth;
  return { at: lipsOn(clay, face).at, r: width * 1.35 + 0.02, edge: clamp(width * 0.17, 0.014, 0.026) };
}

function bakePet(Kind) {
  const clay = sculpt(Kind);
  return bake(clay, { cell: CELL, fine: Kind.face.mouth && lipsDetail(clay, Kind.face) });
}

const bakeProp = ({ cell, sculpt: shape }) => bake(shape(), { cell, ground: false, calm: 0.05 });

function shapesOf(name) {
  if (name !== 'props') return { [name]: bakePet(SPECIES[name]) };
  return Object.fromEntries(Object.entries(PROPS).map(([prop, look]) => [prop, bakeProp(look)]));
}

const asked = process.argv.slice(2);
for (const name of asked.length ? asked : [...Object.keys(SPECIES), 'props']) {
  writeFileSync(new URL(`${name}.pet`, OUT), writePack(shapesOf(name)));
}
