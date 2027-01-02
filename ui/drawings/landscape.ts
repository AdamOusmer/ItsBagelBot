// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { Drawing } from './drawing';
import { paint, pen } from './style';

const skyBox = '0 0 320 180';

export function sky(time: 'dawn' | 'night'): Drawing {
    const [high, low, light] = time === 'dawn'
        ? [paint.fern, paint.sun, paint.glow] : [paint.night, paint.fern, paint.linen];
    return { viewBox: skyBox, inner: `
        <defs>
            <linearGradient id="sky" x2="0" y2="1">
                <stop stop-color="${high}"/><stop offset=".69" stop-color="${low}"/>
            </linearGradient>
            <radialGradient id="halo">
                <stop stop-color="${light}" stop-opacity=".48"/><stop offset="1" stop-color="${light}" stop-opacity="0"/>
            </radialGradient>
        </defs>
        <rect width="320" height="180" fill="url(#sky)"/>
        <circle cx="211" cy="56" r="77" fill="url(#halo)"/>
        <circle cx="211" cy="56" r="23" fill="${light}"/>
        <path d="M18 64Q38 60 54 61Q73 50 92 61Q112 61 123 65ZM179 73Q196 68 222 69Q242 58 261 68Q274 68 289 73Z" fill="${paint.cream}" opacity=".24"/>` };
}

export const sparkle = {
    viewBox: '0 0 12 12',
    inner: `<path d="M6 0Q6 6 12 6Q6 6 6 12Q6 6 0 6Q6 6 6 0" fill="${paint.glow}"/>`,
};

export const lake = {
    viewBox: skyBox,
    inner: `
        <path d="M0 79Q37 54 86 83T177 89Q203 76 234 84T320 64V121H0Z" fill="${paint.leaf}"/>
        <path d="M0 68Q48 77 67 94Q92 84 149 98C180 106 232 98 267 85Q293 76 320 80V128H0Z" fill="${paint.pine}"/>
        <path d="M0 105Q148 109 320 103V180H0Z" fill="${paint.fern}"/>
        <g stroke="${paint.wheat}" stroke-width="${pen.fine}" opacity=".78">
            <path d="M185 109h51m-38 4h24m-28 5h30m5 0h4m-33 6h20m-30 7h36m-21 7h10"/>
        </g>
        <path d="M54 114h32m-16 7h42m12 0h8m124-8h29m-28 13h10m-134 10h27" stroke="${paint.sea}" stroke-width="${pen.fine}"/>
        <path d="M0 107Q74 107 121 130T214 149Q271 130 320 118V180H0Z" fill="${paint.deep}"/>
        <path d="M0 124Q52 120 119 145T246 158Q284 145 320 144V180H0Z" fill="${paint.night}"/>`,
};

export const fir = {
    viewBox: '0 0 48 88',
    inner: `
        <path d="M24 10L27 85H21Z" fill="${paint.bark}"/>
        <path d="M24 2Q32 24 39 31L32 30Q36 42 45 52L36 51Q39 62 48 72Q24 78 0 72Q10 59 12 51L3 53Q13 41 16 30L9 32Q19 18 24 2" fill="${paint.deep}"/>
        <path d="M24 2Q21 26 18 31L9 32Q19 18 24 2M20 28Q17 43 11 51L3 53Q13 41 16 30ZM16 49Q12 65 8 73L0 72Q10 59 12 51Z" fill="${paint.leaf}"/>
        <path d="M25 36l7 8m-9 13-5 6m14-6 5 7" stroke="${paint.fern}" stroke-width="${pen.fine}"/>`,
};

export const cabin = {
    viewBox: '0 0 92 72',
    inner: `
        <path d="M69 8H78V36H69Z" fill="${paint.bark}"/>
        <path d="M7 37L33 10H59L86 37V68H7Z" fill="${paint.wood}"/>
        <path d="M57 37H86V68H57Z" fill="${paint.bark}"/>
        <path d="M2 38L32 6H63L91 38H56L32 13L9 39Z" fill="${paint.charcoal}"/>
        <path d="M2 38L32 6L59 37M32 6H64" stroke="${paint.sand}" stroke-width="${pen.accent}"/>
        <path d="M14 68V43Q24 37 30 43V68Z" fill="${paint.umber}"/>
        <g fill="${paint.sun}"><rect x="36" y="41" width="15" height="14" rx="2"/><rect x="66" y="41" width="12" height="14" rx="2"/><circle cx="32" cy="28" r="4"/></g>
        <path d="M43 41V55M36 48H51M72 41V55M66 48H78" stroke="${paint.wood}" stroke-width="${pen.fine}"/>
        <path d="M4 68H89" stroke="${paint.night}" stroke-width="${pen.bold}"/>`,
};

export const reeds = {
    viewBox: '0 0 42 30',
    inner: `<path d="M17 28Q1 24 0 11Q15 14 17 28M19 28Q10 14 16 1Q25 11 19 28M22 28Q23 10 37 6Q34 20 22 28M26 28Q33 21 42 22Q38 28 26 28" fill="${paint.jade}"/>`,
};
