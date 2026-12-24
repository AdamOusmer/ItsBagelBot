// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { CatmullRomCurve3, Euler, Matrix4, Quaternion, Vector3 } from 'three';
import { abs, clamp, floor, hypot, max, min } from '../math.js';

const euler = new Euler();
const quaternion = new Quaternion();
const matrix = new Matrix4();

function placed([cx, cy, cz], turn, shape) {
  if (!turn) return (x, y, z) => shape(x - cx, y - cy, z - cz);
  const back = quaternion.setFromEuler(euler.set(...turn)).invert();
  const m = matrix.makeRotationFromQuaternion(back).elements.slice();
  return (x, y, z) => {
    const a = x - cx;
    const b = y - cy;
    const c = z - cz;
    return shape(m[0] * a + m[4] * b + m[8] * c, m[1] * a + m[5] * b + m[9] * c, m[2] * a + m[6] * b + m[10] * c);
  };
}

function roundBall([rx, ry, rz], taper) {
  const small = min(rx, ry, rz);
  return (x, y, z) => {
    const wide = 1 + taper * clamp(y / ry, -1, 1);
    const sx = rx * wide;
    const sz = rz * wide;
    const a = x / sx;
    const b = y / ry;
    const c = z / sz;
    const k = hypot(a, b, c);
    const g = hypot(a / sx, b / ry, c / sz);
    return g < 1e-6 ? -small : (k * (k - 1)) / g;
  };
}

function squareBall([rx, ry, rz], soft) {
  const small = min(rx, ry, rz);
  const e = soft - 1;
  return (x, y, z) => {
    const a = abs(x) / rx;
    const b = abs(y) / ry;
    const c = abs(z) / rz;
    const k = (a ** soft + b ** soft + c ** soft) ** (1 / soft);
    if (k < 1e-6) return -small;
    const u = k ** -e;
    return (k - 1) / hypot((a ** e * u) / rx, (b ** e * u) / ry, (c ** e * u) / rz);
  };
}

export const radiiOf = (r) => (Array.isArray(r) ? r : [r, r, r]);

export function ballField({ at, r, turn, taper = 0, soft = 2 }) {
  return placed(at, turn, soft === 2 ? roundBall(radiiOf(r), taper) : squareBall(radiiOf(r), soft));
}

export function ringField({ at, size: [big, small], flat = 1 }) {
  return placed(at, null, (x, y, z) => {
    const u = hypot(x, z) - big;
    const v = y / flat;
    const l = hypot(u, v);
    const g = hypot(u, v / flat);
    return g < 1e-6 ? -small * flat : ((l - small) * l) / g;
  });
}

const roundGap = (x, y, z, r) => hypot(x, y, z) - r;

function flatGap({ along, by }) {
  const [fx, fy, fz] = new Vector3(...along).normalize().toArray();
  const more = 1 / by - 1;
  return (x, y, z, r) => {
    const k = (x * fx + y * fy + z * fz) * more;
    const u = x + fx * k;
    const v = y + fy * k;
    const w = z + fz * k;
    const l = hypot(u, v, w);
    const j = (u * fx + v * fy + w * fz) * more;
    const g = hypot(u + fx * j, v + fy * j, w + fz * j);
    return g < 1e-6 ? -r : ((l - r) * l) / g;
  };
}

function pieces(points, radii) {
  return points.slice(0, -1).map((from, i) => {
    const way = from.map((v, k) => points[i + 1][k] - v);
    return [...from, ...way, 1 / (way[0] ** 2 + way[1] ** 2 + way[2] ** 2 || 1), radii[i], radii[i + 1] - radii[i]];
  });
}

export function ropeField({ points, radii, flat }) {
  const list = pieces(points, radii);
  const gap = flat ? flatGap(flat) : roundGap;
  return (x, y, z, hit) => {
    let best = 1e9;
    let at = 0;
    for (let i = 0; i < list.length; i++) {
      const s = list[i];
      const a = x - s[0];
      const b = y - s[1];
      const c = z - s[2];
      const t = clamp((a * s[3] + b * s[4] + c * s[5]) * s[6]);
      const d = gap(a - s[3] * t, b - s[4] * t, c - s[5] * t, s[7] + s[8] * t);
      if (d < best) {
        best = d;
        at = (i + t) / list.length;
      }
    }
    if (hit) hit.t = at;
    return best;
  };
}

function radiusAt(radii, t) {
  const u = t * (radii.length - 1);
  const k = min(radii.length - 2, floor(u));
  const f = u - k;
  const p1 = radii[k];
  const p2 = radii[k + 1];
  const p0 = radii[k - 1] ?? 2 * p1 - p2;
  const p3 = radii[k + 2] ?? 2 * p2 - p1;
  return max(0.008, p1 + 0.5 * f * (p2 - p0 + f * (2 * p0 - 5 * p1 + 4 * p2 - p3 + f * (3 * (p1 - p2) + p3 - p0))));
}

export function curve(points, radii, count) {
  if (points.length === 2) return { points, radii };
  const line = new CatmullRomCurve3(points.map((p) => new Vector3(...p)), false, 'centripetal');
  const steps = Array.from({ length: count + 1 }, (_, i) => i / count);
  return { points: steps.map((t) => line.getPoint(t).toArray()), radii: steps.map((t) => radiusAt(radii, t)) };
}

export function slope(field, [x, y, z], h = 0.004) {
  const a = field(x + h, y, z) - field(x - h, y, z);
  const b = field(x, y + h, z) - field(x, y - h, z);
  const c = field(x, y, z + h) - field(x, y, z - h);
  const l = hypot(a, b, c) || 1;
  return [a / l, b / l, c / l, l / (2 * h)];
}
