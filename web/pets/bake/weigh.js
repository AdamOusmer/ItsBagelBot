// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { clamp, exp, floor, max, min, smooth } from '../src/math.js';

function share({ bones, blend }, t) {
  const last = bones.length - 1;
  if (!last) return [[bones[0], 1]];
  const u = blend ? smooth(...blend, t) : clamp(t * bones.length - 0.5, 0, last);
  const i = min(last - 1, floor(u));
  const next = blend ? u : smooth(0, 1, u - i);
  return [[bones[i], 1 - next], [bones[i + 1], next]];
}

export function weigh(parts, names, point) {
  const hit = {};
  const near = parts
    .filter((part) => !part.cut)
    .map((part) => {
      hit.t = 0;
      const distance = part.field(...point, hit);
      return { part, distance, t: hit.t };
    });
  const least = min(...near.map((one) => one.distance));
  const pull = new Map();
  for (const { part, distance, t } of near) {
    const strength = exp((least - distance) / max(0.035, part.melt * 0.42));
    if (strength < 0.002) continue;
    for (const [bone, much] of share(part, t)) pull.set(bone, (pull.get(bone) ?? 0) + strength * much);
  }
  const top = [...pull].sort((a, b) => b[1] - a[1]).slice(0, 4);
  const total = top.reduce((sum, [, much]) => sum + much, 0);
  const pad = (list) => [...list, 0, 0, 0, 0].slice(0, 4);
  return { bones: pad(top.map(([bone]) => names.indexOf(bone))), weights: pad(top.map(([, much]) => much / total)) };
}
