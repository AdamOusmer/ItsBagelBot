// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { Vector3 } from 'three';
import { abs, hypot, max, min, round } from '../math.js';
import { ballField, curve, radiiOf, ringField, ropeField, slope } from './fields.js';

const LEG_BLEND = [0.4, 1];
const LIMB_BLEND = [-0.15, 0.45];

function smoothMin(a, b, melt) {
  const h = max(melt - abs(a - b), 0) / melt;
  return min(a, b) - h * h * melt * 0.25;
}

function joined(distance, { cut, melt }, next) {
  if (cut) return -smoothMin(-distance, next, melt);
  return distance > 900 ? min(distance, next) : smoothMin(distance, next, melt);
}

function middleOf(points) {
  return [0, 1, 2].map((axis) => points.reduce((sum, p) => sum + p[axis], 0) / points.length);
}

export class Clay {
  constructor() {
    this.bones = [];
    this.layers = [];
    this.ropes = [];
    this.paints = [];
    this.layer('body', '#ffffff');
  }

  bone(name, parent, at) {
    this.bones.push({ name, parent, at });
    return name;
  }

  at(name) {
    return this.bones.find((bone) => bone.name === name).at;
  }

  layer(name, color, look) {
    let found = this.layers.find((layer) => layer.name === name);
    if (!found) {
      found = { name, parts: [], line: 1, shine: false, keep: false };
      this.layers.push(found);
    }
    this.now = Object.assign(found, { color }, look);
    return this;
  }

  add(part) {
    this.now.parts.push(part);
    return this;
  }

  ball(bone, at, r, { melt = 0.16, cut = false, ...shape } = {}) {
    const reach = max(...radiiOf(r)) * (1 + abs(shape.taper ?? 0)) * (shape.soft ? 1.5 : 1);
    return this.add({ field: ballField({ at, r, ...shape }), melt, cut, bones: bone && [bone], at, reach });
  }

  ring(bone, at, size, { melt = 0.1, flat } = {}) {
    return this.add({ field: ringField({ at, size, flat }), melt, bones: bone && [bone], at, reach: size[0] + size[1] });
  }

  rope(bones, points, radii, { melt = 0.12, flat, count = 28 } = {}) {
    const line = curve(points, radii, count);
    const at = middleOf(line.points);
    const reach = max(...line.points.map(([x, y, z], i) => hypot(x - at[0], y - at[1], z - at[2]) + line.radii[i]));
    return this.add({ field: ropeField({ ...line, flat }), melt, bones, at, reach });
  }

  limb(bones, points, radii, look) {
    const leg = !!bones?.[1]?.startsWith('foot');
    const list = leg ? [this.bone(`shin${bones[1].slice(4)}`, bones[0], points[0]), bones[1]] : bones;
    this.rope(list, points, radii, look);
    this.now.parts.at(-1).blend = leg ? LEG_BLEND : LIMB_BLEND;
    return this;
  }

  swing(name, points, radii, { parent, bones = 3, stiff = 1, drag = 0.4, ...look }) {
    const line = curve(points, radii, 32);
    const step = (line.points.length - 1) / bones;
    const names = [];
    for (let i = 0; i < bones; i++) {
      names.push(this.bone(`${name}${i}`, names.at(-1) ?? parent, line.points[round(i * step)]));
    }
    this.ropes.push({ name, bones: names, tip: line.points.at(-1), stiff, drag });
    return this.rope(names, points, radii, { count: 32, ...look });
  }

  both(make) {
    make(1, 'L');
    make(-1, 'R');
    return this;
  }

  paint(color, at, r, { fur, turn, both = false, spots, on = 'body' } = {}) {
    this.paints.push({ color, at, r: radiiOf(r), fur, turn, both, spots, on });
    return this;
  }

  field({ parts } = this.layers[0]) {
    return (x, y, z) => {
      let distance = 1e3;
      for (const part of parts) {
        const near = hypot(x - part.at[0], y - part.at[1], z - part.at[2]) - part.reach;
        if (part.cut || near <= distance + part.melt) distance = joined(distance, part, part.field(x, y, z));
      }
      return distance;
    };
  }

  surface(from, direction) {
    const field = this.field();
    const way = new Vector3(...direction).normalize();
    const point = new Vector3(...from).addScaledVector(way, 2.4);
    for (let i = 0; i < 90; i++) {
      const gap = field(point.x, point.y, point.z);
      if (gap < 0.0008) break;
      point.addScaledVector(way, -gap * 0.7);
    }
    return { at: point.toArray(), normal: slope(field, point.toArray()) };
  }
}
