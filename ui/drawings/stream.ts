// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { scenery } from './scenery';
import { pen } from './style';
import type { Drawing } from './drawing';

export interface StreamScene {
    back: Drawing;
    front?: Drawing;
    cast: readonly {
        name: string;
        tone: 'green' | 'tan' | 'pale';
        pose: 'attentive' | 'curious' | 'happy';
        x: number;
        y: number;
        size: number;
    }[];
}

const cast = {
    lamp: [{ name: 'lights_10', tone: 'green', pose: 'curious', x: 22, y: 18, size: 82 }],
    keys: [{ name: 'lights_0', tone: 'tan', pose: 'attentive', x: -2, y: 26, size: 72 }],
    queue: [
        { name: 'lights_3', tone: 'pale', pose: 'curious', x: 59, y: 20, size: 44 },
        { name: 'lights_7', tone: 'tan', pose: 'happy', x: 26, y: 22, size: 56 },
        { name: 'lights_10', tone: 'green', pose: 'attentive', x: -15, y: 23, size: 70 },
    ],
    gift: [{ name: 'lights_7', tone: 'tan', pose: 'happy', x: 18, y: 11, size: 64 }],
} as const;

const viewBox = '0 0 100 100';
const thread = `
    <defs>
        <linearGradient id="thread">
            <stop stop-color="var(--bb-green-glow)" stop-opacity="0" />
            <stop offset=".38" stop-color="var(--bb-green-glow)" />
            <stop offset=".72" stop-color="var(--bb-tan)" />
            <stop offset="1" stop-color="var(--bb-tan)" stop-opacity="0" />
        </linearGradient>
    </defs>
    <path d="M1 73Q50 83 99 70" stroke="url(#thread)" stroke-width="${pen.fine}" />`;

const glint = {
    viewBox: '0 0 12 12',
    inner: '<path d="M6 0q0 6-6 6 6 0 6 6 0-6 6-6-6 0-6-6" fill="var(--bb-tan-light)" />',
};

function backdrop(detail: string, high: boolean): Drawing {
    return scenery({
        width: 100, height: 100,
        background: [{ art: { viewBox, inner: thread }, x: 0, y: 0, width: 100 }],
        subjects: [{ art: { viewBox, inner: detail }, x: 0, y: 0, width: 100 }],
        foreground: [{ art: glint, x: high ? 58 : 8, y: high ? 24 : 35, width: 12 }],
    });
}

const box = { viewBox, inner: `
        <path d="M25 51H75L72 76Q50 80 28 76Z" fill="var(--bb-green)" stroke="var(--bb-green-glow)" stroke-width="${pen.fine}" />
        <path d="M46 51H54V78H46Z" fill="var(--bb-tan)" />
        <g transform="translate(9 3) rotate(45 73 51)">
            <path d="M51 46H94V55H51Z" fill="var(--bb-green-glow)" />
            <path d="M73 46C47 32 73 25 73 46C75 23 98 36 73 46ZM73 45V55" stroke="var(--bb-tan-light)" stroke-width="${pen.accent}" />
        </g>` };

export const stream = {
    lamp: {
        cast: cast.lamp,
        back: backdrop(`
        <g>
            <defs>
                <radialGradient id="reading-light">
                    <stop stop-color="var(--bb-tan-pale)" />
                    <stop offset=".23" stop-color="var(--bb-tan)" stop-opacity=".45" />
                    <stop offset="1" stop-color="var(--bb-tan)" stop-opacity="0" />
                </radialGradient>
            </defs>
            <path d="M84 14Q58 30 13 14M32 19V30" stroke="var(--bb-tan-deep)" stroke-width="${pen.fine}" />
            <circle cx="32" cy="38" r="33" fill="url(#reading-light)" />
            <path d="M28 28H36V33H28Z" fill="var(--bb-tan)" />
            <path d="M28 33Q20 45 32 47Q44 45 36 33Z" fill="var(--bb-tan-pale)" />
            <path d="M18 38H13M23 50L20 54M32 53V57" stroke="var(--bb-tan)" stroke-width="${pen.fine}"/>
        </g>`, true),
    },
    keys: {
        cast: cast.keys,
        back: backdrop(`
        <g transform="rotate(6 65 30)">
            <path d="M50 12H80Q91 12 91 23V33Q91 44 80 44H62L50 52 52 44Q40 44 40 33V23Q40 12 50 12Z" fill="var(--bb-green)" fill-opacity=".5" stroke="var(--bb-green-glow)" stroke-width="${pen.fine}" />
            <path d="M57 21V29M66 35H77" stroke="var(--bb-mint)" stroke-width="${pen.bold}" />
            <circle cx="57" cy="35" r="2" fill="var(--bb-mint)" />
        </g>`, false),
    },
    queue: {
        cast: cast.queue,
        back: backdrop(`
        <path d="M31 58Q62 79 98 51" stroke="var(--bb-tan-deep)" stroke-width="${pen.fine}" />`, true),
    },
    gift: {
        cast: cast.gift,
        back: backdrop(`
        <g fill="var(--bb-tan)">
            <path d="M21 28l-5-6M45 17l-1-6M68 25l4-6M81 41l6-3" stroke="var(--bb-green-glow)" stroke-width="${pen.outline}" />
            <circle cx="29" cy="14" r="2" /><circle cx="59" cy="15" r="1.5" />
        </g>`, false),
        front: box,
    },
} satisfies Record<string, StreamScene>;
