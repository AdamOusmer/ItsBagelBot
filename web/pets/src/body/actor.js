// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { Follow, max } from '../math.js';

const CHANNELS = {
  crouch: [3.4, 0.25],
  stretch: [4.2, 0.6],
  lean: [3, 0.3],
  tilt: [2.8, 0.35],
  twist: [2.8, 0.25],
  lift: [3.6, 0.3],
  side: [2.6, 0.2],
  ahead: [3, 0.25],
  headYaw: [2.8, 0.2],
  headPitch: [3.2, 0.3],
  headRoll: [2.8, 0.32],
  headOut: [3.6, 0.25],
  armL: [4.2, 0.35],
  armR: [4.2, 0.35],
  armFront: [3.4, 0.3],
  hail: [3.4, 0.25],
  swish: [3.2, 0.3],
  ears: [4.4, 0.4],
  tail: [2.8, 0.35],
  wag: [2.4, 0],
  puff: [4.4, 0.5],
  cheekL: [6, 0.45],
  cheekR: [6, 0.45],
  yum: [6, 0.35],
  open: [8, 0.12],
  gape: [4, 0.35],
  smile: [5, 0.1],
  round: [6, 0.1],
  lid: [9, 0],
  squint: [7, 0],
  bend: [10, 0],
  angry: [6, 0.1],
  pupil: [6, 0.35],
  cross: [4, 0.3],
  dizzy: [4, 0],
  blush: [1.6, 0],
  heed: [3, 0]
};
const CALM = { wag: 0.25, pupil: 1, heed: 1 };

const ready = ({ until, wait }) => (until ? until() : wait <= 0);

export class Actor {
  static parts = {};
  static mood = {};
  static tempo = 1;

  constructor({ mouth, cheeks }) {
    const { parts, mood, tempo } = this.constructor;
    const channels = Object.entries({ ...CHANNELS, ...parts });
    this.calm = {
      ...Object.fromEntries(channels.map(([name]) => [name, 0])),
      ...CALM,
      smile: mouth?.smile ?? 0.5,
      blush: cheeks.blush ?? 0.35,
      ...mood
    };
    this.want = { ...this.calm };
    this.now = { ...this.calm };
    this.springs = Object.fromEntries(
      channels.map(([name, [speed, bounce]]) => [name, new Follow(speed * tempo, bounce, this.calm[name])])
    );
    this.script = null;
    this.watch = null;
    this.free = () => {};
  }

  run(story) {
    this.script = { story, wait: 0, until: null };
    this.settleDown();
  }

  settleDown() {
    this.want = { ...this.calm };
    this.watch = null;
  }

  think(dt) {
    const { script } = this;
    if (!script) return;
    script.wait -= dt;
    for (let guard = 0; guard < 40 && this.script === script && ready(script); guard++) this.advance(script);
  }

  advance(script) {
    script.until = null;
    const { value, done } = script.story.next();
    if (done) this.finish(script);
    else if (typeof value === 'function') script.until = value;
    else script.wait = max(0, script.wait) + value;
  }

  finish(script) {
    if (this.script !== script) return;
    this.script = null;
    this.settleDown();
    this.free();
  }

  follow(dt) {
    for (const [name, spring] of Object.entries(this.springs)) this.now[name] = spring.step(this.want[name], dt);
  }

  set(pose) {
    Object.assign(this.want, pose);
    return this;
  }

  hold(seconds, pose) {
    this.set(pose);
    return seconds;
  }

  relax(...names) {
    for (const name of names.length ? names : Object.keys(this.calm)) this.want[name] = this.calm[name];
    return this;
  }

  kick(name, speed) {
    this.springs[name].kick(speed);
    return this;
  }
}
