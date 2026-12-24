// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { slope } from '../src/clay/fields.js';
import { clamp, hypot, max, min } from '../src/math.js';
import { gap } from './grid.js';

const MISS = 0.0022;
const AXES = [0, 1, 2];

const sum = (list) => list.reduce((total, v) => total + v, 0);
const turned = ([a, b, c]) => [b, c, a];

function facing([p, q, r]) {
  const u = q.map((v, k) => v - p[k]);
  const w = r.map((v, k) => v - p[k]);
  const n = [u[1] * w[2] - u[2] * w[1], u[2] * w[0] - u[0] * w[2], u[0] * w[1] - u[1] * w[0]];
  const long = hypot(...n) || 1;
  return n.map((v) => v / long);
}

function twoCuts([a, b, c], [ab, bc], points) {
  const rest = gap(points[a], points[bc]) < gap(points[ab], points[c]) ? [a, ab, bc, a, bc, c] : [a, ab, c, ab, bc, c];
  return [ab, b, bc, ...rest];
}

const CUTS = [
  (face) => face,
  ([a, b, c], [ab]) => [a, ab, c, ab, b, c],
  twoCuts,
  ([a, b, c], [ab, bc, ca]) => [a, ab, ca, ab, b, bc, ca, bc, c, ab, bc, ca]
];

const fits = [() => true, ([ab]) => ab >= 0, ([, , ca]) => ca < 0, () => true];

export class Sheet {
  constructor(field, { points, faces }, cell) {
    this.field = field;
    this.points = points;
    this.faces = faces;
    this.cell = cell;
  }

  toSkin(point) {
    const normal = slope(this.field, point);
    return { normal, point: this.along(point, normal) };
  }

  along(point, normal) {
    const step = clamp(this.field(...point) / max(0.4, normal[3]), -this.cell, this.cell);
    return point.map((v, k) => v - normal[k] * step);
  }

  middles() {
    const list = this.points.map(() => ({ count: 0, at: [0, 0, 0] }));
    for (let i = 0; i < this.faces.length; i++) {
      const next = i % 3 === 2 ? i - 2 : i + 1;
      const own = list[this.faces[i]];
      const other = this.points[this.faces[next]];
      for (const k of AXES) own.at[k] += other[k];
      own.count++;
    }
    return list.map(({ count, at }) => (count ? at.map((v) => v / count) : null));
  }

  spread(point, normal, middle) {
    if (!middle) return point;
    const way = AXES.map((k) => middle[k] - point[k]);
    const out = sum(AXES.map((k) => way[k] * normal[k]));
    return AXES.map((k) => point[k] + 0.6 * (way[k] - normal[k] * out));
  }

  relax(rounds) {
    for (let round = 0; round <= rounds; round++) {
      const middles = round ? this.middles() : [];
      this.points = this.points.map((point, i) => {
        const normal = slope(this.field, point);
        return this.along(this.spread(point, normal, middles[i]), normal);
      });
    }
    return this;
  }

  halfway(a, b, face) {
    const [p, q] = [this.points[a], this.points[b]];
    const middle = p.map((v, k) => (v + q[k]) / 2);
    const deep = max(0, -this.field(...middle));
    const out = middle.map((v, k) => v + face[k] * deep);
    const at = this.toSkin(this.toSkin(out).point).point;
    return this.tight(middle, gap(p, q)) || gap(at, middle) >= MISS ? at : null;
  }

  tight(middle, long) {
    return !!this.fine && long > this.fine.edge && gap(middle, this.fine.at) < this.fine.r;
  }

  refine() {
    const known = new Map();
    const split = (a, b, face) => {
      const key = min(a, b) * 2 ** 26 + max(a, b);
      if (!known.has(key)) {
        const at = this.halfway(a, b, face);
        known.set(key, at ? this.points.push(at) - 1 : -1);
      }
      return known.get(key);
    };
    const count = this.faces.length / 3;
    this.faces = Array.from({ length: count }, (_, i) => this.cut(this.faces.slice(i * 3, i * 3 + 3), split)).flat();
    return this;
  }

  cut(corners, split) {
    const face = facing(corners.map((i) => this.points[i]));
    let list = corners;
    let halves = corners.map((from, i) => split(from, corners[(i + 1) % 3], face));
    const cuts = halves.filter((i) => i >= 0).length;
    while (!fits[cuts](halves)) {
      list = turned(list);
      halves = turned(halves);
    }
    return CUTS[cuts](list, halves, this.points);
  }
}
