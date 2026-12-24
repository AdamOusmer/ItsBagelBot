// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { expect, test } from 'bun:test';
import { parseSlash } from './engine/rehearsal';

const source = await Bun.file(new URL('../../../internal/domain/outgress/slash.go', import.meta.url)).text();
const verbs = [...new Set([...source.matchAll(/"(\/[a-z]+)"/g)].map((match) => match[1]!))];

test('the preview knows every chat verb the Go sender cuts', () => {
  expect(verbs.length).toBeGreaterThan(0);
  expect(verbs.filter((verb) => parseSlash(`${verb} hi`).mode === 'chat')).toEqual([]);
});
