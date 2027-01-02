// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { Matrix4, Quaternion, Vector3 } from 'three';
import { slope } from '../clay/fields.js';
import { hypot, max, min } from '../math.js';

const SOLID = ['hips', 'chest', 'head'];
const FLOOR = 0.015;
const CLEAR = 1e-4;
const OWN = -9;

const point = new Vector3();
const way = new Vector3();
const start = new Vector3();
const end = new Vector3();
const was = new Vector3();
const goal = new Vector3();
const joint = new Vector3();
const axis = new Vector3();
const cross = new Vector3();
const parent = new Quaternion();
const turn = new Quaternion();

function solidOf(clay, name) {
  const parts = clay.layers[0].parts.filter(({ cut, bones }) => !cut && bones?.length === 1 && bones[0] === name);
  if (!parts.length) return [];
  return [{ name, at: clay.at(name), field: (x, y, z) => parts.reduce((d, part) => min(d, part.field(x, y, z)), 1e3) }];
}

export const solidsOf = (clay) => SOLID.flatMap((name) => solidOf(clay, name));

const apart = (p, q) => hypot(p[0] - q[0], p[1] - q[1], p[2] - q[2]);
const hangs = (name) => !SOLID.includes(name) && !name.startsWith('foot');

function heaviest({ skinIndex, skinWeight }, i) {
  const weights = skinWeight.array.subarray(i * 4, i * 4 + 4);
  const weight = max(...weights);
  return { weight, bone: skinIndex.array[i * 4 + weights.indexOf(weight)] };
}

function feelerAt(clay, solids, { name, at }) {
  if (hangs(name) && apart(at, clay.at(name)) < 0.14) return null;
  const room = solids.map((solid) => (solid.name === name ? OWN : solid.field(...at)));
  const near = min(9, ...room.filter((gap) => gap !== OWN));
  const trunk = name === 'hips' || name === 'chest';
  if (near < -0.02 && !trunk) return null;
  return { at, near: trunk ? at[1] : near, room: room.map((gap) => min(0, gap)), gap: 9 };
}

function gather(clay, { attributes }, solids) {
  const names = clay.bones.map((bone) => bone.name);
  const { position } = attributes;
  const found = new Map();
  for (let i = 0; i < position.count; i++) {
    const { weight, bone } = heaviest(attributes, i);
    const name = names[bone];
    if (weight < 0.72 || name.startsWith('shin')) continue;
    const feeler = feelerAt(clay, solids, { name, at: [position.getX(i), position.getY(i), position.getZ(i)] });
    if (!feeler) continue;
    if (!found.has(name)) found.set(name, []);
    found.get(name).push(feeler);
  }
  return found;
}

function spreadOut(all, most, from) {
  const list = [];
  const lonely = ({ gap, near }) => gap / (0.25 + max(0, near));
  let next = all.reduce((a, b) => (b.near < a.near ? b : a));
  while (list.length < most && next.gap > 0.03) {
    const { at, room } = next;
    list.push({ at: new Vector3(...at).sub(from), room });
    for (const feeler of all) feeler.gap = min(feeler.gap, apart(feeler.at, at));
    next = all.reduce((a, b) => (lonely(b) > lonely(a) ? b : a));
  }
  return list;
}

export function feelersOf(clay, geometry, solids) {
  const found = [...gather(clay, geometry, solids)];
  return Object.fromEntries(
    found.map(([name, all]) => [name, spreadOut(all, name === 'head' ? 16 : 7, new Vector3(...clay.at(name)))])
  );
}

export class Touch {
  constructor(solids, bones) {
    this.solids = solids.map((solid) => ({ ...solid, bone: bones[solid.name], back: new Matrix4() }));
  }

  read(only) {
    for (const { name, bone, back } of this.solids) if (!only || name === only) back.copy(bone.matrixWorld).invert();
  }

  push(spot, room) {
    this.solids.forEach((solid, i) => {
      if (room[i] === OWN) return;
      const at = point.copy(spot).applyMatrix4(solid.back).toArray().map((v, k) => v + solid.at[k]);
      const deep = room[i] - solid.field(...at);
      if (deep <= 0) return;
      const [x, y, z] = slope(solid.field, at, 0.01);
      spot.addScaledVector(way.set(x, y, z).transformDirection(solid.bone.matrixWorld), deep);
    });
    spot.y = max(spot.y, FLOOR);
    return spot;
  }

  worst(bone, feelers) {
    let far = CLEAR;
    for (const { at, room } of feelers) {
      start.copy(at).applyMatrix4(bone.matrixWorld);
      this.push(end.copy(start), room);
      const distance = end.distanceTo(start);
      if (distance <= far) continue;
      far = distance;
      was.copy(start);
      goal.copy(end);
    }
    return far > CLEAR;
  }

  bend(bone, feelers) {
    let sum = 0;
    joint.setFromMatrixPosition(bone.matrixWorld);
    axis.set(0, 0, 0);
    for (const { at, room } of feelers) {
      was.copy(at).applyMatrix4(bone.matrixWorld);
      this.push(goal.copy(was), room).sub(was);
      if (goal.lengthSq() < 1e-8) continue;
      was.sub(joint);
      axis.add(cross.crossVectors(was, goal));
      sum += was.lengthSq();
    }
    return sum && min(0.5, (axis.length() / sum) * 1.25);
  }

  turn(bone, feelers = []) {
    for (let i = 0; ; i++) {
      const angle = this.bend(bone, feelers);
      if (angle < 1e-3 || i > 4) return i > 0;
      bone.parent.getWorldQuaternion(parent);
      turn.setFromAxisAngle(axis.normalize(), angle);
      bone.quaternion.premultiply(parent).premultiply(turn).premultiply(parent.invert());
      bone.updateMatrixWorld(true);
    }
  }

  shift(bone, feelers = []) {
    for (let i = 0; i < 2 && this.worst(bone, feelers); i++) {
      bone.parent.getWorldQuaternion(parent);
      bone.position.add(goal.sub(was).applyQuaternion(parent.invert()));
      bone.updateMatrixWorld(true);
    }
  }
}
