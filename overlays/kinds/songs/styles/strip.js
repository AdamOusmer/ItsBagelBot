// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

(function (songs) {
  songs.registerStyle('strip', { build: songs.builders.strip(false) });
})(overlayPage.kind('songqueue'));
