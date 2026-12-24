// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { BufferAttribute, BufferGeometry, Color } from 'three';
import { slope } from '../src/clay/fields.js';
import { clamp, hypot, max, min, smooth } from '../src/math.js';
import { Grid, boxOf } from './grid.js';
import { Sheet } from './sheet.js';
import { weigh } from './weigh.js';

const DARKENING = [[0.05, 0.3], [0.12, 0.34], [0.24, 0.26], [0.42, 0.18]];
const LISTS = { position: 3, normal: 3, aSoft: 3, aTint: 4, aLine: 1, aMark: 1, aShade: 1 };
const RIG_LISTS = { skinWeight: 4, aHead: 1 };

const color = new Color();

const nearest = (parts, point) => {
  const solid = parts.filter((part) => !part.cut);
  const gaps = solid.map((part) => part.field(...point));
  return solid[gaps.indexOf(min(...gaps))];
};

class Baker {
  constructor(clay, { cell, ground, calm, fine }) {
    this.clay = clay;
    this.look = { cell, ground, calm, fine };
    this.names = clay.bones.map((bone) => bone.name);
    this.layers = clay.layers.filter((layer) => layer.parts.length);
    this.fields = this.layers.map((layer) => clay.field(layer));
    this.lists = Object.fromEntries([...Object.keys({ ...LISTS, ...RIG_LISTS }), 'skinIndex', 'faces'].map((name) => [name, []]));
  }

  all(x, y, z) {
    return this.fields.reduce((least, field) => min(least, field(x, y, z)), 1e3);
  }

  shade(point, normal, detail) {
    let dark = 0;
    for (const [far, much] of DARKENING) {
      const room = this.all(...point.map((v, k) => v + normal[k] * far));
      dark += clamp(1 - room / far, 0, 1.4) * much;
    }
    if (detail) dark *= 0.45;
    if (this.look.ground) dark += (1 - smooth(0, 0.34, point[1])) * max(0, 0.35 - normal[1]) * 0.5;
    return 1 - clamp(dark, 0, 0.92);
  }

  soft(field, point, normal, detail) {
    const wide = slope(field, point, detail ? min(this.look.calm, 0.07) : this.look.calm);
    const even = [0, 1, 2].map((k) => wide[k] * 0.88 + normal[k] * 0.12);
    const long = hypot(...even) || 1;
    return even.map((v) => v / long);
  }

  sheet(layer, detail) {
    const { cell, fine } = this.look;
    const size = detail ? cell * 0.62 : cell;
    const field = this.fields[detail];
    const sheet = new Sheet(field, new Grid(boxOf(layer.parts), size).sample(field).mesh(), size);
    if (!detail) sheet.fine = fine;
    return sheet.relax(4).refine().refine();
  }

  layer(layer, detail) {
    const { lists } = this;
    const base = lists.position.length / 3;
    const field = this.fields[detail];
    const sheet = this.sheet(layer, detail);
    const holds = this.holder(layer, detail);
    color.set(layer.color);
    for (const rough of sheet.points) {
      const { point, normal } = sheet.toSkin(sheet.toSkin(rough).point);
      lists.position.push(...point);
      lists.normal.push(...normal.slice(0, 3));
      lists.aSoft.push(...this.soft(field, point, normal, detail));
      lists.aTint.push(color.r, color.g, color.b, Number(layer.shine));
      lists.aLine.push(layer.line * (detail ? smooth(0.004, 0.05, this.fields[0](...point)) : 1));
      lists.aMark.push(detail);
      lists.aShade.push(this.shade(point, normal, detail));
      if (this.names.length) this.hold(holds(point));
    }
    for (const i of sheet.faces) lists.faces.push(base + i);
  }

  holder(layer, detail) {
    const body = this.layers[0].parts;
    if (!detail) return (point) => weigh(body, this.names, point);
    const glued = new Map();
    return (point) => {
      const part = nearest(layer.parts, point);
      if (part.bones) return weigh([part], this.names, point);
      if (!glued.has(part)) glued.set(part, weigh(body, this.names, part.at));
      return glued.get(part);
    };
  }

  hold({ bones, weights }) {
    const head = this.names.indexOf('head');
    this.lists.skinIndex.push(...bones);
    this.lists.skinWeight.push(...weights);
    this.lists.aHead.push(bones.reduce((sum, bone, k) => sum + (bone === head ? weights[k] : 0), 0));
  }

  geometry() {
    const { lists, names } = this;
    const geometry = new BufferGeometry();
    for (const [name, size] of Object.entries({ ...LISTS, ...(names.length && RIG_LISTS) })) {
      geometry.setAttribute(name, new BufferAttribute(new Float32Array(lists[name]), size));
    }
    if (names.length) geometry.setAttribute('skinIndex', new BufferAttribute(new Uint16Array(lists.skinIndex), 4));
    geometry.setIndex(lists.faces);
    geometry.userData.layers = this.layers.map((layer) => layer.name);
    return geometry;
  }
}

export function bake(clay, { cell, ground = true, calm = 0.16, fine }) {
  const baker = new Baker(clay, { cell, ground, calm, fine });
  baker.layers.forEach((layer, detail) => baker.layer(layer, detail));
  return baker.geometry();
}
