// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { ColorStop, OverlayBackground } from '../lib/overlay-background';

export function scatteredStops(stops: ColorStop[], bg: OverlayBackground) {
  let seed = Number(bg.seed) >>> 0;
  function random() {
    seed = (Math.imul(seed, 1664525) + 1013904223) >>> 0;
    return seed / 4294967296;
  }
  const fade = Math.max(0, Math.min(100, Number(bg.fade ?? 70)));
  return stops.map(function (stop) {
    const x = 8 + 0.54 * stop.position + random() * 30;
    const y = 5 + random() * 90;
    const radius = 28 + fade * 0.72;
    return { x, y, radius, core: 26 - fade * 0.26, color: stop.color };
  });
}

export function scatterGradient(stops: ColorStop[], bg: OverlayBackground) {
  const layers = scatteredStops(stops, bg).map(function ({ x, y, radius, color, core }) {
    return (
      'radial-gradient(ellipse ' +
      radius +
      '% ' +
      (radius + 24) +
      '% at ' +
      x +
      '% ' +
      y +
      '%, ' +
      color +
      ' ' +
      core +
      '%, transparent 100%)'
    );
  });
  return layers.reverse().join(',') + ',' + stops[0]!.color;
}

function radialPaint(bg: OverlayBackground, colors: string) {
  const tilt = (bg.angle * Math.PI) / 180;
  const focus = 50 + 36 * Math.sin(tilt) + '% ' + (50 - 36 * Math.cos(tilt)) + '%';
  return 'radial-gradient(ellipse at ' + focus + ', ' + colors + ')';
}

export function gradientPaint(bg: OverlayBackground, stops = bg.stops) {
  if (stops.length === 1) return stops[0]!.color;
  if (bg.kind === 'random') return scatterGradient(stops, bg);
  const colors = stops
    .map(function (stop) {
      return stop.color + ' ' + stop.position + '%';
    })
    .join(',');
  if (bg.kind === 'conic') return 'conic-gradient(from ' + bg.angle + 'deg, ' + colors + ')';
  if (bg.kind === 'radial') return radialPaint(bg, colors);
  return 'linear-gradient(' + bg.angle + 'deg, ' + colors + ')';
}
