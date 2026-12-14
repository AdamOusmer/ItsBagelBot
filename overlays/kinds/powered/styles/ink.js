// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

(function (powered) {
  const kit = powered.kit;
  const strokes = kit.slot.querySelectorAll('.signature-ink svg');

  function writeInk() {
    strokes.forEach(function (stroke, index) {
      kit.track(stroke.animate(
        [{ clipPath: 'inset(-30% 100% -30% 0)' }, { clipPath: 'inset(-30% 0 -30% 0)' }],
        { duration: 550, delay: index * 570, easing: 'ease-out', fill: 'both' }
      ));
    });
  }

  powered.registerStyle('ink', {
    run: function (p, showMs) {
      writeInk();
      return kit.signature(p, showMs);
    }
  });
})(overlayPage.kind('powered'));
