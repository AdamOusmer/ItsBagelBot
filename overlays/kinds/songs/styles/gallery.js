// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

(function (songs) {
  const kit = songs.kit;

  function galleryCover(el) {
    const cover = kit.mk('div', 'n-cover n-fade');
    el.append(cover);
    return function (track) { kit.paintArt(cover, track); };
  }

  songs.registerStyle('gallery', {
    build: songs.builders.layout({ art: galleryCover, status: true, hint: true, requester: true, times: true, queue: { rows: 3, index: true, artist: true, requester: false } })
  });
})(overlayPage.kind('songqueue'));
