// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { Color } from 'three';
import { abs, atan2, clamp, cos, hypot, lerp, sin, wrap } from '../math.js';
import { applyPaint } from './skin.js';

const PALE = 0.05;

const paint = new Color();

function toLch(colour) {
  const { r, g, b } = paint.set(colour);
  const l = Math.cbrt(0.4122214708 * r + 0.5363325363 * g + 0.0514459929 * b);
  const m = Math.cbrt(0.2119034982 * r + 0.6806995451 * g + 0.1073969566 * b);
  const s = Math.cbrt(0.0883024619 * r + 0.2817188376 * g + 0.6299787005 * b);
  const x = 1.9779984951 * l - 2.428592205 * m + 0.4505937099 * s;
  const y = 0.0259040371 * l + 0.7827717662 * m - 0.808675766 * s;
  return { light: 0.2104542553 * l + 0.793617785 * m - 0.0040720468 * s, rich: hypot(x, y), hue: atan2(y, x) };
}

function toRgb({ light, rich, hue }) {
  const x = rich * cos(hue);
  const y = rich * sin(hue);
  const l = (light + 0.3963377774 * x + 0.2158037573 * y) ** 3;
  const m = (light - 0.1055613458 * x - 0.0638541728 * y) ** 3;
  const s = (light - 0.0894841775 * x - 1.291485548 * y) ** 3;
  return [
    clamp(4.0767416621 * l - 3.3077115913 * m + 0.2309699292 * s),
    clamp(-1.2684380046 * l + 2.6097574011 * m - 0.3413193965 * s),
    clamp(-0.0041960863 * l - 0.7034186147 * m + 1.707614701 * s)
  ];
}

const RULES = {
  pale: {
    follows: ({ rich }, off) => rich >= 0.012 && rich <= 0.075 && off <= 0.6,
    light: 0.3,
    rich: (own, main, aim) => 0.6 * aim.rich * (own.rich / main.rich)
  },
  vivid: {
    follows: ({ rich }, off) => rich >= 0.045 && off <= 0.45,
    light: 0.6,
    rich: (own, main, aim) => own.rich * lerp(1, aim.rich / main.rich, 0.8)
  }
};

function turner(from, to) {
  const main = toLch(from);
  const aim = toLch(to);
  const rule = main.rich < PALE ? RULES.pale : RULES.vivid;
  return (colour) => {
    const own = toLch(colour);
    const off = wrap(own.hue - main.hue);
    if (!rule.follows(own, abs(off))) return null;
    return toRgb({
      light: clamp(own.light + (aim.light - main.light) * rule.light),
      rich: rule.rich(own, main, aim),
      hue: aim.hue + clamp(off, -0.4, 0.4) * 0.45
    });
  };
}

export function dye(material, clay, names, colour) {
  applyPaint(material, clay, names);
  const { uTop, uPatch, uCoat } = material.uniforms;
  uCoat.value.forEach((coat) => coat.set(0, 0, 0, 0));
  if (!colour) return;
  const turned = turner(clay.layers[0].color, colour);
  const body = turned(clay.layers[0].color);
  if (body) uTop.value.setRGB(...body);
  clay.paints.forEach(({ color }, i) => {
    const mark = turned(color);
    if (mark) uPatch.value[i * 5 + 3].set(...mark, 1);
  });
  clay.layers.slice(1).forEach(({ name, keep, color }) => {
    const coat = keep ? null : turned(color);
    if (coat) uCoat.value[names.indexOf(name)].set(...coat, 1);
  });
}
