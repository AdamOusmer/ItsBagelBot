// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

(function (songs) {
  const WAVE_BARS = 6;

  function waveBars(el) {
    for (let k = 0; k < WAVE_BARS; k += 1) {
      const bar = songs.kit.mk('i');
      bar.style.animationDuration = (0.9 + (k * 5 % 4) * 0.17).toFixed(2) + 's';
      bar.style.animationDelay = '-' + (k * 0.23).toFixed(2) + 's';
      el.append(bar);
    }
    return function () {};
  }

  songs.registerStyle('wave', {
    build: songs.builders.layout({ art: waveBars, status: true, hint: true, requester: true, times: true, queue: { rows: 3, index: true, artist: true, requester: true } })
  });
})(overlayPage.kind('songqueue'));
