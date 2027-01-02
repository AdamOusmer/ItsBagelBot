// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

(function (songs) {
  songs.registerStyle('ticker', {
    build: songs.builders.layout({ art: null, status: true, hint: false, requester: false, times: false, queue: { rows: 1, index: false, artist: false, requester: false } })
  });
})(overlayPage.kind('songqueue'));
