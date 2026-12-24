// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { Vector3 } from 'three';
import { clamp, cos, max, sin } from '../math.js';

const UP = new Vector3(0, 1, 0);
const AHEAD = new Vector3(0, 0, 1);

const vector = ([x, y, z]) => new Vector3(x, y, z);
const aim = (yaw, pitch) => [sin(yaw) * cos(pitch), sin(pitch), cos(yaw) * cos(pitch)];

function frame(normal, flat) {
  const n = vector(normal).lerp(AHEAD, flat).normalize();
  const v = UP.clone().addScaledVector(n, -UP.dot(n)).normalize();
  return { n, v, u: v.clone().cross(n) };
}

export function lipsOn(clay, { from, mouth }) {
  return clay.surface(mouth.from ?? from, aim(0, mouth.pitch));
}

function eyeOn(clay, { from, eyes }, side) {
  const [x, y, z] = eyes.from ?? from;
  const { at, normal } = clay.surface([x * side, y, z], aim(eyes.yaw * side, eyes.pitch));
  const { n, u, v } = frame(normal, eyes.flat ?? 0.7);
  const roll = (eyes.roll ?? 0) * side;
  return { at, n, u: u.applyAxisAngle(n, roll), v: v.applyAxisAngle(n, roll) };
}

function chin(clay, { from, mouth }, { at, n, v }) {
  let deep = 0.05;
  for (let down = 0.05; down < 1.5; down += 0.05) {
    const spot = clay.surface(mouth.from ?? from, aim(0, mouth.pitch - down));
    if (vector(spot.normal).dot(n) < 0.7) break;
    deep = max(deep, -vector(spot.at).sub(vector(at)).dot(v));
  }
  return deep;
}

function mouthOn(clay, face) {
  const { width, wrap, deep } = face.mouth;
  const { at, normal } = lipsOn(clay, face);
  const seat = { at, ...frame(normal, 0.7) };
  return {
    ...seat,
    wrap,
    hinge: [at[1] + 0.05, at[2] - 0.45],
    deep: clamp(chin(clay, face, seat) - 0.2 * width, 0.55 * deep, deep)
  };
}

export function seat(clay, face) {
  const { from, mouth, beak, cheeks } = face;
  const lips = mouth ? mouthOn(clay, face) : null;
  return {
    eyes: [eyeOn(clay, face, 1), eyeOn(clay, face, -1)],
    lips,
    mouth: lips?.at ?? beak,
    cheek: clay.surface(from, aim(cheeks.yaw, cheeks.pitch)).at
  };
}
