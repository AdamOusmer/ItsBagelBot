// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

(function (songs) {
  songs.registerStyle('stripwide', { build: songs.builders.strip(true) });
})(overlayPage.kind('songqueue'));
