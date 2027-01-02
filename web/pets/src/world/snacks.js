// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { Clay } from '../clay/clay.js';
import { abs, cos, sin } from '../math.js';

const CHIPS = [
  [0.02, 0.02, 0.052],
  [-0.16, 0.08, 0.044],
  [0.15, 0.11, 0.048],
  [0.17, -0.09, 0.042],
  [-0.07, -0.15, 0.048],
  [0, 0.2, 0.042],
  [-0.2, -0.07, 0.036]
];
const SPRINKLES = [
  [0.13, 0.12, 0.13, 0.6],
  [-0.15, 0.1, 0.12, 2.1],
  [0.02, 0.17, 0.13, 1.2],
  [-0.07, 0.24, 0.08, 0.2],
  [0.19, 0.07, -0.06, 1.8]
];
const SALAMI = [
  [-0.09, 0.07, 0.066],
  [0.1, 0.01, 0.064],
  [-0.01, -0.15, 0.053]
];
const BASIL = [
  [0.02, 0.1, 0.4],
  [-0.06, -0.06, 1.7],
  [0.05, -0.23, 2.6]
];

function bagel(clay) {
  clay.layer('body', '#e08f42', { shine: true }).ring(null, [0, 0, 0], [0.22, 0.14], { flat: 0.92 });
  clay.paint('#f4b765', [0, 0.18, 0], [0.33, 0.12, 0.33]);
  clay.paint('#c4742f', [0, 0.05, 0], [0.115, 0.3, 0.115]);
  clay.paint('#c4742f', [0, -0.2, 0], [0.42, 0.13, 0.42]);
  clay.layer('seed', '#fff6de', { line: 0.45 });
  for (let i = 0; i < 12; i++) {
    const a = i * 2.4;
    const r = 0.18 + ((i * 7) % 5) * 0.024;
    const at = [cos(a) * r, 0.134 - abs(r - 0.22) * 0.5, sin(a) * r];
    clay.ball(null, at, [0.02, 0.012, 0.036], { turn: [0, i * 1.3, 0], melt: 0.001 });
  }
}

function cookie(clay) {
  clay.layer('body', '#d9964f');
  clay.ring(null, [0, 0, 0], [0.21, 0.09], { flat: 0.82, melt: 0.08 });
  clay.ball(null, [0, 0, 0], [0.25, 0.075, 0.25], { melt: 0.08 });
  clay.paint('#efbb77', [0, 0.09, 0], [0.25, 0.07, 0.25]);
  clay.layer('chip', '#5e3420', { shine: true, line: 0.6 });
  for (const [x, z, r] of CHIPS) clay.ball(null, [x, 0.07, z], [r, r * 0.62, r], { melt: 0.004 });
}

function cupcake(clay) {
  clay.layer('body', '#ffa9ca', { shine: true });
  clay.ring(null, [0, 0.03, 0], [0.13, 0.1], { flat: 0.85, melt: 0.03 });
  clay.ball(null, [0, 0.05, 0], [0.16, 0.1, 0.16], { melt: 0.03 });
  clay.ring(null, [0.01, 0.14, 0], [0.085, 0.08], { flat: 0.85, melt: 0.03 });
  clay.ball(null, [0, 0.22, 0], [0.085, 0.09, 0.085], { melt: 0.04 });
  clay.layer('cup', '#4fb8a8').limb(null, [[0, -0.19, 0], [0, -0.03, 0]], [0.13, 0.17], { melt: 0.02 });
  clay.ball(null, [0, -0.36, 0], [0.4, 0.12, 0.4], { cut: true, melt: 0.02 });
  clay.ball(null, [0, 0.12, 0], [0.5, 0.12, 0.5], { cut: true, melt: 0.01 });
  for (let i = 0; i < 8; i++) {
    const at = [sin(i * 0.785) * 0.16, -0.12, cos(i * 0.785) * 0.16];
    clay.paint('#a9e4da', at, [0.02, 0.2, 0.02], { on: 'cup' });
  }
  clay.layer('cherry', '#e23746', { shine: true }).ball(null, [0, 0.33, 0], 0.062);
  clay.layer('sprinkle', '#fff3b0', { line: 0.4 });
  for (const [x, y, z, a] of SPRINKLES) {
    clay.ball(null, [x, y, z], [0.032, 0.013, 0.013], { melt: 0.001, turn: [0, 0, a] });
  }
}

function pizza(clay) {
  const crust = [-1.3, -0.65, 0, 0.65, 1.3].map((a) => [sin(a) * 0.255, 0.015, 0.1 + cos(a) * 0.235]);
  clay.layer('body', '#ffcf5e');
  clay.limb(null, [[0, 0, -0.34], [0, 0, 0.1]], [0.06, 0.25], { melt: 0.02, flat: { along: [0, 1, 0], by: 0.24 } });
  clay.layer('crust', '#d98f45', { shine: true });
  clay.rope(null, crust, [0.062, 0.07, 0.072, 0.07, 0.062], { melt: 0.02 });
  clay.layer('salami', '#df4f43', { line: 0.7 });
  for (const [x, z, r] of SALAMI) {
    clay.ball(null, [x, 0.045, z], [r, 0.022, r], { melt: 0.002 });
    clay.paint('#f5877a', [x - 0.015, 0.07, z + 0.012], [r * 0.4, 0.03, r * 0.4], { on: 'salami' });
  }
  clay.layer('leaf', '#4fa845', { line: 0.6 });
  for (const [x, z, a] of BASIL) {
    clay.ball(null, [x, 0.054, z], [0.042, 0.014, 0.022], { melt: 0.002, turn: [0, a, 0] });
  }
}

export const SNACKS = {
  bagel: {
    shape: bagel,
    lift: 0.13,
    grip: 0.23,
    inside: '#ffe6b8',
    crumbs: ['#e9a660', '#d98440', '#fff3d6'],
    bites: [{ at: [0.04, 0.02, -0.36], r: 0.2 }, { at: [-0.25, 0.02, -0.2], r: 0.25 }]
  },
  cookie: {
    shape: cookie,
    lift: 0.075,
    grip: 0.23,
    inside: '#f2cb92',
    crumbs: ['#d99a55', '#8a5230', '#efbd7e'],
    bites: [{ at: [0.05, 0.02, -0.36], r: 0.2 }, { at: [-0.24, 0.02, -0.2], r: 0.22 }]
  },
  cupcake: {
    shape: cupcake,
    lift: 0.25,
    grip: 0.16,
    upright: true,
    inside: '#f6d9a4',
    crumbs: ['#ffb3cf', '#fff3f7', '#d99a55'],
    bites: [{ at: [0, 0.36, 0.03], r: 0.18 }, { at: [-0.13, 0.17, 0.1], r: 0.17 }]
  },
  pizza: {
    shape: pizza,
    lift: 0.07,
    grip: 0.23,
    inside: '#ffe9b0',
    crumbs: ['#ffd166', '#e8564a', '#e0a058'],
    bites: [{ at: [0, 0, -0.42], r: 0.21 }, { at: [0.02, 0, -0.18], r: 0.2 }]
  }
};

export const BITTEN = [0, 1, 2];

export function sculptSnack(kind, bitten) {
  const { shape, bites, inside } = SNACKS[kind];
  const gone = bites.slice(0, bitten);
  const clay = new Clay();
  shape(clay);
  for (const { name, color } of clay.layers) {
    clay.layer(name, color);
    for (const { at, r } of gone) clay.ball(null, at, r, { cut: true, melt: 0.02 });
  }
  for (const { at, r } of gone) clay.paint(inside, at, r * 1.045);
  return clay;
}
