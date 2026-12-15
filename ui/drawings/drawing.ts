// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export interface Drawing {
    viewBox: string;
    inner: string;
}

export function scopedSvg({ inner }: Drawing, scope: string): string {
    return inner.replace(/(\bid="|url\(#)([\w.-]+)/g, (_, prefix, id) => `${prefix}${scope}-${id}`);
}
