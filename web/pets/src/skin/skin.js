// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { BackSide, Color, Euler, Matrix4, Quaternion, ShaderMaterial, Vector2, Vector3, Vector4 } from 'three';
import { COATS, PATCHES, drawn, plain, vertex } from './shaders.js';

const INK = '#2b1a22';
const LINE = 0.02;

const euler = new Euler();
const quaternion = new Quaternion();
const color = new Color();

const many = (count, make) => Array.from({ length: count }, make);
const vector3 = () => new Vector3();
const vector4 = () => new Vector4(0, 0, 0, 0);

function uniforms() {
  const start = {
    uLine: 0,
    uCount: 0,
    uPatch: many(PATCHES * 5, vector4),
    uTop: new Color(),
    uCoat: many(COATS, vector4),
    uToast: 0,
    uEyeAt: many(2, vector3),
    uEyeU: many(2, vector3),
    uEyeV: many(2, vector3),
    uEyeN: many(2, vector3),
    uEyeSize: new Vector2(),
    uIris: new Color(),
    uLid: many(2, vector4),
    uGaze: many(2, () => new Vector2()),
    uPupil: 1,
    uDizzy: 0,
    uInk: new Color(INK),
    uMouthAt: new Vector3(),
    uMouthU: new Vector3(1, 0, 0),
    uMouthV: new Vector3(0, 1, 0),
    uMouthN: new Vector3(0, 0, 1),
    uMouth: vector4(),
    uMouthMore: new Vector3(),
    uMouthDeep: 0.1,
    uMouthWrap: 0.5,
    uJaw: vector4(),
    uYum: 0,
    uCheek: new Vector4(9, 9, 9, 0.1),
    uCheekColor: new Color(),
    uBlush: 0,
    uFull: new Vector2(),
    uLump: vector4(),
    uLumpTo: new Vector3(),
    uSkull: new Matrix4().multiplyScalar(0)
  };
  return Object.fromEntries(Object.entries(start).map(([name, value]) => [name, { value }]));
}

export const skin = () => new ShaderMaterial({ vertexShader: vertex, fragmentShader: drawn, uniforms: uniforms() });

export const flatSkin = () => new ShaderMaterial({ vertexShader: vertex, fragmentShader: plain, uniforms: { uLine: { value: 0 } } });

export function outline({ vertexShader, fragmentShader, uniforms: shared }, width = LINE) {
  const line = new ShaderMaterial({ vertexShader, fragmentShader, side: BackSide });
  line.uniforms = { ...shared, uLine: { value: width } };
  return line;
}

function putMark(patch, { at, r, fur, turn, both, spots, color: paint }, layer) {
  const [spot, size, tilt, tint, more] = patch;
  quaternion.identity();
  if (turn) quaternion.setFromEuler(euler.set(...turn)).invert();
  color.set(paint);
  spot.set(...at, fur ? fur[0] + fur[1] : 0);
  size.set(...r.map((v) => 1 / v), Number(both));
  tilt.set(...quaternion.toArray());
  tint.set(color.r, color.g, color.b, 1);
  more.set(spots?.scale ?? 0, spots?.size ?? 0, spots?.seed ?? 0, layer);
}

export function applyPaint({ uniforms: u }, { layers, paints }, names) {
  if (paints.length > PATCHES) throw new Error(`${paints.length} paint marks, the skin holds ${PATCHES}`);
  u.uTop.value.set(layers[0].color);
  u.uCount.value = paints.length;
  paints.forEach((mark, i) => putMark(u.uPatch.value.slice(i * 5, i * 5 + 5), mark, names.indexOf(mark.on)));
}

export function applyFace({ uniforms: u }, { eyes, cheeks }, seats) {
  seats.eyes.forEach(({ at, u: across, v: up, n: out }, i) => {
    u.uEyeAt.value[i].fromArray(at);
    u.uEyeU.value[i].copy(across);
    u.uEyeV.value[i].copy(up);
    u.uEyeN.value[i].copy(out);
  });
  u.uEyeSize.value.set(...eyes.size);
  u.uIris.value.set(eyes.iris);
  u.uCheek.value.set(...seats.cheek, cheeks.size);
  u.uCheekColor.value.set(cheeks.color ?? '#ff8a8a');
  if (seats.lips) applyLips(u, seats.lips);
}

function applyLips(u, { at, u: across, v: up, n: out, wrap, hinge }) {
  u.uMouthAt.value.fromArray(at);
  u.uMouthU.value.copy(across);
  u.uMouthV.value.copy(up);
  u.uMouthN.value.copy(out);
  u.uMouthWrap.value = wrap;
  u.uJaw.value.set(...hinge, 0, 0);
}
