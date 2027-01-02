// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

(function (songs) {
  const HEIGHTS = [12, 16, 22, 18, 24, 26, 20, 15, 12, 9, 10, 8, 6, 8, 9, 14, 16, 21, 26, 23, 19, 21,
    16, 13, 10, 12, 8, 6, 9, 8, 12, 16, 13, 17, 20, 24, 19, 16, 14, 16, 12, 10, 8, 6];

  function pulseBars(track) {
    const ns = 'http://www.w3.org/2000/svg';
    const svg = document.createElementNS(ns, 'svg');
    svg.setAttribute('width', '0');
    svg.setAttribute('height', '0');
    const clip = document.createElementNS(ns, 'clipPath');
    clip.id = 'pulse-bars';
    clip.setAttribute('clipPathUnits', 'objectBoundingBox');
    HEIGHTS.forEach(function (height, i) {
      const bar = document.createElementNS(ns, 'rect');
      bar.setAttribute('x', (i + 0.17) / HEIGHTS.length);
      bar.setAttribute('y', (32 - height) / 64);
      bar.setAttribute('width', 0.66 / HEIGHTS.length);
      bar.setAttribute('height', height / 32);
      bar.setAttribute('rx', 0.005);
      bar.setAttribute('ry', 0.0625);
      clip.append(bar);
    });
    svg.append(clip);
    track.append(svg);
  }

  songs.registerStyle('pulse', { build: songs.builders.glass({ bar: pulseBars }) });
})(overlayPage.kind('songqueue'));
