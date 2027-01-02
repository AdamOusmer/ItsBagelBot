// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { abs, ceil, hypot, max, min } from '../src/math.js';

const BLOCK = 5;
const CORNERS = [[0, 0, 0], [1, 0, 0], [0, 1, 0], [1, 1, 0], [0, 0, 1], [1, 0, 1], [0, 1, 1], [1, 1, 1]];
const EDGES = [[0, 1], [2, 3], [4, 5], [6, 7], [0, 2], [1, 3], [4, 6], [5, 7], [0, 4], [1, 5], [2, 6], [3, 7]];
const FACES = [
  { next: [1, 0, 0], ring: [[0, -1, -1], [0, 0, -1], [0, 0, 0], [0, -1, 0]] },
  { next: [0, 1, 0], ring: [[-1, 0, -1], [-1, 0, 0], [0, 0, 0], [0, 0, -1]] },
  { next: [0, 0, 1], ring: [[-1, -1, 0], [0, -1, 0], [0, 0, 0], [-1, 0, 0]] }
];

export const gap = (p, q) => hypot(p[0] - q[0], p[1] - q[1], p[2] - q[2]);

const moved = (p, q) => [p[0] + q[0], p[1] + q[1], p[2] + q[2]];

function* spots(low, high, step = 1) {
  for (let z = low[2]; z < high[2]; z += step) {
    for (let y = low[1]; y < high[1]; y += step) {
      for (let x = low[0]; x < high[0]; x += step) yield [x, y, z];
    }
  }
}

export function boxOf(parts) {
  const solid = parts.filter((part) => !part.cut);
  const side = (pickSide, way) => [0, 1, 2].map((axis) => pickSide(...solid.map((part) => part.at[axis] + way * part.reach)));
  return [side(min, -1), side(max, 1)];
}

function crossing(values) {
  const sum = [0, 0, 0];
  let count = 0;
  for (const [a, b] of EDGES) {
    if (values[a] < 0 === values[b] < 0) continue;
    const t = values[a] / (values[a] - values[b]);
    CORNERS[a].forEach((from, axis) => {
      sum[axis] += from + (CORNERS[b][axis] - from) * t;
    });
    count++;
  }
  return count && sum.map((v) => v / count);
}

export class Grid {
  constructor([low, high], cell) {
    const pad = cell * 2;
    this.cell = cell;
    this.from = low.map((v) => v - pad);
    this.size = low.map((v, axis) => ceil((high[axis] - v + pad * 2) / cell) + 1);
    this.values = new Float32Array(this.size[0] * this.size[1] * this.size[2]).fill(1);
  }

  index([x, y, z]) {
    return (z * this.size[1] + y) * this.size[0] + x;
  }

  place(spot) {
    return spot.map((v, axis) => this.from[axis] + v * this.cell);
  }

  inside(spot) {
    return this.values[this.index(spot)] < 0;
  }

  sample(field) {
    const far = BLOCK * this.cell * 1.75 + 0.03;
    for (const low of spots([0, 0, 0], this.size, BLOCK)) {
      const middle = field(...this.place(low.map((v) => v + BLOCK / 2)));
      const high = low.map((v, axis) => min(this.size[axis], v + BLOCK));
      const value = abs(middle) > far ? () => middle : (spot) => field(...this.place(spot));
      for (const spot of spots(low, high)) this.values[this.index(spot)] = value(spot);
    }
    return this;
  }

  mesh() {
    const points = [];
    const known = new Int32Array(this.values.length).fill(-1);
    for (const spot of spots([0, 0, 0], this.size.map((v) => v - 1))) {
      const shift = crossing(CORNERS.map((corner) => this.values[this.index(moved(spot, corner))]));
      if (!shift) continue;
      known[this.index(spot)] = points.length;
      points.push(this.place(moved(spot, shift)));
    }
    return { points, faces: this.faces(points, known) };
  }

  faces(points, known) {
    const faces = [];
    const add = (ring, flip) => {
      if (ring.some((i) => i < 0)) return;
      const [a, b, c, d] = ring;
      const short = gap(points[a], points[c]) <= gap(points[b], points[d]);
      const list = short ? [a, b, c, a, c, d] : [a, b, d, b, c, d];
      faces.push(...(flip ? list.reverse() : list));
    };
    for (const spot of spots([1, 1, 1], this.size.map((v) => v - 1))) {
      const inside = this.inside(spot);
      for (const { next, ring } of FACES) {
        if (inside !== this.inside(moved(spot, next))) add(ring.map((step) => known[this.index(moved(spot, step))]), !inside);
      }
    }
    return faces;
  }
}
