// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { BoxGeometry, BufferAttribute, Color, LatheGeometry, Mesh, SphereGeometry, SplineCurve, Vector2 } from 'three';
import { PI, cos, exp, jitter, max, min, pick, random, sin } from '../math.js';
import { flatSkin, outline } from '../skin/skin.js';

const HEARTS = ['#ff6f8f', '#ff8fa6', '#ff5577'];
const PAPER = ['#ff7f6e', '#ffd05c', '#7fd6c2', '#8fb8ff', '#ff9ec7', '#fff7ec'];
const FLAME = [[0, -0.46], [0.26, -0.36], [0.36, -0.12], [0.25, 0.18], [0.1, 0.42], [0, 0.66]];
const STILL = [0, 0, 0];
const OUTLINED = ['heart', 'flame', 'puff', 'orb'];
const LINE = 0.065;
const FLOOR = 0.04;
const TINY = 0.0001;

function forms(shapes) {
  const flame = new SplineCurve(FLAME.map((point) => new Vector2(...point))).getPoints(22);
  return {
    heart: shapes.get('heart'),
    puff: shapes.get('puff'),
    flame: new LatheGeometry(flame, 20),
    orb: new SphereGeometry(0.5, 20, 14),
    dot: new SphereGeometry(0.5, 12, 8),
    paper: new BoxGeometry(0.9, 0.5, 0.05)
  };
}

function tinted(form, colour) {
  const { r, g, b } = new Color(colour);
  const { position, normal } = form.attributes;
  const copy = form.clone();
  const tint = Array.from({ length: position.count }, () => [r, g, b, 0]).flat();
  copy.setAttribute('aTint', new BufferAttribute(new Float32Array(tint), 4));
  for (const name of ['aLine', 'aMark', 'aShade']) {
    copy.setAttribute(name, new BufferAttribute(new Float32Array(position.count).fill(1), 1));
  }
  return copy.setAttribute('aSoft', normal);
}

function swell(share, grow) {
  const pop = min(1, share / grow) - 1;
  const out = min(1, (1 - share) / 0.3);
  return (1 + 2.2 * pop ** 3 + 1.2 * pop ** 2) * out * out * (3 - 2 * out);
}

class Bit {
  constructor(mesh, { at, go = STILL, turn = STILL, spin = STILL, delay = 0, ...look }) {
    const calm = { size: 0.2, life: 1, fall: 0, drag: 0, sway: 0, grow: 0.14, floor: false };
    Object.assign(this, calm, look, { mesh, go, spin, age: -delay, x: at[0], phase: random() * 6 });
    mesh.position.set(...at);
    mesh.rotation.set(...turn);
    mesh.scale.setScalar(TINY);
  }

  tick(dt) {
    this.age += dt;
    if (this.age < 0) return true;
    if (this.age >= this.life) return false;
    this.drift(dt);
    this.mesh.rotation.x += this.spin[0] * dt;
    this.mesh.rotation.y += this.spin[1] * dt;
    this.mesh.rotation.z += this.spin[2] * dt;
    this.mesh.scale.setScalar(max(TINY, this.size * swell(this.age / this.life, this.grow)));
    return true;
  }

  drift(dt) {
    const { position } = this.mesh;
    const slow = exp(-this.drag * dt);
    const [x, y, z] = this.go;
    this.go = [x * slow, y * slow - this.fall * dt, z * slow];
    this.x += this.go[0] * dt;
    position.x = this.x + (sin(this.age * 3.4 + this.phase) - sin(this.phase)) * this.sway;
    position.y += this.go[1] * dt;
    position.z += this.go[2] * dt;
    if (this.floor && position.y < FLOOR) this.bounce(position);
  }

  bounce(position) {
    const [x, y, z] = this.go;
    position.y = FLOOR;
    this.go = [x * 0.5, -y * 0.3, z * 0.5];
  }
}

export class Bits {
  constructor(scene, shapes) {
    this.scene = scene;
    this.forms = forms(shapes);
    this.dyed = new Map();
    this.live = [];
    this.paint = flatSkin();
    this.edge = outline(this.paint, LINE);
  }

  form(name, colour) {
    const key = name + colour;
    if (!this.dyed.has(key)) this.dyed.set(key, tinted(this.forms[name], colour));
    return this.dyed.get(key);
  }

  add(name, colour, how) {
    const form = this.form(name, colour);
    const mesh = new Mesh(form, this.paint);
    if (OUTLINED.includes(name)) mesh.add(new Mesh(form, this.edge));
    this.scene.add(mesh);
    this.live.push(new Bit(mesh, how));
  }

  tick(dt) {
    this.live = this.live.filter((bit) => {
      const alive = bit.tick(dt);
      if (!alive) this.scene.remove(bit.mesh);
      return alive;
    });
  }

  hearts({ x, y, z }, count) {
    for (let i = 0; i < count; i++) {
      const side = (i % 2 ? 1 : -1) * (0.2 + 0.2 * (i % 3));
      this.add('heart', pick(HEARTS), {
        delay: i * 0.17,
        at: [x + side, y + jitter(0.05), z + 0.35 + i * 0.09],
        go: [side * 0.3, 0.66 + random() * 0.24, 0],
        size: 0.24 + random() * 0.12,
        life: 1.6,
        sway: 0.07,
        turn: [0, jitter(0.3), -side * 0.4]
      });
    }
  }

  crumbs({ x, y, z }, colours, count) {
    for (let i = 0; i < count; i++) {
      this.add('dot', pick(colours), {
        at: [x + jitter(0.1), y - 0.02, z + jitter(0.08)],
        go: [jitter(1), 0.4 + random() * 0.8, jitter(0.6) + 0.3],
        fall: 8,
        size: 0.05 + random() * 0.05,
        life: 0.85,
        floor: true,
        grow: 0.01
      });
    }
  }

  dust({ x, z }, { force, wide }) {
    for (const side of [-1, 1]) {
      this.add('puff', '#efe6da', {
        at: [x + side * wide, 0.07, z + 0.1],
        go: [side * (1.6 + random() * 0.8) * (0.5 + force), 0.3 + random() * 0.3, 0],
        drag: 4.5,
        size: 0.24 * (0.6 + force * 0.6),
        life: 0.4 + random() * 0.08,
        grow: 0.12,
        turn: [0, side > 0 ? 0 : PI, 0]
      });
    }
  }

  confetti({ x, z }) {
    for (let i = 0; i < 60; i++) {
      this.add('paper', pick(PAPER), {
        at: [x + jitter(0.2), 1.9, z + jitter(0.2)],
        go: [jitter(3.6), 3 + random() * 3, jitter(1.2)],
        fall: 5,
        drag: 0.9,
        size: 0.12 + random() * 0.07,
        life: 2.2 + random() * 0.9,
        spin: [jitter(9), jitter(7), jitter(9)],
        sway: 0.1,
        grow: 0.04
      });
    }
  }

  smoke({ x, y, z }) {
    for (let i = 0; i < 4; i++) {
      this.add('puff', '#8d8790', {
        delay: 0.12 + i * 0.13,
        at: [x + jitter(0.14), y + 0.1, z + jitter(0.08)],
        go: [jitter(0.12), 0.55 + random() * 0.25, 0],
        size: 0.17 + random() * 0.08,
        life: 0.8,
        sway: 0.07
      });
    }
  }

  bubble({ x, y, z }) {
    this.add('orb', '#d8f4ff', {
      at: [x, y, z],
      go: [0.1, 0.5, 0.2],
      size: 0.3,
      life: 1.7,
      sway: 0.08,
      drag: 0.3,
      grow: 0.22
    });
  }

  flame({ x, y, z }, { heading, count, strength, rise = 0.3 }) {
    for (let i = 0; i < count; i++) {
      const speed = (0.5 + 1.1 * (i / count)) * strength;
      const way = heading + jitter(0.2);
      const size = (0.42 - 0.03 * i) * strength;
      const flight = {
        go: [sin(way) * speed, rise + random() * 0.25, cos(way) * speed],
        drag: 2.4,
        life: 0.75 + random() * 0.25,
        grow: 0.18,
        delay: i * 0.045,
        turn: [0, 0, jitter(0.2) - sin(heading) * 0.5]
      };
      this.add('flame', '#ff7a3c', { ...flight, at: [x, y, z], size });
      this.add('flame', '#ffd95c', { ...flight, at: [x, y - size * 0.1, z + size * 0.32], size: size * 0.55 });
    }
  }
}
