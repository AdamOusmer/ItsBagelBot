// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

(function (powered) {
  const kit = powered.kit;
  const logo = kit.slot.querySelector('.echo');

  function dress(premium) {
    logo.classList.toggle('premium', premium);
  }

  function run(placement, showMs) {
    const duration = kit.signature(placement, showMs);
    logo.querySelectorAll('span').forEach(function (layer, index) {
      const folded = 'translateY(calc(-1 * var(--trail, 0px))) rotate(12deg)';
      kit.track(layer.animate([
        { transform: folded, easing: 'cubic-bezier(.16,1,.3,1)' },
        { transform: 'none', offset: (kit.ENTRANCE_MS + index * 160) / duration, easing: 'ease-in-out' },
        { transform: 'translateY(-' + (4 - index * 2) + 'px) rotate(-2deg)', offset: .54, easing: 'ease-in-out' },
        { transform: 'none', offset: 1 - (kit.EXIT_MS + index * 110) / duration, easing: 'ease-in' },
        { transform: folded }
      ], { duration: duration, fill: 'both' }));
    });
    return duration;
  }

  powered.registerStyle('echo', { dress: dress, run: run });
})(overlayPage.kind('powered'));
