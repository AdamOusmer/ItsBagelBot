// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { Matrix4, Vector3 } from 'three';
import { Clay } from '../clay/clay.js';
import { floor } from '../math.js';
import { seat } from './face.js';
import { feelersOf, solidsOf } from './touch.js';

const TRIM = 0.04;

export function sculpt(Kind) {
  const clay = new Clay();
  for (const [name, parent, at] of Kind.bones) clay.bone(name, parent, at);
  Kind.body(clay);
  Kind.marks(clay);
  return clay;
}

function spanOf(values) {
  const sorted = values.sort((a, b) => a - b);
  const [low, high] = [TRIM, 1 - TRIM].map((share) => sorted[floor(share * (sorted.length - 1))]);
  return { half: (high - low) / 2, middle: (low + high) / 2, high };
}

function skullOf([hx, hy, hz], { position, aHead }) {
  const own = Array.from(aHead.array.keys()).filter((i) => aHead.array[i] > 0.5);
  const x = spanOf(own.map((i) => position.getX(i) - hx));
  const y = spanOf(own.map((i) => position.getY(i) - hy));
  const z = spanOf(own.map((i) => position.getZ(i) - hz));
  const half = [x.half, y.half, z.half];
  const box = new Matrix4().makeTranslation(0, y.middle, z.middle).scale(new Vector3(...half));
  return { y: y.middle, z: z.middle, half, front: hz + z.high, box };
}

export function modelOf(Kind, geometry) {
  const clay = sculpt(Kind);
  const solids = solidsOf(clay);
  return {
    clay,
    geometry,
    solids,
    face: Kind.face,
    seats: seat(clay, Kind.face),
    skull: skullOf(clay.at('head'), geometry.attributes),
    feelers: feelersOf(clay, geometry, solids)
  };
}
