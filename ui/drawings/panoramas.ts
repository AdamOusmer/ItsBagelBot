// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { scenery } from './scenery';
import { paint as p, pen } from './style';

const width = 1440;
const height = 320;
function layer(inner: string) {
    return { art: { viewBox: '0 0 1440 320', inner }, x: 0, y: 0, width };
}

function sky(top: string, horizon: string, light: string) {
    return layer(`<defs>
      <linearGradient id="sky" x2="0" y2="1">
        <stop stop-color="${top}"/><stop offset=".74" stop-color="${horizon}"/>
      </linearGradient>
      <radialGradient id="light">
        <stop stop-color="${light}" stop-opacity=".84"/><stop offset="1" stop-color="${light}" stop-opacity="0"/>
      </radialGradient>
    </defs>
    <path fill="url(#sky)" d="M0 0H1440V320H0Z"/>
    <ellipse fill="url(#light)" cx="1030" cy="208" rx="455" ry="185"/>`);
}

const stars = layer(Array.from({ length: 114 }, (_, i) =>
    `<circle cx="${(i * 241 + 83) % width}" cy="${(i * 133 + i * i * 7) % 205}" r="${.55 + i % 4 * .26}" fill="${p.glow}" opacity="${.16 + i % 7 * .08}"/>`
).join(''));

function woods(color: string, y: number, seed: number) {
    const trees = Array.from({ length: 264 }, (_, i) => {
        const x = i * 5.5;
        const base = y + Math.sin(x / 93 + seed) * 21 + Math.cos(x / 38) * 5;
        const h = 6 + ((i * i * 11 + seed * i) % 29);
        return `M${x.toFixed(1)} ${base.toFixed(1)}l-7 4 5 -${h * .55}h-2l4 -${h * .45} 4 ${h * .45}h-2l5 ${h * .55}V324h-14Z`;
    });
    return layer(`<path d="${trees.join('')}" fill="${color}"/>`);
}

function balloon(body: string, stripe: string) {
    return {
        viewBox: '0 0 80 110',
        inner: `<defs><linearGradient id="silk" x2=".94" y2=".35">
          <stop stop-color="${p.glow}" stop-opacity=".48"/><stop offset=".5" stop-color="${p.cream}" stop-opacity="0"/>
          <stop offset="1" stop-color="${p.ink}" stop-opacity=".48"/>
        </linearGradient></defs>
        <path d="M30 80L35 98H45L50 80" stroke="${p.bark}" stroke-width="${pen.fine}"/>
        <path d="M31 86C24 76 2 59 2 38A38 36 0 0 1 78 38C78 59 56 76 49 86Z" fill="${body}"/>
        <path d="M34 86C22 64 0 19 36 2C19 25 33 68 38 86ZM46 86C58 64 80 19 44 2C61 25 47 68 42 86Z" fill="${stripe}"/>
        <path d="M31 86C24 76 2 59 2 38A38 36 0 0 1 78 38C78 59 56 76 49 86Z" fill="url(#silk)"/>
        <path fill="${p.umber}" d="M32 97H48L46 107H34Z"/><path stroke="${p.honey}" stroke-width="${pen.outline}" d="M32 97H48"/>`,
    };
}

const valley = scenery({
    width, height,
    background: [
        sky(p.night, p.sage, p.wheat),
        layer(`<circle cx="955" cy="213" r="31" fill="${p.glow}"/>
            <path fill="${p.leaf}" opacity=".65" d="M0 180Q210 235 460 178T882 220Q1000 253 1135 193T1440 205V320H0Z"/>
            <path fill="${p.pine}" d="M0 206Q300 155 530 216T900 243Q1050 193 1200 232T1440 187V320H0Z"/>`),
    ],
    subjects: [
        { art: balloon(p.linen, p.ochre), x: 980, y: 140, width: 33, opacity: .84 },
        { art: balloon(p.jade, p.glow), x: 1160, y: 158, width: 42 },
        { art: balloon(p.honey, p.cream), x: 1070, y: 105, width: 79, rotate: 5 },
    ],
    foreground: [woods(p.deep, 260, 1), woods(p.night, 286, 4)],
});

const alpine = scenery({
    width, height,
    background: [
        sky(p.ink, p.slate, p.sea), stars,
        layer(`<defs><linearGradient id="veil" x2=".15" y2="1">
          <stop stop-color="${p.foam}" stop-opacity="0"/><stop offset="1" stop-color="${p.sea}" stop-opacity=".45"/>
        </linearGradient></defs>
        <path fill="url(#veil)" d="M0 0H1440V70C1090 63 1040 235 861 167S554 183 0 203Z"/>
        <circle cx="1098" cy="152" r="27" fill="${p.snow}"/>
        <path d="M0 208L270 152L500 215L666 144L759 205L901 138L995 211L1064 180L1127 210L1250 117L1440 220V320H0Z" fill="${p.steel}"/>
        <path d="M858 159L901 138L948 175L920 166L925 177L892 151L876 168L880 155ZM1192 161L1250 117L1323 157L1283 145L1280 152L1251 130L1234 153L1237 141Z" fill="${p.ice}"/>`),
    ],
    subjects: [layer(`<path d="M0 186L560 197L766 153L851 217L992 161L1063 217L1124 238L1242 179L1440 210V320H0Z" fill="${p.slate}"/>
        <path d="M940 182L992 161L1030 191L998 174L985 193L987 177L970 185Z" fill="${p.cloud}"/>
        <path d="M0 200Q450 244 650 196T1050 246L1440 185V320H0Z" fill="${p.night}"/>`)],
    foreground: [woods(p.ink, 270, 6)],
});

const coast = scenery({
    width, height,
    background: [
        sky(p.graphite, p.bronze, p.sun), stars,
        layer(`<circle cx="973" cy="210" r="36" fill="${p.glow}"/>
        <path d="M0 146L597 210L758 191L889 222H1440V320H0Z" fill="${p.slate}"/>
        <path d="M0 222H1440V320H0Z" fill="${p.night}" opacity=".7"/>
        <path d="M913 224h118m-92 5h59m-84 6h38m12 0h53m-98 6h69m-33 7h41m-73 6h47m-18 7h47m-64 7h19" stroke="${p.wheat}" stroke-width="${pen.accent}" opacity=".7"/>
        <defs><linearGradient id="beam">
            <stop stop-color="${p.glow}" stop-opacity="0"/>
            <stop offset="1" stop-color="${p.glow}" stop-opacity=".26"/>
        </linearGradient></defs>
        <path d="M1106 142L640 106V192Z" fill="url(#beam)"/>`),
    ],
    subjects: [layer(`<path fill="${p.umber}" d="M1080 226L1090 151H1120L1131 226Z"/>
        <path fill="${p.cream}" d="M1083 222L1092 151H1115L1121 222Z"/>
        <path fill="${p.ochre}" d="M1089 174H1117L1119 192H1087Z"/>
        <path fill="${p.ink}" d="M1082 150H1128V155H1082ZM1090 149V134L1105 122L1120 134V149ZM1097 222V206Q1103 197 1109 206V222Z"/>
        <path fill="${p.glow}" d="M1092 136H1115V148H1092Z"/>
        <path stroke="${p.umber}" stroke-width="${pen.outline}" d="M1105 122V114M1104 136V148M1084 150V144H1126V150"/>
        <path fill="${p.umber}" d="M1133 223V206L1154 191L1176 206V223Z"/>
        <path fill="${p.sun}" d="M1146 207H1153V216H1146Z"/>
        <path stroke="${p.umber}" stroke-width="${pen.outline}" d="M1010 152q7 -2 13 5q4 -9 11 -10M970 168q5 -2 9 3q4 -7 8 -7"/>`)],
    foreground: [layer(`<path fill="${p.charcoal}" d="M807 320L976 263L1030 255L1058 223L1114 217L1200 222L1270 194L1440 175V320Z"/>
        <path fill="${p.ink}" d="M961 320L1107 257L1206 250L1270 217L1440 193V320Z"/>`)],
});

export const panoramas = { valley, alpine, coast };
export type Landscape = keyof typeof panoramas;
