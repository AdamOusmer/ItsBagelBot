// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { gzipSync } from 'node:zlib';
import { LISTS, indexType } from '../src/pack.js';
import { abs, max, round } from '../src/math.js';

function tintOf({ aMark, aTint }, layer) {
  const at = aMark.array.indexOf(layer) * 4;
  return Array.from(aTint.array.slice(at, at + 4), (v) => Number(v.toFixed(4)));
}

function describe(name, { attributes, index, userData }) {
  return {
    name,
    count: attributes.position.count,
    faces: index.count,
    big: attributes.position.array.reduce((most, v) => max(most, abs(v)), 0),
    tints: userData.layers.map((_, layer) => tintOf(attributes, layer)),
    layers: userData.layers,
    lists: LISTS.map((list) => list.name).filter((list) => attributes[list])
  };
}

function payload({ lists, count, big }, { attributes, index }) {
  const shrunk = LISTS.filter(({ name }) => lists.includes(name)).map(({ name, Type, most }) => {
    const unit = name === 'position' ? most / big : most;
    return Type.from(attributes[name].array, (v) => round(v * unit));
  });
  return [...shrunk, indexType(count).from(index.array)];
}

const bytesOf = ({ buffer, byteOffset, byteLength }) => new Uint8Array(buffer, byteOffset, byteLength);

export function writePack(shapes) {
  const heads = Object.entries(shapes).map(([name, geometry]) => describe(name, geometry));
  const text = new TextEncoder().encode(JSON.stringify(heads));
  const lists = heads.flatMap((head) => payload(head, shapes[head.name]));
  return gzipSync(Buffer.concat([Uint32Array.of(text.length), text, ...lists].map(bytesOf)), { level: 9 });
}
