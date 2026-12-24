// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { BufferAttribute, BufferGeometry } from 'three';

export const LISTS = [
  { name: 'position', size: 3, Type: Int16Array, most: 32767 },
  { name: 'normal', size: 3, Type: Int8Array, most: 127 },
  { name: 'aSoft', size: 3, Type: Int8Array, most: 127 },
  { name: 'aMark', size: 1, Type: Uint8Array, most: 1 },
  { name: 'aLine', size: 1, Type: Uint8Array, most: 255 },
  { name: 'aShade', size: 1, Type: Uint8Array, most: 255 },
  { name: 'aHead', size: 1, Type: Uint8Array, most: 255 },
  { name: 'skinIndex', size: 4, Type: Uint8Array, most: 1 },
  { name: 'skinWeight', size: 4, Type: Uint8Array, most: 255 }
];

export const indexType = (count) => (count > 65535 ? Uint32Array : Uint16Array);

class Reader {
  constructor(bytes) {
    this.bytes = bytes;
    this.at = 0;
  }

  take(Type, count) {
    const from = this.at;
    this.at += count * Type.BYTES_PER_ELEMENT;
    return new Type(this.bytes.slice(from, this.at));
  }

  text(length) {
    return new TextDecoder().decode(this.take(Uint8Array, length));
  }
}

function evenOut(weights) {
  for (let i = 0; i < weights.length; i += 4) {
    const total = weights[i] + weights[i + 1] + weights[i + 2] + weights[i + 3] || 1;
    for (let k = 0; k < 4; k++) weights[i + k] /= total;
  }
  return weights;
}

function widen({ name, most }, list, big) {
  if (name === 'skinIndex') return new Uint16Array(list);
  const unit = name === 'position' ? big / most : 1 / most;
  const out = Float32Array.from(list, (v) => v * unit);
  return name === 'skinWeight' ? evenOut(out) : out;
}

function tintsOf(marks, tints) {
  const out = new Float32Array(marks.length * 4);
  marks.forEach((mark, i) => out.set(tints[mark], i * 4));
  return out;
}

function readShape(reader, { lists, count, faces, big, tints, layers }) {
  const geometry = new BufferGeometry();
  for (const list of LISTS) {
    if (!lists.includes(list.name)) continue;
    const raw = reader.take(list.Type, count * list.size);
    geometry.setAttribute(list.name, new BufferAttribute(widen(list, raw, big), list.size));
  }
  geometry.setAttribute('aTint', new BufferAttribute(tintsOf(geometry.attributes.aMark.array, tints), 4));
  geometry.setIndex(new BufferAttribute(reader.take(indexType(count), faces), 1));
  geometry.userData.layers = layers;
  return geometry;
}

function readPack(bytes) {
  const reader = new Reader(bytes);
  const [length] = reader.take(Uint32Array, 1);
  const shapes = JSON.parse(reader.text(length));
  return new Map(shapes.map((shape) => [shape.name, readShape(reader, shape)]));
}

export async function openPack(response) {
  if (!response.ok) throw new Error(`${response.url} answered ${response.status}`);
  const stream = response.body.pipeThrough(new DecompressionStream('gzip'));
  return readPack(await new Response(stream).arrayBuffer());
}
