// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

(function (songs) {
  const SONG_COLOR = songs.kit.color;
  const COVER_STOPS = [0, 33, 66, 100];
  const COVER_SIZE = 24;
  const COVER_HUES = 12;
  const COVER_KEEP = 24;
  const kit = songs.kit;
  const songsRoot = kit.root;
  const coverPalettes = new Map();
  const coverLoading = new Set();

  function brightness(hex) {
    const rgb = parseInt(hex.slice(1), 16);
    return ((rgb >> 16) * 299 + ((rgb >> 8) & 255) * 587 + (rgb & 255) * 114) / 1000;
  }

  function gradientStops(bg) {
    if (!Array.isArray(bg.stops)) return [];
    return bg.stops.filter(function (stop) {
      return stop && SONG_COLOR.test(stop.color) && Number.isInteger(stop.position);
    }).sort(function (a, b) { return a.position - b.position; });
  }

  function scatteredStops(stops, bg) {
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

  function scatterGradient(stops, bg) {
    const layers = scatteredStops(stops, bg).map(function ({ x, y, radius, color, core }) {
      return 'radial-gradient(ellipse ' + radius + '% ' + (radius + 24) + '% at ' + x + '% ' + y + '%, ' + color + ' ' + core + '%, transparent 100%)';
    });
    return layers.reverse().join(',') + ',' + stops[0].color;
  }

  function radialPaint(bg, colors) {
    const tilt = bg.angle * Math.PI / 180;
    const focus = (50 + 36 * Math.sin(tilt)) + '% ' + (50 - 36 * Math.cos(tilt)) + '%';
    return 'radial-gradient(ellipse at ' + focus + ', ' + colors + ')';
  }

  function gradientPaint(bg, stops) {
    if (bg.kind === 'random') return scatterGradient(stops, bg);
    const colors = stops.map(function (stop) { return stop.color + ' ' + stop.position + '%'; }).join(',');
    if (bg.kind === 'conic') return 'conic-gradient(from ' + bg.angle + 'deg, ' + colors + ')';
    if (bg.kind === 'radial') return radialPaint(bg, colors);
    return 'linear-gradient(' + bg.angle + 'deg, ' + colors + ')';
  }

  function songBackground(bg) {
    if (!bg || !Number.isInteger(bg.opacity)) return null;
    if (!Number.isInteger(bg.angle)) return null;
    if (bg.kind === 'cover') return { cover: true, source: bg, opacity: bg.opacity / 100, light: false, paint: '', stops: [] };
    const stops = gradientStops(bg);
    if (!stops.length) return null;
    const paint = stops.length >= 2 ? gradientPaint(bg, stops) : stops[0].color;
    const colors = stops.map(function (stop) { return stop.color; });
    const average = colors.reduce(function (sum, hex) { return sum + brightness(hex); }, 0) / colors.length;
    return { kind: bg.kind, angle: bg.angle, fade: bg.fade, seed: bg.seed, stops, paint: paint, opacity: bg.opacity / 100, light: bg.opacity > 55 && average > 150 };
  }

  function paintCover(palette, snap) {
    if (snap) songsRoot.classList.add('is-snap');
    palette.colors.forEach(function (color, i) { songsRoot.style.setProperty('--cover-' + i, color); });
    songsRoot.style.setProperty('--cover-accent', palette.accent);
    if (!snap) return;
    void songsRoot.offsetWidth;
    songsRoot.classList.remove('is-snap');
  }

  function paintBackground(bg) {
    const palette = bg ? bg.palette : null;
    const snap = !!palette && !songsRoot.classList.contains('has-cover');
    songsRoot.classList.toggle('has-background', !!bg);
    songsRoot.classList.toggle('light-background', !!bg && bg.light);
    songsRoot.classList.toggle('has-cover', !!palette);
    songsRoot.style.setProperty('--song-opacity', bg ? String(bg.opacity) : '');
    songsRoot.style.setProperty('--song-background', bg ? bg.paint : '');
    if (palette) paintCover(palette, snap);
  }

  function lumaOf(rgb) {
    const lin = rgb.map(function (v) {
      const c = v / 255;
      return c <= 0.04045 ? c / 12.92 : Math.pow((c + 0.055) / 1.055, 2.4);
    });
    return 0.2126 * lin[0] + 0.7152 * lin[1] + 0.0722 * lin[2];
  }

  function hueSector(r, g, b, d) {
    const max = Math.max(r, g, b);
    if (max === r) return ((g - b) / d + 6) % 6;
    if (max === g) return (b - r) / d + 2;
    return (r - g) / d + 4;
  }

  function rgbToHsl(rgb) {
    const [r, g, b] = rgb.map(function (v) { return v / 255; });
    const max = Math.max(r, g, b);
    const min = Math.min(r, g, b);
    const l = (max + min) / 2;
    const d = max - min;
    if (d === 0) return [0, 0, l];
    const s = d / (1 - Math.abs(2 * l - 1));
    return [hueSector(r, g, b, d) * 60, s, l];
  }

  function hslToRgb(hsl) {
    const hue = ((hsl[0] % 360) + 360) % 360;
    const a = hsl[1] * Math.min(hsl[2], 1 - hsl[2]);
    return [0, 8, 4].map(function (n) {
      const k = (n + hue / 30) % 12;
      return 255 * (hsl[2] - a * Math.max(-1, Math.min(k - 3, 9 - k, 1)));
    });
  }

  function hexOf(rgb) {
    return '#' + rgb.map(function (v) { return Math.max(0, Math.min(255, Math.round(v))).toString(16).padStart(2, '0'); }).join('');
  }

  function hexRgb(hex) {
    const value = parseInt(hex.slice(1), 16);
    return [value >> 16, (value >> 8) & 255, value & 255];
  }

  function capLuma(hsl, max) {
    let l = hsl[2];
    while (l > 0.02 && lumaOf(hslToRgb([hsl[0], hsl[1], l])) > max) l -= 0.02;
    return hslToRgb([hsl[0], hsl[1], l]);
  }

  function shiftHue(rgb, degrees) {
    const hsl = rgbToHsl(rgb);
    return hslToRgb([hsl[0] + degrees, hsl[1], hsl[2]]);
  }

  function coverPaletteOf(quad) {
    const hsl = quad.map(rgbToHsl);
    const accent = hsl[1];
    const vivid = accent[1] > 0.12 ? Math.max(accent[1], 0.55) : accent[1];
    const lift = [accent[0], vivid, Math.min(0.72, Math.max(0.58, accent[2]))];
    const tones = [[hsl[0], 0.03], [hsl[2], 0.08], [hsl[1], 0.12], [hsl[3], 0.08]];
    return {
      colors: tones.map(function (tone) { return hexOf(capLuma(tone[0], tone[1])); }),
      accent: hexOf(hslToRgb(lift))
    };
  }

  function weighPixel(buckets, total, rgb) {
    const hsl = rgbToHsl(rgb);
    const weight = hsl[1] * (1 - Math.abs(hsl[2] * 2 - 1));
    const bucket = buckets[Math.floor(hsl[0] / (360 / COVER_HUES)) % COVER_HUES];
    bucket.weight += weight;
    rgb.forEach(function (v, k) {
      total[k] += v;
      bucket.sum[k] += v * weight;
    });
  }

  function coverQuad(data) {
    const buckets = [];
    for (let i = 0; i < COVER_HUES; i += 1) buckets.push({ weight: 0, sum: [0, 0, 0] });
    const total = [0, 0, 0];
    let seen = 0;
    for (let i = 0; i < data.length; i += 4) {
      if (data[i + 3] < 128) continue;
      weighPixel(buckets, total, [data[i], data[i + 1], data[i + 2]]);
      seen += 1;
    }
    if (!seen) return null;
    const base = total.map(function (v) { return v / seen; });
    const ranked = buckets.filter(function (b) { return b.weight > 1; })
      .sort(function (a, b) { return b.weight - a.weight; })
      .map(function (b) { return b.sum.map(function (v) { return v / b.weight; }); });
    const accent = ranked[0] || base;
    return [base, accent, ranked[1] || shiftHue(accent, 32), ranked[2] || shiftHue(accent, -32)];
  }

  function coverColors(img) {
    try {
      const canvas = document.createElement('canvas');
      canvas.width = COVER_SIZE;
      canvas.height = COVER_SIZE;
      const context = canvas.getContext('2d', { willReadFrequently: true });
      context.drawImage(img, 0, 0, COVER_SIZE, COVER_SIZE);
      const quad = coverQuad(context.getImageData(0, 0, COVER_SIZE, COVER_SIZE).data);
      return quad ? coverPaletteOf(quad) : null;
    } catch (_) {
      return null;
    }
  }

  function sampleCover(track) {
    coverLoading.add(track.id);
    return new Promise(function (resolve) {
      const img = new Image();
      img.crossOrigin = 'anonymous';
      img.onload = function () { resolve(coverColors(img)); };
      img.onerror = function () { resolve(null); };
      img.src = track.image;
    }).then(function (palette) {
      coverLoading.delete(track.id);
      if (coverPalettes.size >= COVER_KEEP) coverPalettes.delete(coverPalettes.keys().next().value);
      coverPalettes.set(track.id, palette);
    });
  }

  function coverFallback(track) {
    const entry = track ? kit.coverFor(track) : kit.covers[0];
    return coverPaletteOf(entry.colors.map(function (hex) { return hexRgb(hex); }));
  }

  function coverBackground(spec, palette) {
    const bg = songBackground({
      kind: 'random', angle: spec.source.angle, seed: spec.source.seed, fade: spec.source.fade, opacity: spec.source.opacity,
      stops: palette.colors.map(function (color, i) { return { color: color, position: COVER_STOPS[i] }; })
    });
    const live = bg.stops.map(function (stop, i) { return { color: 'var(--cover-' + i + ')', position: stop.position }; });
    bg.paint = scatterGradient(live, bg);
    bg.palette = palette;
    return bg;
  }

  songs.background = {
    parse: songBackground,
    paint: paintBackground,
    scatter: scatteredStops,
    known: function (track) { return coverPalettes.get(track.id); },
    loading: function (track) { return coverLoading.has(track.id); },
    sample: sampleCover,
    fallback: coverFallback,
    fromCover: coverBackground
  };
})(overlayPage.kind('songqueue'));
