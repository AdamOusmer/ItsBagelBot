// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

(function (songs) {
  const mk = songs.kit.mk;
  const fluidDefault = { kind: 'linear', angle: 112, stops: [
    { color: '#4475ff', position: 0 }, { color: '#3545bf', position: 44 }, { color: '#9855ff', position: 100 }
  ] };

  function fluidGradient(ctx, palette, w, h) {
    const angle = palette.angle * Math.PI / 180;
    const x = Math.sin(angle);
    const y = -Math.cos(angle);
    if (palette.kind === 'conic') return ctx.createConicGradient(angle - Math.PI / 2, w / 2, h / 2);
    if (palette.kind === 'radial') {
      const cx = w * (0.5 + 0.36 * x);
      const cy = h * (0.5 + 0.36 * y);
      return ctx.createRadialGradient(cx, cy, 0, cx, cy, Math.hypot(Math.max(cx, w - cx), Math.max(cy, h - cy)));
    }
    const radius = (w * Math.abs(x) + h * Math.abs(y)) / 2;
    return ctx.createLinearGradient(w / 2 - x * radius, h / 2 - y * radius, w / 2 + x * radius, h / 2 + y * radius);
  }

  function scatterFill(ctx, palette, w, h) {
    ctx.fillStyle = palette.stops[0].color;
    ctx.fillRect(0, 0, w, h);
    for (const stop of songs.background.scatter(palette.stops, palette)) {
      ctx.setTransform(w * stop.radius / 100, 0, 0, h * (stop.radius + 24) / 100, w * stop.x / 100, h * stop.y / 100);
      const layer = ctx.createRadialGradient(0, 0, 0, 0, 0, 1);
      layer.addColorStop(stop.core / 100, stop.color);
      layer.addColorStop(1, stop.color + '00');
      ctx.fillStyle = layer;
      ctx.fillRect(-1, -1, 2, 2);
    }
  }

  function gradientFill(ctx, palette, w, h) {
    const gradient = fluidGradient(ctx, palette, w, h);
    for (const stop of palette.stops) gradient.addColorStop(stop.position / 100, stop.color);
    ctx.fillStyle = gradient;
    ctx.fillRect(0, 0, w, h);
  }

  function fluidTexture(palette, w, h) {
    const source = document.createElement('canvas');
    source.width = w;
    source.height = h;
    const ctx = source.getContext('2d');
    const fill = palette.kind === 'random' ? scatterFill : gradientFill;
    fill(ctx, palette, w, h);
    return ctx.getImageData(0, 0, w, h).data;
  }

  function fluidPixel(image, texture, at, t) {
    const x = (at.i + 0.5) / image.width * 2 - 1;
    const y = at.y;
    const u = x + 0.32 * Math.sin(y * 2.8 + t * 1.1 + Math.sin(3 * x - t));
    const v = y + 0.42 * Math.sin(u * 4.3 - t * 1.5 + y);
    const wave = Math.sin(4 * u + v * 2 + t * 1.7) + Math.sin(5 * v - u * 3 - t);
    const depth = Math.max(0, Math.min(2.6 * (1 - Math.abs(x)), 1 - Math.abs(y)));
    const edge = Math.exp(-depth * (3.8 + 1.35 * wave));
    const sx = Math.round((image.width - 1) * (1 + u * 0.75) / 2);
    const sy = Math.round((image.height - 1) * (1 + v * 0.7) / 2);
    const from = (sy * image.width + sx) * 4;
    const to = (at.j * image.width + at.i) * 4;
    const intensity = (at.light ? 0.9 : 0.29) + 0.065 * wave + edge * (at.light ? -0.55 : 0.85);
    const white = at.light ? 0.24 * (1 - edge) : edge * edge * 0.65;
    for (let k = 0; k < 3; k++) image.data[to+k] = texture[from+k] * intensity * (1 - white) + 255 * white;
    image.data[to+3] = 255;
  }

  function renderFluid(image, texture, t, light) {
    const at = { i: 0, j: 0, y: 0, light: light };
    for (at.j = 0; at.j < image.height; at.j++) {
      at.y = (at.j + 0.5) / image.height * 2 - 1;
      for (at.i = 0; at.i < image.width; at.i++) fluidPixel(image, texture, at, t);
    }
  }

  function fluidSurface(card, widget) {
    const surface = mk('div', 'fluid-surface');
    const field = mk('canvas', 'fluid-field');
    surface.append(field);
    card.append(surface, mk('div', 'g-light'));
    const width = field.width = 168;
    const height = field.height = 64;
    const context = field.getContext('2d');
    const image = context.createImageData(width, height);
    const reduced = window.matchMedia('(prefers-reduced-motion: reduce)');
    let previous = 0;
    let phase = 0;
    let palette, texture;
    let dirty = false;
    function draw() {
      const now = performance.now();
      const moving = !reduced.matches && !widget.classList.contains('is-paused');
      if (moving) phase += Math.min(50, now - previous) * 0.001;
      previous = now;
      const still = !moving && !dirty;
      if (!texture || still) return;
      dirty = false;
      renderFluid(image, texture, phase, palette.light);
      context.putImageData(image, 0, 0);
    }
    draw.configure = function (background) {
      palette = background || fluidDefault;
      texture = fluidTexture(palette, width, height);
      dirty = true;
      draw();
    };
    return draw;
  }

  songs.registerStyle('fluid', { build: songs.builders.glass({ surface: fluidSurface }) });
})(overlayPage.kind('songqueue'));
