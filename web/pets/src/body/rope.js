// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { Euler, Quaternion, Vector3 } from 'three';
import { TAU, clamp, exp } from '../math.js';

const CARRY = 0.6;
const STILL = [0, 0, 0];

const root = new Vector3();
const way = new Vector3();
const rest = new Vector3();
const before = new Vector3();
const parent = new Quaternion();
const held = new Quaternion();
const turn = new Quaternion();
const euler = new Euler();

function turnOf(angles) {
  if (angles.length === 3) return turn.setFromEuler(euler.set(...angles));
  const [x, y, z, angle] = angles;
  return turn.setFromAxisAngle(way.set(x, y, z), angle);
}

class Link {
  constructor(bone, feelers, axis) {
    this.bone = bone;
    this.feelers = feelers;
    this.length = axis.length();
    this.axis = axis.normalize();
    this.from = new Vector3();
    this.tip = null;
    this.speed = new Vector3();
  }

  aim(angles) {
    this.bone.parent.getWorldQuaternion(parent);
    root.setFromMatrixPosition(this.bone.matrixWorld);
    held.copy(parent).multiply(turnOf(angles));
    way.copy(this.axis).applyQuaternion(held);
    rest.copy(root).addScaledVector(way, this.length);
    if (this.tip && this.tip.distanceToSquared(rest) <= 4) return;
    this.tip = rest.clone();
    this.from.copy(root);
    this.speed.set(0, 0, 0);
  }

  pull(dt, stiff, drag) {
    const turns = TAU * stiff;
    const force = turns * turns * dt;
    const slow = 1 + 2 * drag * turns * dt + force * dt;
    this.speed.addScaledVector(rest.sub(this.tip), force).divideScalar(slow);
    this.tip.addScaledVector(this.speed, dt).sub(root);
  }

  limit(most) {
    const angle = this.tip.angleTo(way);
    const soft = most * 0.55;
    const give = most - soft;
    this.tip.normalize();
    if (angle <= soft) return;
    const kept = soft + give * (1 - exp((soft - angle) / give));
    this.tip.lerp(way, 1 - kept / angle).normalize();
  }

  swing(dt, rope, touch) {
    this.tip.addScaledVector(this.from.sub(root), -CARRY);
    this.from.copy(root);
    before.copy(this.tip);
    this.pull(dt, rope.stiff, rope.drag);
    this.limit(rope.most);
    turn.setFromUnitVectors(way, this.tip);
    this.tip.multiplyScalar(this.length).add(root);
    this.bone.quaternion.copy(parent).invert().multiply(turn).multiply(held);
    this.bone.updateMatrixWorld(true);
    if (touch.turn(this.bone, this.feelers)) {
      this.tip.copy(this.axis).multiplyScalar(this.length).applyMatrix4(this.bone.matrixWorld);
    }
    if (dt > 0) this.speed.subVectors(this.tip, before).divideScalar(dt);
  }
}

export class Rope {
  constructor({ name, bones, tip, stiff, drag }, { clay, bone, feelers }) {
    const ends = [...bones.slice(1).map((next) => clay.at(next)), tip];
    this.name = name;
    this.stiff = stiff;
    this.drag = drag;
    this.most = clamp(2.1 / bones.length, 0.34, 0.95);
    this.links = bones.map((own, i) => {
      const axis = new Vector3(...ends[i]).sub(new Vector3(...clay.at(own)));
      return new Link(bone[own], feelers[own], axis);
    });
  }

  swing(dt, lead, touch) {
    this.links.forEach((link, i) => {
      link.aim(lead?.(i) ?? STILL);
      link.swing(dt, { stiff: this.stiff * (1 + 0.12 * i), drag: this.drag, most: this.most }, touch);
    });
  }
}
