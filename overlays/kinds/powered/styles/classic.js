// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

(function (powered) {
  const kit = powered.kit;
  const FLIP_AT_MS = 1090;
  const FLIP_MS = 900;
  const GLINT_DELAY_MS = 430;
  const GLINT_MS = 520;

  const VERTICAL_IN = [
    [0, 0, 195, 0.82, 1.24, 0, 0, 'cubic-bezier(0.16, 1, 0.3, 1)'],
    [0.13, 0, 108, 0.8, 1.28, -4, 1, 'cubic-bezier(0.22, 0.88, 0.36, 1)'],
    [0.35, 12, -36, 0.92, 1.12, -8, 1, 'cubic-bezier(0.55, 0.06, 0.72, 0.92)'],
    [0.55, 0, 6, 1.15, 0.86, 4, 1, 'cubic-bezier(0.24, 0.92, 0.38, 1)'],
    [0.73, 0, -8, 0.95, 1.06, -2, 1, 'ease-in-out'],
    [0.87, 0, 2, 1.03, 0.97, 0.8, 1, 'ease-out'],
    [1, 0, 0, 1, 1, 0, 1, 'linear']
  ];
  const HORIZONTAL_IN = [
    [0, 195, 20, 1.24, 0.82, 14, 0, 'cubic-bezier(0.16, 1, 0.3, 1)'],
    [0.14, 96, -6, 1.26, 0.8, 6, 1, 'cubic-bezier(0.22, 0.88, 0.36, 1)'],
    [0.36, -30, -28, 1.08, 0.94, -9, 1, 'cubic-bezier(0.55, 0.06, 0.72, 0.92)'],
    [0.56, 6, 5, 0.87, 1.14, 4, 1, 'cubic-bezier(0.24, 0.92, 0.38, 1)'],
    [0.74, -6, -4, 1.05, 0.95, -2, 1, 'ease-in-out'],
    [0.88, 2, 1, 0.98, 1.02, 0.6, 1, 'ease-out'],
    [1, 0, 0, 1, 1, 0, 1, 'linear']
  ];
  const VERTICAL_OUT = [
    [0, 0, 0, 1, 1, 0, 1, 'cubic-bezier(0.3, 0, 0.4, 1)'],
    [0.24, 0, -14, 0.93, 1.1, -5, 1, 'cubic-bezier(0.55, 0.04, 0.82, 0.25)'],
    [0.42, 0, 8, 1.1, 0.9, 2, 1, 'cubic-bezier(0.55, 0, 0.9, 0.4)'],
    [0.88, 10, 155, 0.84, 1.24, 8, 0.9, 'linear'],
    [1, 0, 198, 0.82, 1.26, 10, 0, 'linear']
  ];
  const HORIZONTAL_OUT = [
    [0, 0, 0, 1, 1, 0, 1, 'cubic-bezier(0.3, 0, 0.4, 1)'],
    [0.24, -14, -8, 0.93, 1.09, -5, 1, 'cubic-bezier(0.55, 0.04, 0.82, 0.25)'],
    [0.44, 8, 4, 1.1, 0.9, 3, 1, 'cubic-bezier(0.55, 0, 0.9, 0.4)'],
    [0.88, 155, 14, 1.24, 0.84, 10, 0.9, 'linear'],
    [1, 198, 22, 1.26, 0.82, 14, 0, 'linear']
  ];
  const COIN_FLIP = [
    [0, 0, 0, 1, 1, 'cubic-bezier(0.3, 0, 0.4, 1)'],
    [0.12, 2, -14, 0.98, 1.02, 'cubic-bezier(0.2, 0.7, 0.3, 1)'],
    [0.58, -14, 198, 1.06, 1.06, 'cubic-bezier(0.4, 0, 0.6, 1)'],
    [0.76, -2, 174, 1.01, 1.01, 'ease-in-out'],
    [0.89, 0.5, 182, 0.995, 0.995, 'ease-out'],
    [1, 0, 180, 1, 1, 'linear']
  ];

  const byId = function (id) { return document.getElementById(id); };
  const badgeFloat = byId('badgeFloat');
  const plate = byId('plate');
  const plateSheen = byId('plateSheen');
  const eyebrow = byId('eyebrow');
  const wordmark = byId('wordmark');
  const urlLine = byId('url');
  const popRing = byId('popRing');
  const medallionShell = byId('medallionShell');
  const halo = byId('halo');
  const medallionBob = byId('medallionBob');
  const coin = byId('coin');
  const coinGlint = byId('coinGlint');
  const track = kit.track;

  function medallionFrames(rows, axis) {
    return rows.map(function (row) {
      return {
        offset: row[0],
        transform: 'translate3d(' + row[1] * axis.x + 'px, ' + row[2] * axis.y + 'px, 0) scale(' + row[3] + ', ' + row[4] + ') rotate(' + row[5] * axis.r + 'deg)',
        opacity: row[6],
        easing: row[7]
      };
    });
  }

  function coinFrames(sign) {
    return COIN_FLIP.map(function (row) {
      return {
        offset: row[0],
        transform: 'translate3d(0px, ' + row[1] + 'px, 0) rotateY(' + row[2] * sign + 'deg) scale(' + row[3] + ', ' + row[4] + ')',
        easing: row[5]
      };
    });
  }

  function enterMedallion(p) {
    track(medallionShell.animate(
      medallionFrames(p.axis.vertical ? VERTICAL_IN : HORIZONTAL_IN, p.axis),
      { duration: 740, fill: 'both' }
    ));

    track(halo.animate(
      [
        { offset: 0, transform: 'scale(0.36)', opacity: 0, easing: 'cubic-bezier(0.2, 0.9, 0.3, 1)' },
        { offset: 0.45, transform: 'scale(1.16)', opacity: 0.96, easing: 'ease-in-out' },
        { offset: 1, transform: 'scale(1)', opacity: 0.82 }
      ],
      { delay: 240, duration: 640, fill: 'both' }
    ));

    track(popRing.animate(
      [
        { offset: 0, transform: 'scale(0.84)', opacity: 0, easing: 'cubic-bezier(0.16, 1, 0.3, 1)' },
        { offset: 0.24, transform: 'scale(1.06)', opacity: 0.72, easing: 'ease-out' },
        { offset: 1, transform: 'scale(1.48)', opacity: 0 }
      ],
      { delay: 410, duration: 560, fill: 'both' }
    ));
  }

  function textIn(node, from, to, timing) {
    track(node.animate(
      [
        { transform: from, opacity: 0 },
        { transform: to, opacity: 1 }
      ],
      { delay: timing[0], duration: timing[1], easing: timing[2], fill: 'both' }
    ));
  }

  function enterPlate(sign) {
    track(plate.animate(
      [
        { offset: 0, transform: 'translate3d(' + (sign * -106) + '%, 0, 0) scale(0.92, 0.96)', opacity: 0, easing: 'cubic-bezier(0.16, 1, 0.3, 1)' },
        { offset: 0.12, transform: 'translate3d(' + (sign * -80) + '%, 0, 0) scale(0.98, 0.98)', opacity: 1, easing: 'cubic-bezier(0.2, 0.95, 0.35, 1)' },
        { offset: 0.58, transform: 'translate3d(' + (sign * 4.5) + '%, 0, 0) scale(1.03, 0.985)', opacity: 1, easing: 'ease-in-out' },
        { offset: 0.8, transform: 'translate3d(' + (sign * -1.4) + '%, 0, 0) scale(0.992, 1.008)', opacity: 1, easing: 'ease-out' },
        { offset: 1, transform: 'translate3d(0%, 0, 0) scale(1, 1)', opacity: 1 }
      ],
      { delay: 390, duration: 620, fill: 'both' }
    ));

    const rest = 'translate3d(0, 0, 0)';
    textIn(eyebrow, 'translate3d(' + (sign * -12) + 'px, 0, 0)', rest, [540, 360, 'cubic-bezier(0.22, 1, 0.36, 1)']);
    textIn(wordmark, 'translate3d(' + (sign * -14) + 'px, 2px, 0) scale(0.96)', rest + ' scale(1)', [610, 420, 'cubic-bezier(0.22, 1.12, 0.36, 1)']);
    textIn(urlLine, 'translate3d(' + (sign * -10) + 'px, 0, 0)', rest, [700, 380, 'cubic-bezier(0.22, 1, 0.36, 1)']);
  }

  function startIdle(mirrored, showMs) {
    const cycles = Math.max(1, Math.round(showMs / 4000));
    const loop = { duration: showMs / cycles, iterations: cycles };

    track(badgeFloat.animate(
      [
        { offset: 0, transform: 'translate3d(0px, 0px, 0)', easing: 'ease-in-out' },
        { offset: 0.45, transform: 'translate3d(0px, -3.5px, 0)', easing: 'ease-in-out' },
        { offset: 0.78, transform: 'translate3d(0px, 1.2px, 0)', easing: 'ease-in-out' },
        { offset: 1, transform: 'translate3d(0px, 0px, 0)' }
      ],
      loop
    ));

    track(medallionBob.animate(
      [
        { offset: 0, transform: 'rotate(0deg) scale(1)', easing: 'ease-in-out' },
        { offset: 0.35, transform: 'rotate(' + (mirrored ? 2.2 : -2.2) + 'deg) scale(1.015)', easing: 'ease-in-out' },
        { offset: 0.72, transform: 'rotate(' + (mirrored ? -1.8 : 1.8) + 'deg) scale(0.992)', easing: 'ease-in-out' },
        { offset: 1, transform: 'rotate(0deg) scale(1)' }
      ],
      loop
    ));

    track(halo.animate(
      [
        { offset: 0, transform: 'scale(1)', opacity: 0.82, easing: 'ease-in-out' },
        { offset: 0.5, transform: 'scale(1.08)', opacity: 0.96, easing: 'ease-in-out' },
        { offset: 1, transform: 'scale(1)', opacity: 0.82 }
      ],
      loop
    ));

    track(plateSheen.animate(
      [
        { offset: 0, transform: 'translate3d(-110px, 0, 0) skewX(-22deg)', opacity: 0 },
        { offset: 0.34, transform: 'translate3d(-110px, 0, 0) skewX(-22deg)', opacity: 0, easing: 'ease-out' },
        { offset: 0.45, transform: 'translate3d(60px, 0, 0) skewX(-22deg)', opacity: 0.72, easing: 'ease-in' },
        { offset: 0.62, transform: 'translate3d(440px, 0, 0) skewX(-22deg)', opacity: 0 },
        { offset: 1, transform: 'translate3d(440px, 0, 0) skewX(-22deg)', opacity: 0 }
      ],
      loop
    ));
  }

  function flipCoin(sign) {
    track(coin.animate(coinFrames(sign), { duration: FLIP_MS, fill: 'forwards' }));
    track(coinGlint.animate(
      [
        { offset: 0, transform: 'translate3d(-70px, 0, 0) rotate(18deg)', opacity: 0 },
        { offset: 0.45, transform: 'translate3d(30px, 0, 0) rotate(18deg)', opacity: 0.55 },
        { offset: 1, transform: 'translate3d(150px, 0, 0) rotate(18deg)', opacity: 0 }
      ],
      { delay: GLINT_DELAY_MS, duration: GLINT_MS, easing: 'ease-in-out', fill: 'both' }
    ));
  }

  function leave(p) {
    const textOut = [
      { transform: 'translate3d(0, 0, 0)', opacity: 1 },
      { transform: 'translate3d(' + (p.sign * -8) + 'px, 0, 0)', opacity: 0 }
    ];
    track(eyebrow.animate(textOut, { duration: 180, easing: 'ease-in', fill: 'forwards' }));
    track(wordmark.animate(textOut, { duration: 190, easing: 'ease-in', fill: 'forwards' }));
    track(urlLine.animate(textOut, { duration: 160, easing: 'ease-in', fill: 'forwards' }));

    track(plate.animate(
      [
        { offset: 0, transform: 'translate3d(0%, 0, 0) scale(1, 1)', opacity: 1, easing: 'cubic-bezier(0.4, 0, 0.6, 1)' },
        { offset: 0.22, transform: 'translate3d(' + (p.sign * 3.5) + '%, 0, 0) scale(1.02, 0.99)', opacity: 1, easing: 'cubic-bezier(0.55, 0, 0.85, 0.35)' },
        { offset: 0.86, transform: 'translate3d(' + (p.sign * -98) + '%, 0, 0) scale(0.94, 0.97)', opacity: 1 },
        { offset: 1, transform: 'translate3d(' + (p.sign * -108) + '%, 0, 0) scale(0.92, 0.96)', opacity: 0 }
      ],
      { delay: 40, duration: 300, fill: 'forwards' }
    ));

    track(medallionShell.animate(
      medallionFrames(p.axis.vertical ? VERTICAL_OUT : HORIZONTAL_OUT, p.axis),
      { delay: 240, duration: 520, fill: 'forwards' }
    ));

    track(halo.animate(
      [
        { transform: 'scale(1)', opacity: 0.82 },
        { transform: 'scale(0.45)', opacity: 0 }
      ],
      { delay: 260, duration: 420, easing: 'ease-in', fill: 'forwards' }
    ));

    kit.later(kit.clearRun, kit.EXIT_MS + 40);
  }

  function run(p, showMs) {
    enterMedallion(p);
    enterPlate(p.sign);
    kit.slot.style.opacity = '1';
    kit.later(function () { startIdle(p.mirrored, showMs); }, kit.ENTRANCE_MS);
    if (kit.premium()) {
      kit.later(function () { flipCoin(p.sign); }, FLIP_AT_MS);
    }
    kit.later(function () { leave(p); }, kit.ENTRANCE_MS + showMs);
    return kit.ENTRANCE_MS + showMs + kit.EXIT_MS;
  }

  function still(premium) {
    halo.style.opacity = '0.78';
    popRing.style.opacity = '0';
    plateSheen.style.opacity = '0';
    coin.style.transform = premium ? 'rotateY(180deg)' : '';
  }

  Array.prototype.forEach.call(document.querySelectorAll('.logo'), function (img) {
    img.decode().catch(function () {});
  });

  powered.registerStyle('classic', { run: run, still: still });
})(overlayPage.kind('powered'));
