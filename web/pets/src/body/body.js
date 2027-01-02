// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { Vector3 } from 'three';
import { TAU, clamp, drift, min, random, sin, sqrt } from '../math.js';
import { dye } from '../skin/dye.js';
import { Expression } from './expression.js';
import { Gaze } from './gaze.js';
import { Mover } from './mover.js';
import { buildRig } from './rig.js';
import { Rope } from './rope.js';
import { Touch } from './touch.js';

const LOWEST = 0.02;
const JAW = 0.55;

const spot = new Vector3();

function bellyOf({ clay, feelers }, bone) {
  return ['hips', 'chest']
    .filter((name) => feelers[name])
    .flatMap((name) => feelers[name].map(({ at }) => ({ at, bone: bone[name], y: at.y + clay.at(name)[1] })));
}

export class Body extends Mover {
  static shadow = 0.62;

  constructor(world, model) {
    super(world, model.face);
    Object.assign(this, model, buildRig(model));
    const { clay, bone, feelers } = this;
    this.touch = new Touch(model.solids, bone);
    this.ropes = clay.ropes.map((rope) => new Rope(rope, { clay, bone, feelers }));
    this.belly = bellyOf(model, bone);
    this.sit = clay.at('hips')[1] - min(...this.belly.map(({ y }) => y));
    this.breath = random() * TAU;
    this.sway = 0;
    this.gaze = new Gaze(this);
    this.expression = new Expression(this);
    world.scene.add(this.holder);
  }

  get throat() {
    return ['head', 'chest', 'hips'].filter((name) => this.bone[name]).map((name) => this.clay.at(name));
  }

  dye(color) {
    dye(this.mesh.material, this.clay, this.geometry.userData.layers, color);
  }

  dispose() {
    this.world.scene.remove(this.holder);
    this.mesh.skeleton.dispose();
    this.mesh.material.dispose();
    this.line.material.dispose();
  }

  tick(dt) {
    this.time += dt;
    this.think(dt);
    this.fall(dt);
    this.move(dt);
    this.gaze.step(dt);
    this.follow(dt);
    this.sway += dt * (4.5 + 5 * this.now.wag);
    this.pose(dt);
    this.extra(dt);
    this.holder.updateMatrixWorld(true);
    this.settle();
    for (const rope of this.ropes) rope.swing(dt, this.lead(rope), this.touch);
    this.expression.step(dt);
  }

  move() {}

  extra() {}

  lead() {
    return null;
  }

  squash() {
    return 1;
  }

  pose(dt) {
    const { bone, now, motion } = this;
    this.breath += dt * 2.6;
    const pitch = now.lean + motion.pitch;
    const high = bone.hips.rest.y - now.crouch * this.legs + motion.bob + now.lift;
    const posture = {
      breath: sin(this.breath) * 0.012,
      roll: now.tilt + motion.roll + drift(this.time * 0.6, 1) * 0.018,
      pitch,
      high,
      flat: this.squash(high, pitch)
    };
    this.root.position.set(this.x, this.floor, this.z);
    this.root.rotation.y = this.heading;
    this.poseHips(posture, this.tumbling(dt));
    if (bone.chest) this.poseChest(posture);
    this.poseHead(posture);
  }

  poseHips({ breath, roll, pitch, high, flat }, flip) {
    const { now, motion } = this;
    const { hips } = this.bone;
    const air = clamp(this.rise * 0.028, -0.06, 0.12);
    const long = clamp(1 + now.stretch + motion.stretch + air + breath * 0.7, 0.55, 1.6);
    const tall = long * flat;
    const wide = 1 / sqrt(tall);
    const side = now.side + motion.side + drift(this.time * 0.5, 2) * 0.012;
    hips.position.set(hips.rest.x + side, high * long + this.height, hips.rest.z + now.ahead);
    hips.rotation.set(pitch + flip, motion.twist, roll);
    hips.scale.set(wide, tall, wide);
  }

  poseChest({ breath, roll }) {
    const { now, motion, gaze, bone } = this;
    bone.chest.rotation.set(now.lean * 0.3, now.twist + gaze.twist - motion.twist * 1.7, -roll * 0.35);
    bone.chest.scale.set(1 + breath, 1, 1 + breath);
  }

  poseHead({ breath, roll, pitch, flat }) {
    const { now, gaze } = this;
    const { head, chest, jaw } = this.bone;
    const keep = flat ** 0.35;
    const wide = chest ? keep / (1 + breath) : keep;
    head.scale.set(wide * (1 + 0.07 * now.puff), (1 - 0.02 * now.puff) / (keep * keep), wide);
    head.position.set(head.rest.x, head.rest.y, head.rest.z + now.headOut);
    const nod = now.headPitch + gaze.pitch - pitch * 0.62 + breath * 0.8;
    head.rotation.set(nod, now.headYaw + gaze.yaw, now.headRoll - roll * 0.5, 'YXZ');
    jaw?.rotation.set(clamp(now.open, 0, 1.3) * JAW, 0, 0);
  }

  settle() {
    const { bone, touch, feelers } = this;
    this.liftBelly();
    touch.read();
    touch.shift(bone.head, feelers.head);
    touch.read('head');
    for (const arm of ['armL', 'armR']) if (bone[arm]) touch.turn(bone[arm], feelers[arm]);
  }

  liftBelly() {
    const { hips } = this.bone;
    const low = min(...this.belly.map(({ at, bone }) => spot.copy(at).applyMatrix4(bone.matrixWorld).y));
    if (low >= LOWEST) return;
    hips.position.y += LOWEST - low;
    hips.updateMatrixWorld(true);
  }

  headAt(out) {
    return out.setFromMatrixPosition(this.bone.head.matrixWorld);
  }

  top() {
    const [, y] = this.clay.at('head');
    return new Vector3(0, this.face.top - y, 0).applyMatrix4(this.bone.head.matrixWorld);
  }

  lips(ahead = 0.1, down = 0) {
    const [x, y, z] = this.seats.mouth;
    const [hx, hy, hz] = this.clay.at('head');
    return new Vector3(x - hx, y - hy - down, z - hz + ahead).applyMatrix4(this.bone.head.matrixWorld);
  }
}
