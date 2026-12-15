// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { scopedSvg, type Drawing } from './drawing';

export interface Placement {
    art: Drawing;
    x: number;
    y: number;
    width: number;
    height?: number;
    rotate?: number;
    opacity?: number;
}

interface Scenery {
    width: number;
    height: number;
    background?: readonly Placement[];
    subjects?: readonly Placement[];
    foreground?: readonly Placement[];
}

function dimension(value: number) {
    if (!Number.isFinite(value) || value <= 0) throw new RangeError('Expected a positive scene dimension');
    return value;
}

function aspectRatio(art: Drawing) {
    const box = art.viewBox.trim().split(/[\s,]+/).map(Number);
    if (box.length !== 4 || !box.every(Number.isFinite)) throw new RangeError('Invalid drawing viewBox');
    return dimension(box[3]) / dimension(box[2]);
}

function layer({ art, x, y, width, height, rotate = 0, opacity = 1 }: Placement, index: number) {
    const ratio = aspectRatio(art);
    const h = dimension(height ?? width * ratio);
    if (![x, y, rotate, opacity].every(Number.isFinite)) throw new RangeError('Non-finite placement');
    if (opacity < 0 || opacity > 1) throw new RangeError('Opacity must be between zero and one');
    const transform = `translate(${x} ${y}) rotate(${rotate} ${width / 2} ${h / 2})`;
    return `<g transform="${transform}" opacity="${opacity}">
        <svg width="${dimension(width)}" height="${h}" viewBox="${art.viewBox}" overflow="visible">
            ${scopedSvg(art, `layer${index}`)}
        </svg>
    </g>`;
}

export function scenery({ width, height, background = [], subjects = [], foreground = [] }: Scenery): Drawing {
    return {
        viewBox: `0 0 ${dimension(width)} ${dimension(height)}`,
        inner: [...background, ...subjects, ...foreground].map(layer).join(''),
    };
}
