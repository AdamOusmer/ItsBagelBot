/* Copyright (c) 2026 Adam Ousmer. All rights reserved. Proprietary. No license granted. See LICENSE.md. */
(() => {
  var __defProp = Object.defineProperty;
  var __returnValue = (v) => v;
  function __exportSetter(name, newValue) {
    this[name] = __returnValue.bind(null, newValue);
  }
  var __export = (target, all) => {
    for (var name in all)
      __defProp(target, name, {
        get: all[name],
        enumerable: true,
        configurable: true,
        set: __exportSetter.bind(all, name)
      });
  };

  var exports_paint = {};
  __export(exports_paint, {
    gradientPaint: () => gradientPaint,
    scatterGradient: () => scatterGradient,
    scatteredStops: () => scatteredStops
  });
  function scatteredStops(stops, bg) {
    let seed = Number(bg.seed) >>> 0;
    function random() {
      seed = Math.imul(seed, 1664525) + 1013904223 >>> 0;
      return seed / 4294967296;
    }
    const fade = Math.max(0, Math.min(100, Number(bg.fade ?? 70)));
    return stops.map(function(stop) {
      const x = 8 + 0.54 * stop.position + random() * 30;
      const y = 5 + random() * 90;
      const radius = 28 + fade * 0.72;
      return { x, y, radius, core: 26 - fade * 0.26, color: stop.color };
    });
  }
  function scatterGradient(stops, bg) {
    const layers = scatteredStops(stops, bg).map(function({ x, y, radius, color, core }) {
      return "radial-gradient(ellipse " + radius + "% " + (radius + 24) + "% at " + x + "% " + y + "%, " + color + " " + core + "%, transparent 100%)";
    });
    return layers.reverse().join(",") + "," + stops[0].color;
  }
  function radialPaint(bg, colors) {
    const tilt = bg.angle * Math.PI / 180;
    const focus = 50 + 36 * Math.sin(tilt) + "% " + (50 - 36 * Math.cos(tilt)) + "%";
    return "radial-gradient(ellipse at " + focus + ", " + colors + ")";
  }
  function gradientPaint(bg, stops = bg.stops) {
    if (stops.length === 1)
      return stops[0].color;
    if (bg.kind === "random")
      return scatterGradient(stops, bg);
    const colors = stops.map(function(stop) {
      return stop.color + " " + stop.position + "%";
    }).join(",");
    if (bg.kind === "conic")
      return "conic-gradient(from " + bg.angle + "deg, " + colors + ")";
    if (bg.kind === "radial")
      return radialPaint(bg, colors);
    return "linear-gradient(" + bg.angle + "deg, " + colors + ")";
  }

  Object.assign(window, { overlayPaint: exports_paint });
})();
