// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { describe, expect, test } from 'bun:test';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { ROOT, parseCommand } from './main.ts';

const MAIN_PATH = join(import.meta.dir, 'main.ts');
const MARKERS = /\[\[[\s\S]*?\]\]/g;

function runMain(args: string[]): { exitCode: number; stdout: string; stderr: string } {
  const proc = Bun.spawnSync([process.execPath, MAIN_PATH, ...args], {
    stdout: 'pipe',
    stderr: 'pipe',
  });
  return {
    exitCode: proc.exitCode,
    stdout: proc.stdout.toString(),
    stderr: proc.stderr.toString(),
  };
}

function extractStartTags(html: string): string[] {
  const tags: string[] = [];
  new HTMLRewriter()
    .on('*', {
      element(tag) {
        tags.push(tag.tagName.toLowerCase());
      },
    })
    .transform(html);
  return tags;
}

function sortedMarkers(text: string): string[] {
  return [...text.matchAll(MARKERS)].map((match) => match[0]).sort();
}

describe('CLI argument parsing', () => {
  test('parses check options including repeatable flags', () => {
    expect(parseCommand(['check', '--strict', 'fr', '--strict', 'es', '--strict-catalogs', 'all', '--missing'])).toEqual({
      kind: 'check',
      strict: ['fr', 'es'],
      strictCatalogs: ['all'],
      showMissing: true,
    });
    expect(parseCommand(['check'])).toEqual({
      kind: 'check',
      strict: [],
      strictCatalogs: [],
      showMissing: false,
    });
  });

  test('parses status and help commands', () => {
    for (const args of [['fr', '--keys'], ['--keys', 'fr']]) {
      expect(parseCommand(['status', ...args])).toEqual({ kind: 'status', locale: 'fr', showKeys: true });
    }
    for (const argv of [['--help'], ['-h'], ['check', '-h'], ['new', '--help'], ['status', '--help']]) {
      expect(parseCommand(argv)).toEqual({ kind: 'help' });
    }
  });

  test('rejects invalid commands, flags, and positionals', () => {
    for (const argv of [
      [], ['bogus'], ['constructor'],
      ['check', 'extra'], ['check', '--unknown'], ['check', '--keys'],
      ['status'], ['status', 'fr', 'es'], ['status', 'fr', '--missing'],
      ['new'], ['new', 'es', '--keys'], ['new', 'es', 'Español', 'es_ES', 'extra'],
    ]) {
      expect(() => parseCommand(argv)).toThrow();
    }
  });

  test('new leaves omitted fields empty for scaffold validation', () => {
    expect(parseCommand(['new', 'es'])).toEqual({ kind: 'new', locale: 'es', name: '', ogLocale: '' });
  });
});

describe('CLI subprocess', () => {
  test('check passes against repository catalogs and strict flags', () => {
    const result = runMain(['check', '--strict', 'fr', '--strict-catalogs', 'all']);
    expect(result.exitCode, result.stdout + result.stderr).toBe(0);
    expect(result.stdout).toContain('Translation checks passed.');
  });

  test('status succeeds for fr and fails on stderr for unknown locale', () => {
    const ok = runMain(['status', 'fr']);
    expect(ok.exitCode, ok.stdout + ok.stderr).toBe(0);
    expect(ok.stdout).toContain('console:');

    const bad = runMain(['status', 'zz']);
    expect(bad.exitCode).toBe(1);
    expect(bad.stderr).toContain('ERROR zz is not registered in locales/manifest.json');
  });

  test('new reports validation errors on stderr and usage errors exit 2', () => {
    const invalid = runMain(['new', '../bad', 'Bad', 'es_ES']);
    expect(invalid.exitCode).toBe(1);
    expect(invalid.stderr).toContain('ERROR ');

    const usage = runMain(['check', '--strict']);
    expect(usage.exitCode).toBe(2);
    expect(usage.stderr).toContain('Usage:');

    const help = runMain(['--help']);
    expect(help.exitCode).toBe(0);
    expect(help.stdout).toContain('Usage:');
  });
});

describe('static mail translations', () => {
  for (const file of ['received.html', 'received.txt', 'support-email.html', 'support-email.txt', 'example-filled.html']) {
    test(`French ${file} preserves placeholders and layout`, () => {
      const english = readFileSync(join(ROOT, 'mail', file), 'utf8');
      const french = readFileSync(join(ROOT, 'mail', file.replace('.', '.fr.')), 'utf8');
      expect(sortedMarkers(french)).toEqual(sortedMarkers(english));
      expect(french).toContain('@itsbagelbot.com');
      for (const text of [english, french]) {
        expect(text).toContain('https://itsbagelbot.com');
      }
      if (file.endsWith('.html')) {
        expect(french).toContain('lang="fr"');
        expect(extractStartTags(french)).toEqual(extractStartTags(english));
      }
    });
  }

  test('HTML tag extractor ignores comments, raw text, and quoted brackets', () => {
    const html = '<!doctype html><!-- <div> --><style>a>b</style><div data-x="1>2"><BR/></div><script>if(a<b){}</script>';
    expect(extractStartTags(html)).toEqual(['style', 'div', 'br', 'script']);
    expect(extractStartTags('<p title="> <i>"><b></b><b></b></p><script>"<em>"</script>')).toEqual(['p', 'b', 'b', 'script']);
  });
});
