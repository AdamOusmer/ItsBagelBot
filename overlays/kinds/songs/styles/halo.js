// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

(function (songs) {
  const HALO_BACKGROUND = {"kind": "random", "angle": 135, "opacity": 100, "seed": 34, "fade": 54, "stops": [{"color": "#15142e", "position": 0}, {"color": "#02676e", "position": 12}, {"color": "#472b82", "position": 60}, {"color": "#852554", "position": 100}]};
  songs.registerStyle('halo', { build: songs.builders.glass(), background: HALO_BACKGROUND });
})(overlayPage.kind('songqueue'));
