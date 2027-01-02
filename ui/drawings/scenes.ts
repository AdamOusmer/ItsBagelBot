// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { paint, pen } from './style';
import { parts } from '@luzir/bolota';
import { happy } from '@luzir/bolota/expression';
import { bolotaPalette } from '../lib/bolota-box';
import { cabin, fir, lake, reeds, sky, sparkle } from './landscape';
import { scenery } from './scenery';

const stars = [[47, 28, 8], [81, 41, 4], [125, 13, 7], [145, 51, 10], [267, 36, 7], [284, 14, 4]]
    .map(([x, y, width]) => ({ art: sparkle, x, y, width }));

const forest = [
    { art: lake, x: 0, y: 0, width: 320 },
    { art: fir, x: 31, y: 72, width: 31 },
    { art: fir, x: -8, y: 28, width: 62 },
    { art: fir, x: 255, y: 70, width: 38 },
    { art: fir, x: 274, y: 38, width: 64 },
];

const bank = [
    { art: reeds, x: 9, y: 134, width: 38 },
    { art: reeds, x: 45, y: 146, width: 21, opacity: .6 },
    { art: reeds, x: 253, y: 149, width: 22 },
    { art: reeds, x: 271, y: 131, width: 42 },
];

const trail = {
    viewBox: '0 0 104 56',
    inner: `<path d="M31 0Q13 7 39 12C99 23 78 32 35 44Q15 49 18 56H0Q0 40 36 34C79 24 48 21 24 15Q0 9 23 0" fill="${paint.sand}" opacity=".32"/>
        <path d="M37 17l8 2m6 14 9-4M18 44l-6 3" stroke="${paint.sand}" stroke-width="${pen.fine}" opacity=".6"/>`,
};

const smoke = {
    viewBox: '0 0 40 40',
    inner: `<path d="M11 40C2 28 33 28 24 18S20 5 34 2M7 29Q6 26 12 22" stroke="${paint.cream}" stroke-width="${pen.accent}" opacity=".34"/>`,
};

const shade = {
    viewBox: '0 0 80 10',
    inner: `<ellipse cx="40" cy="5" rx="40" ry="5" fill="${paint.shadow}" opacity=".6"/>`,
};

const friend = {
    viewBox: '0 0 100 100',
    inner: parts('oven_fresh', { size: 87, palette: bolotaPalette('tan'), background: false, expression: happy }).inner,
};

export const lakeside = scenery({
    width: 320, height: 180,
    background: [{ art: sky('dawn'), x: 0, y: 0, width: 320 }, ...forest],
    foreground: bank,
});

export const hideaway = scenery({
    width: 320, height: 180,
    background: [{ art: sky('night'), x: 0, y: 0, width: 320 }, ...stars, ...forest],
    subjects: [
        { art: trail, x: 45, y: 130, width: 103 },
        { art: smoke, x: 111, y: 44, width: 32 },
        { art: shade, x: 134, y: 150, width: 65 },
        { art: cabin, x: 52, y: 70, width: 84 },
        { art: friend, x: 121, y: 85, width: 87, rotate: -8 },
    ],
    foreground: [...bank, { art: reeds, x: 121, y: 136, width: 28 }],
});
