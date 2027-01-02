// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { Mesh, PlaneGeometry, ShaderMaterial, Vector4 } from 'three';
import { PI, cos, max, sin } from '../math.js';

const BLOBS = 6;
const DARK = 0.3;

const vertexShader = /* glsl */ `
varying vec2 vAt;
void main() {
  vec4 at = modelMatrix * vec4(position, 1.0);
  vAt = at.xz;
  gl_Position = projectionMatrix * viewMatrix * at;
}`;

const fragmentShader = /* glsl */ `
precision highp float;
varying vec2 vAt;
uniform vec4 uBlob[${BLOBS}];
void main() {
  float clear = 1.0;
  for (int i = 0; i < ${BLOBS}; i++) {
    vec4 b = uBlob[i];
    if (b.w <= 0.0) continue;
    float d = length((vAt - b.xy) / vec2(b.z, b.z * 0.72)), w = fwidth(d);
    clear = min(clear, 1.0 - b.w * (1.0 - smoothstep(1.0 - w, 1.0 + w, d)));
  }
  float dark = 1.0 - clear;
  gl_FragColor = vec4(vec3(0.05, 0.03, 0.09) * dark, dark);
}`;

function petBlob({ bone, clay, heading, constructor }) {
  const { elements } = bone.hips.matrixWorld;
  const high = max(0, elements[13] - clay.at('hips')[1]);
  const size = constructor.shadow * 1.12 * (0.45 + 0.55 / (1 + high * 0.9));
  return [elements[12] + sin(heading) * 0.12, elements[14] + cos(heading) * 0.12, size, DARK];
}

const thingBlob = ({ x, y, z, lift }) => [x, z, 0.3 / (1 + max(0, y - lift) * 0.7), DARK];

export class Shade extends Mesh {
  constructor() {
    const uBlob = { value: Array.from({ length: BLOBS }, () => new Vector4()) };
    const look = { transparent: true, depthWrite: false, premultipliedAlpha: true };
    super(new PlaneGeometry(24, 8).rotateX(-PI / 2), new ShaderMaterial({ ...look, uniforms: { uBlob }, vertexShader, fragmentShader }));
    this.blobs = uBlob.value;
    this.renderOrder = -1;
    this.position.y = 0.002;
    this.frustumCulled = false;
  }

  cast({ pets, things }) {
    const list = [...pets.map(petBlob), ...things.filter(({ held }) => !held).map(thingBlob)];
    this.blobs.forEach((blob, i) => blob.set(...(list[i] ?? [0, 0, 1, 0])));
  }
}
