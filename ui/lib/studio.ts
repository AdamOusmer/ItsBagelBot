// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { attentive, curious } from '@luzir/bolota/expression';

export const warmth = 0.55;
export const interaction = { active: true, gate: true, follow: true };

const waves = [
    {
        period: 17, phase: -10,
        edge: [[34, 64], [39, 65], [47, 66], [51, 66], [57, 67], [61, 68], [65, 68], [72, 66]],
    },
    {
        period: 19, phase: -14,
        edge: [[27, 64], [32, 69], [35, 71], [41, 73], [45, 73], [51, 72], [56, 72], [62, 70], [68, 68], [73, 66]],
    },
    {
        period: 16, phase: -17,
        edge: [[30, 64], [36, 65], [66, 78], [72, 76]],
    },
    {
        period: 18, phase: -22,
        edge: [[26, 76], [31, 75], [37, 69], [40, 67], [46, 62], [53, 55], [57, 49], [62, 46], [66, 48], [73, 49]],
    },
    {
        period: 21, phase: -27,
        edge: [[28, 50], [35, 50], [40, 48], [43, 45], [48, 39], [52, 36], [58, 34], [63, 34]],
    },
] as const;

export const folds = waves.map(({period, phase, edge}, index) => ({
    style: `--i:${index}; --period:${period}s; --phase:${phase}s`,
    dust: edge.map(([x, y]) => `left:${x}%; top:${y}%; --lag:-${(x * 13 + y * 7) % 47 / 10}s`),
}));

export const cast = [
    { pose: 'idle', expression: undefined, name: 'oven_fresh', size: 444, tone: 'green' },
    { pose: 'curious', expression: curious, name: 'sesame_742', size: 390, tone: 'tan' },
    { pose: 'attentive', expression: attentive, name: 'mirafox', size: 264, tone: 'pale' },
] as const;
