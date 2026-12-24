// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { readFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { describe, expect, test } from 'bun:test';
import { canonicalizeResponse } from './response';
import { clampCooldown, fetchDefSlug, mapPermission, normalizeName } from './validate';

const here = dirname(import.meta.path);
const golden: {
  in: { name: string; response: string; resp_index: number; perm_source: string; perm: string; cooldown: number };
  out: {
    normalized_name: string;
    lines: string[];
    diags: { severity: string; item_index: number; code: string; message: string }[];
    perm: string;
    perm_recognized: boolean;
    cooldown: number;
  };
}[] = JSON.parse(readFileSync(join(here, 'testdata/mapping-golden.json'), 'utf8'));

test('golden replay: canonicalizers match the Go mapping fixture byte-for-byte', () => {
  expect(golden.length).toBe(25);
  for (const c of golden) {
    const { lines, diags } = canonicalizeResponse(c.in.response, c.in.resp_index);
    const mp = mapPermission(c.in.perm);
    expect({
      normalized_name: normalizeName(c.in.name),
      lines,
      diags,
      perm: mp.perm,
      perm_recognized: mp.recognized,
      cooldown: clampCooldown(c.in.cooldown)
    }).toEqual(c.out);
  }
});

describe('NormalizeName', () => {
  const cases: [string, string][] = [
    ['!Social', 'social'],
    ['  !lurk  ', 'lurk'],
    ['LURK', 'lurk'],
    ['!!double', '!double'],
    ['sozial media', 'sozial media'],
    ['', ''],
    ['   ', ''],
    ['!', '']
  ];
  for (const [input, want] of cases) {
    test(`${JSON.stringify(input)} -> ${JSON.stringify(want)}`, () => expect(normalizeName(input)).toBe(want));
  }
});

describe('ClampCooldown', () => {
  const cases: [number, number][] = [
    [-5, 0],
    [0, 0],
    [30, 30],
    [86400, 86400],
    [100000, 86400]
  ];
  for (const [input, want] of cases) {
    test(`${input} -> ${want}`, () => expect(clampCooldown(input)).toBe(want));
  }
});

describe('CanonicalizeResponse', () => {
  test.each([
    ['single line passes through trimmed', '  hello world  ', ['hello world']],
    ['crlf folded', 'one\r\ntwo\rthree\nfour', ['one', 'two', 'three', 'four']],
    ['blank lines dropped silently', '\n\na\n\n\nb\n\n', ['a', 'b']],
    ['empty input yields no lines and no diags', '', []]
  ])('%s', (_name, input, lines) => {
    expect(canonicalizeResponse(input, 3)).toEqual({ lines, diags: [] });
  });
  test('long line truncated with warning at a UTF-8 boundary', () => {
    const { lines, diags } = canonicalizeResponse('x'.repeat(600), 3);
    expect(lines).toEqual(['x'.repeat(500)]);
    expect(diags.map((d) => d.code)).toEqual(['command_response_truncated']);
    const accented = canonicalizeResponse('é'.repeat(251), 3);
    expect(accented.lines[0]).toBe('é'.repeat(250));
  });
  test('six lines capped with warning', () => {
    const { lines, diags } = canonicalizeResponse('1\n2\n3\n4\n5\n6', 3);
    expect(lines).toEqual(['1', '2', '3', '4', '5']);
    expect(diags.map((d) => [d.code, d.item_index])).toEqual([['command_response_line_dropped', 3]]);
  });
});

describe('fetchDefSlug', () => {
  test('folds a command name into the def-name grammar', () => {
    expect(fetchDefSlug('se', 'weather')).toBe('se_weather');
    expect(fetchDefSlug('moobot', 'my-cool cmd!')).toBe('moobot_my_cool_cmd');
    expect(fetchDefSlug('nightbot', '  Weather  ')).toBe('nightbot_weather');
  });

  test('leaves room for a slot suffix and never ends on an underscore', () => {
    const slug = fetchDefSlug('nightbot', 'a'.repeat(64));
    expect(slug.length).toBeLessThanOrEqual(32 - 5);
    expect(`${slug}_2000`.length).toBeLessThanOrEqual(32);
    expect(`${slug}_2000`).toMatch(/^[a-z0-9_]+$/);
    expect(fetchDefSlug('se', `${'b'.repeat(23)}-tail`).endsWith('_')).toBe(false);
  });
});
