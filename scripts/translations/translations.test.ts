// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { afterEach, describe, expect, test } from 'bun:test';
import { mkdirSync, mkdtempSync, readFileSync, readlinkSync, rmSync, symlinkSync, unlinkSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join } from 'node:path';
import {
  MANIFEST,
  MAX_LEAVES,
  compare,
  flatten,
  keyPrefix,
  localeCodes,
  readCatalog,
  translationErrors,
} from './catalog.ts';
import { check, expandLocales, status } from './checks.ts';
import { contentCoverage } from './coverage.ts';
import { readDirSorted, readJson } from './io.ts';
import { parseJson } from './json.ts';
import { parseCommand } from './main.ts';
import { scaffold } from './scaffold.ts';

const ENGLISH: Record<string, Record<string, unknown>> = {
  'chat/index.json': { ping: 'Pong after %s' },
  'chat/cmd.json': { added: '@{user} added {command}', 'err.missing': 'Missing %d of %s' },
  'console/commands.json': { title: 'Commands', row: { edit: 'Edit {name}' }, tips: ['One', 'Two'] },
  'console/admin/index.json': { title: 'Admin' },
  'console/admin/users.json': { pagerNext: 'Next {page}' },
  'console/lang.json': { label: 'Language', name: 'English' },
  'website/lang.json': { switch: 'Switch', name: 'English', ogLocale: 'en_US' },
  'website/hero.json': { title: 'Hello' },
  'docs/index.json': { title: 'Docs', 'lang.name': 'English' },
};

const FRENCH: Record<string, Record<string, unknown>> = {
  'chat/index.json': { ping: 'Pong après %s' },
  'chat/cmd.json': { added: '@{user} a ajouté {command}', 'err.missing': 'Il manque %d sur %s' },
  'console/commands.json': { title: 'Commandes', 'row.edit': 'Modifier {name}', tips: ['Un', 'Deux'] },
  'console/admin/index.json': { title: 'Administration' },
  'console/admin/users.json': { pagerNext: 'Suivant {page}' },
  'console/lang.json': { label: 'Langue', name: 'Français' },
  'website/lang.json': { switch: 'Changer', name: 'Français', ogLocale: 'fr_FR' },
  'website/hero.json': { title: 'Bonjour' },
  'docs/index.json': { title: 'Documentation', 'lang.name': 'Français' },
};

const UI_INDEX = "export const CATALOG_FILES = {\n  'en': {},\n  'fr': {},\n} as const;\n";

const directories: string[] = [];
afterEach(() => {
  for (const dir of directories.splice(0)) rmSync(dir, { recursive: true, force: true });
});

function temporaryTree() {
  const root = mkdtempSync(join(tmpdir(), 'bagel-translations-'));
  directories.push(root);
  function write(relative: string, content: string | Uint8Array | Record<string, unknown>) {
    const path = join(root, relative);
    mkdirSync(dirname(path), { recursive: true });
    const raw = typeof content === 'string' || content instanceof Uint8Array;
    writeFileSync(path, raw ? content : JSON.stringify(content));
    return path;
  }
  return { root, write };
}

function fixture() {
  const tree = temporaryTree();
  for (const [locale, catalog] of Object.entries({ en: ENGLISH, fr: FRENCH })) {
    for (const [file, entries] of Object.entries(catalog)) tree.write(`locales/${locale}/${file}`, entries);
  }
  tree.write(MANIFEST, '["en", "fr"]');
  tree.write('locales/embed.go', 'package locales\n');
  return tree;
}

function captureLog<T>(fn: () => T): { result: T; output: string } {
  const lines: string[] = [];
  const original = console.log;
  console.log = (...args: unknown[]) => {
    lines.push(args.map((arg) => String(arg)).join(' '));
  };
  try {
    return { result: fn(), output: lines.length > 0 ? `${lines.join('\n')}\n` : '' };
  } finally {
    console.log = original;
  }
}

function expectIncludesAll(output: string, messages: string[]): void {
  for (const message of messages) {
    expect(output).toContain(message);
  }
}

function snapshotFiles(dir: string, prefix = '', result = new Map<string, Buffer>()): Map<string, Buffer> {
  for (const entry of readDirSorted(dir)) {
    const rel = join(prefix, entry.name);
    const full = join(dir, entry.name);
    if (entry.isDirectory()) snapshotFiles(full, rel, result);
    if (entry.isSymbolicLink()) result.set(rel, Buffer.from(`symlink:${readlinkSync(full)}`));
    if (entry.isFile()) result.set(rel, readFileSync(full));
  }
  return result;
}

function expectCheckFails(
  root: string,
  messages: string[],
  options: { strict?: string[]; strictCatalogs?: string[]; showMissing?: boolean } = {},
): string {
  const { result, output } = captureLog(() => check({ root, ...options }));
  expect(result, output).toBe(1);
  expectIncludesAll(output, messages);
  return output;
}

describe('translation checks', () => {
  test('rejects duplicate, escaped duplicate, and __proto__ duplicate JSON keys', () => {
    expect(() => parseJson('{"hello":"a","hello":"b"}')).toThrow(/duplicate key 'hello'/);
    expect(() => parseJson('{"hello":"a","\\u0068ello":"b"}')).toThrow(/duplicate key 'hello'/);
    expect(() => parseJson('{"__proto__":"a","__proto__":"b"}')).toThrow(/duplicate key '__proto__'/);
    const parsed = parseJson('{"toString":"ok","__proto__":{"x":"1"}}') as Record<string, unknown>;
    expect(Object.hasOwn(parsed, 'toString')).toBe(true);
    expect(Object.hasOwn(parsed, '__proto__')).toBe(true);
    expect(({} as Record<string, unknown>).x).toBeUndefined();
  });

  test('rejects malformed JSON syntax and BOM', () => {
    for (const bad of ['', '   ', '{"a": 1,}', '[1,]', '{"a": "unterminated', '{"a": "\\q"}', '\uFEFF{}', '{} {}', '{"a": 01}']) {
      expect(() => parseJson(bad)).toThrow();
    }
  });

  test('named placeholders can move but cannot disappear', () => {
    expect(translationErrors('{user}: {count}', '{count} pour {user}')).toEqual([]);
    expect(translationErrors('{user}: {count}', '{count} pour {utilisateur}').length).toBeGreaterThan(0);
  });

  test('printf order and escaped percent signs', () => {
    expect(translationErrors('%s: %d (100%%)', '%s : %d (100%%)', true)).toEqual([]);
    expect(translationErrors('%%%s', 'valeur %%%s', true)).toEqual([]);
    expect(translationErrors('%%%%s', 'littéral %%%%s', true)).toEqual([]);
    expect(translationErrors('%[1]s %.1f', '%[1]s %.1f', true)).toEqual([]);
    expect(translationErrors('%s: %d', '%d : %s', true).length).toBeGreaterThan(0);
    expect(translationErrors('Save 10% today', 'Économisez 10 %', false)).toEqual([]);
  });

  test('arrays and empty values', () => {
    expect(translationErrors(['One', 'Two'], ['Un']).length).toBeGreaterThan(0);
    expect(translationErrors('Hello', '  ').length).toBeGreaterThan(0);
    expect(translationErrors('', '')).toEqual([]);
    expect(translationErrors('Hello', ['Bonjour']).length).toBeGreaterThan(0);
  });

  test('flatten handles nesting, prototype keys, and invalid leaves', () => {
    expect(flatten({ a: { b: 'B' } })).toEqual({ 'a.b': 'B' });
    const protoLeaf = flatten(parseJson('{"__proto__":"safe","toString":"ok"}'));
    expect(Object.hasOwn(protoLeaf, '__proto__')).toBe(true);
    expect(protoLeaf).toHaveProperty('toString', 'ok');
    expect(() => flatten('not-an-object')).toThrow();
    expect(() => flatten({ a: 42 })).toThrow();
    expect(() => flatten({ 'a.b': 'B', a: { b: 'Other' } })).toThrow(/ambiguous dotted key/);
  });

  test('keyPrefix follows the file path', () => {
    const expected: Record<string, string> = {
      'commands.json': 'commands',
      'admin/index.json': 'admin',
      'admin/users.json': 'admin.users',
      'index.json': '',
    };
    expect(Object.fromEntries(Object.keys(expected).map((path) => [path, keyPrefix(path)]))).toEqual(expected);
  });

  test('docs coverage rejects English staging copies', () => {
    const { root, write } = temporaryTree();
    write('web/docs/src/content/docs/index.md', 'English source');
    write('web/docs/src/content/docs/fr/index.md', 'English source');
    const staging = captureLog(() => contentCoverage(root, ['en', 'fr'], ['fr']));
    expect(staging.result.length).toBeGreaterThan(0);
    write('web/docs/src/content/docs/fr/index.md', 'Traduction française');
    const translated = captureLog(() => contentCoverage(root, ['en', 'fr'], ['fr']));
    expect(translated.result).toEqual([]);
  });

  test('legal coverage checks strict locales and rejects missing files', () => {
    const { root, write } = temporaryTree();
    write('web/marketing/src/content/legal/terms/en/01-intro.md', 'Terms');
    write('web/marketing/src/content/legal/terms/en/meta.json', '{}');
    write('web/marketing/src/content/legal/terms/fr/01-intro.md', 'Conditions');
    const missing = captureLog(() => contentCoverage(root, ['en', 'fr'], ['fr']));
    expect(missing.result).toEqual(['legal terms fr: missing meta.json']);
    const nonStrict = captureLog(() => contentCoverage(root, ['en', 'fr'], []));
    expect(nonStrict.result).toEqual([]);
    write('web/marketing/src/content/legal/terms/fr/meta.json', '{}');
    const complete = captureLog(() => contentCoverage(root, ['en', 'fr'], ['fr']));
    expect(complete.result).toEqual([]);
  });
});

describe('tree layout', () => {

  test('keys derive from paths, index files, nesting, and dots', () => {
    const { root } = fixture();
    const consoleCatalog = readCatalog(root, 'en', 'console');
    const chatCatalog = readCatalog(root, 'en', 'chat');
    const docsCatalog = readCatalog(root, 'en', 'docs');
    expect({
      console: [...consoleCatalog.keys.keys()],
      chat: [...chatCatalog.keys.keys()],
      docs: [...docsCatalog.keys.keys()],
    }).toEqual({
      console: ['admin.title', 'admin.users.pagerNext', 'commands.title', 'commands.row.edit', 'commands.tips', 'lang.label', 'lang.name'],
      chat: ['cmd.added', 'cmd.err.missing', 'ping'],
      docs: ['title', 'lang.name'],
    });
    expect(consoleCatalog.keys.get('commands.tips')).toEqual([['One', 'Two'], 'commands.json']);
  });

  test('complete tree passes strict and reports coverage', () => {
    const { result, output } = captureLog(() => check({ root: fixture().root, strict: ['fr'] }));
    expect(result, output).toBe(0);
    expectIncludesAll(output, [
      'console  fr       7/7 keys; 0 missing; 0 unknown',
      'console  en       7 keys in 4 files (reference)',
      'docs     en       2 keys in 1 file (reference)',
    ]);
  });

  test('dotted keys match nested English keys', () => {
    const { root } = fixture();
    const english = readCatalog(root, 'en', 'console');
    const french = readCatalog(root, 'fr', 'console');
    expect(compare(english, french).matched.has('commands.row.edit')).toBe(true);
  });

  test('partial locale warns but strict locale fails', () => {
    const { root } = fixture();
    unlinkSync(join(root, 'locales/fr/console/admin/users.json'));
    const partial = captureLog(() => check({ root, showMissing: true }));
    expect(partial.result, partial.output).toBe(0);
    expectIncludesAll(partial.output, [
      'console  fr       6/7 keys; 1 missing; 0 unknown',
      'MISSING locales/fr/console/admin/users.json: admin.users.pagerNext',
    ]);
    expectCheckFails(root, ['locales/fr/console/admin/users.json: 1 missing (complete locale required)'], { strict: ['fr'] });
  });

  test('registered locale without a folder is partial', () => {
    const { root, write } = fixture();
    write(MANIFEST, '["en", "fr", "es"]');
    expect(captureLog(() => check({ root })).result).toBe(0);
    expectCheckFails(root, ['locales/es/chat/cmd.json: 2 missing (complete locale required)'], { strict: ['es'] });
  });

  test('unregistered locale and unknown strict locale fail', () => {
    const { root, write } = fixture();
    write('locales/es/chat/cmd.json', {});
    expectCheckFails(root, ['locales/es: locale absent from manifest']);
    expectCheckFails(root, ['unknown strict locale: de'], { strict: ['de'] });
  });

  test('expandLocales expands all without en and deduplicates', () => {
    const { root, write } = fixture();
    write(MANIFEST, '["en", "fr", "es"]');
    expect(expandLocales(root, ['all', 'de', 'fr'])).toEqual(['de', 'es', 'fr']);
    expect(expandLocales(root, ['fr'])).toEqual(['fr']);
  });

  test('strictCatalogs requires catalogs but not long-form content', () => {
    const { root, write } = fixture();
    write('web/docs/src/content/docs/index.md', 'English docs page');
    const passing = captureLog(() => check({ root, strictCatalogs: ['fr'] }));
    expect(passing.result, passing.output).toBe(0);
    expect(passing.output).not.toContain('ERROR docs fr');
    unlinkSync(join(root, 'locales/fr/console/admin/users.json'));
    const output = expectCheckFails(root, ['locales/fr/console/admin/users.json: 1 missing (complete locale required)'], {
      strictCatalogs: ['fr'],
    });
    expect(output).not.toContain('ERROR docs fr');
  });

  test('manifest and embed.go are the only top-level files', () => {
    const { root, write } = fixture();
    write('locales/.DS_Store', '');
    expect(captureLog(() => check({ root })).result).toBe(0);
    write('locales/README.md', 'notes');
    expectCheckFails(root, ['locales/README.md: only locale folders, manifest.json and embed.go']);
  });

  test('locale folders hold only English surfaces', () => {
    const { root, write } = fixture();
    write('locales/fr/stray.json', {});
    write('locales/fr/emails/welcome.json', {});
    expectCheckFails(root, [
      'locales/fr/stray.json: files belong inside a surface folder',
      'locales/fr/emails: no English counterpart at locales/en/emails',
    ]);
  });

  test('only json files with simple names are allowed', () => {
    const { root, write } = fixture();
    write('locales/fr/console/.DS_Store', '');
    expect(captureLog(() => check({ root })).result).toBe(0);
    write('locales/fr/console/notes.txt', 'draft');
    write('locales/en/console/Bad-Name.json', {});
    write('locales/en/console/Admin Tools/list.json', { title: 'Tools' });
    expectCheckFails(root, [
      'locales/fr/console/notes.txt: only .json files belong in the locales tree',
      'locales/en/console/Bad-Name.json: rename the file',
      'locales/en/console/Admin Tools: rename the folder',
    ]);
  });
});

describe('tree rules', () => {

  test('file over the leaf cap fails and arrays count once', () => {
    const { root, write } = fixture();
    const english: Record<string, unknown> = Object.fromEntries(
      Array.from({ length: MAX_LEAVES - 1 }, (_, i) => [`k${i}`, 'Text']),
    );
    english.list = ['a', 'b', 'c'];
    write('locales/en/console/big.json', english);
    expect(captureLog(() => check({ root })).result).toBe(0);
    english.extra = 'One too many';
    write('locales/en/console/big.json', english);
    expectCheckFails(root, [`locales/en/console/big.json: ${MAX_LEAVES + 1} keys, over the limit of ${MAX_LEAVES}`]);
  });

  test('leaf cap applies to non-English files', () => {
    const { root, write } = fixture();
    const french = Object.fromEntries(Array.from({ length: MAX_LEAVES + 1 }, (_, i) => [`k${i}`, 'Texte']));
    write('locales/fr/website/hero.json', french);
    expectCheckFails(root, [`locales/fr/website/hero.json: ${MAX_LEAVES + 1} keys, over the limit`]);
  });

  test('non-English files must mirror English paths and keys', () => {
    const { root, write } = fixture();
    write('locales/fr/console/timers.json', { title: 'Minuteurs' });
    const output = expectCheckFails(root, ['locales/fr/console/timers.json: no English file at locales/en/console/timers.json']);
    expect(output).toContain('0 missing; 1 unknown');
  });

  test('unknown keys and misplaced keys point to the right file', () => {
    const { root, write } = fixture();
    write('locales/fr/console/admin/users.json', { pagerNext: 'Suivant {page}', pagerPrev: 'Précédent' });
    expectCheckFails(root, ['locales/fr/console/admin/users.json: unknown key admin.users.pagerPrev']);

    unlinkSync(join(root, 'locales/fr/console/admin/users.json'));
    write('locales/fr/console/admin/index.json', { title: 'Administration', 'users.pagerNext': 'Suivant {page}' });
    expectCheckFails(root, [
      'locales/fr/console/admin/index.json: admin.users.pagerNext belongs in locales/fr/console/admin/users.json',
    ]);
  });

  test('one full key is defined by one file', () => {
    const { root, write } = fixture();
    write('locales/en/console/admin.json', { title: 'Other admin' });
    const output = expectCheckFails(root, ['key admin.title is also defined in']);
    const line = output.split('\n').find((item) => item.includes('key admin.title is also defined in')) ?? '';
    expectIncludesAll(line, ['locales/en/console/admin.json', 'locales/en/console/admin/index.json']);
  });

  test('console key cannot be both text and a group', () => {
    const { root, write } = fixture();
    write('locales/en/console/admin/index.json', { title: 'Admin', users: 'Users' });
    expectCheckFails(root, [
      'locales/en/console/admin/users.json: key admin.users.pagerNext needs admin.users to be a group, but locales/en/console/admin/index.json defines admin.users as text',
    ]);
    write('locales/en/console/admin/index.json', { title: 'Admin' });
    write('locales/fr/console/commands.json', {
      title: 'Commandes',
      row: 'Ligne',
      'row.edit': 'Modifier {name}',
      tips: ['Un', 'Deux'],
    });
    expectCheckFails(root, ['locales/fr/console/commands.json: key commands.row.edit needs commands.row to be a group']);
  });

  test('flat surfaces allow a key beside its dotted children', () => {
    const { root, write } = fixture();
    write('locales/en/chat/index.json', { ping: 'Pong after %s', uptime: 'Live for %s' });
    write('locales/en/chat/uptime.json', { offline: 'Offline', unavailable: 'Unavailable' });
    write('locales/en/website/hero.json', { title: 'Hello', 'title.sub': 'World' });
    const { result, output } = captureLog(() => check({ root }));
    expect(result, output).toBe(0);
  });

  test('dotted and nested duplicates inside a file fail', () => {
    const { root, write } = fixture();
    write('locales/fr/console/commands.json', {
      title: 'Commandes',
      'row.edit': 'A {name}',
      row: { edit: 'B {name}' },
      tips: ['Un', 'Deux'],
    });
    expectCheckFails(root, ['locales/fr/console/commands.json: commands.row: ambiguous dotted key']);
  });

  test('invalid JSON, duplicate keys, invalid UTF-8, and invalid values name the file', () => {
    const { root, write } = fixture();
    write('locales/fr/website/hero.json', '{"title": "Bonjour",}');
    write('locales/fr/website/lang.json', '{"name": "A", "name": "B"}');
    write('locales/fr/docs/index.json', { title: 42 });
    write('locales/fr/chat/index.json', new Uint8Array([0xff, 0xfe]));
    expectCheckFails(root, [
      'locales/fr/website/hero.json: ',
      "locales/fr/website/lang.json: duplicate key 'name'",
      'locales/fr/docs/index.json: title: expected a string',
      'locales/fr/chat/index.json: ',
    ]);
  });

  test('placeholder damage and empty values fail', () => {
    const { root, write } = fixture();
    write('locales/fr/console/admin/users.json', { pagerNext: 'Suivant {pageNumber}' });
    write('locales/fr/chat/cmd.json', { added: '@{user} a ajouté {command}', 'err.missing': 'Il manque %s sur %d' });
    write('locales/fr/website/hero.json', { title: ' ' });
    expectCheckFails(root, [
      'locales/fr/console/admin/users.json: admin.users.pagerNext: named placeholders differ',
      'locales/fr/chat/cmd.json: cmd.err.missing: printf placeholders differ',
      'locales/fr/website/hero.json: hero.title: empty translation',
    ]);
  });

  test('arrays keep their length and stay in console', () => {
    const { root, write } = fixture();
    write('locales/fr/console/commands.json', {
      title: 'Commandes',
      row: { edit: 'Modifier {name}' },
      tips: ['Un'],
    });
    write('locales/en/website/hero.json', { title: 'Hello', items: ['a'] });
    expectCheckFails(root, [
      'locales/fr/console/commands.json: commands.tips: translation changes the array length',
      'locales/en/website/hero.json: hero.items: use a string; lists are only allowed in console files',
    ]);
  });

  test('chat files stay flat', () => {
    const { root, write } = fixture();
    write('locales/en/chat/loyalty.json', { points: { balance: 'Balance' } });
    write('locales/en/chat/mail/beta.json', { subject: 'Hi' });
    expectCheckFails(root, [
      'locales/en/chat/loyalty.json: points: chat files hold flat',
      'locales/en/chat/mail: chat files cannot live in subfolders',
    ]);
  });

  test('empty English surface fails', () => {
    const { root, write } = fixture();
    write('locales/en/docs/index.json', {});
    unlinkSync(join(root, 'locales/fr/docs/index.json'));
    expectCheckFails(root, ['locales/en/docs: English catalog must not be empty']);
  });
});

describe('ui library surface', () => {

  function uiFixture() {
    const { root, write } = fixture();
    write('ui/locales/en/status.json', { saving: 'Saving…', saved: 'Saved' });
    write('ui/locales/fr/status.json', { saving: 'Enregistrement…', saved: 'Enregistré' });
    write('ui/locales/index.ts', UI_INDEX);
    return { root, write };
  }

  test('ui catalog is checked like a surface', () => {
    const { result, output } = captureLog(() => check({ root: uiFixture().root, strict: ['fr'] }));
    expect(result, output).toBe(0);
    expectIncludesAll(output, ['ui       en       2 keys in 1 file (reference)', 'ui       fr       2/2 keys']);
  });

  test('ui files follow the same rules', () => {
    const { root, write } = uiFixture();
    write('ui/locales/fr/status.json', { saving: 'Enregistrement…', extra: 'x' });
    expectCheckFails(root, ['ui/locales/fr/status.json: unknown key status.extra']);
  });

  test('ui folder holds only registered locales and index.ts', () => {
    const { root, write } = uiFixture();
    write('ui/locales/de/status.json', { saved: 'Gespeichert' });
    write('ui/locales/notes.txt', 'x');
    expectCheckFails(root, [
      'ui/locales/de: locale absent from manifest',
      'ui/locales/notes.txt: only locale folders and index.ts belong directly in ui/locales/',
    ]);
  });

  test('ui locale missing from generated index fails', () => {
    const { root, write } = uiFixture();
    write('ui/locales/index.ts', "export const CATALOG_FILES = {\n  'en': {},\n} as const;\n");
    expectCheckFails(root, ['ui/locales/fr: not loaded yet; run `bun ui/scripts/gen-locales.mjs`']);
  });

  test('status lists ui files', () => {
    const { root } = uiFixture();
    unlinkSync(join(root, 'ui/locales/fr/status.json'));
    const { result, output } = captureLog(() => status({ root, code: 'fr' }));
    expect(result, output).toBe(0);
    expectIncludesAll(output, ['ui: 0/2 keys translated', '  ui/locales/fr/status.json: 2 missing (new file)']);
  });
});

describe('symlink safety', () => {

  test('rejects symlinked catalog files and directory loops without reading targets', () => {
    const { root, write } = fixture();
    const outside = temporaryTree();
    const secret = outside.write('secret.json', { leaked: 'nope' });
    symlinkSync(secret, join(root, 'locales/fr/console/secret.json'));
    symlinkSync(join(root, 'locales/fr/console'), join(root, 'locales/fr/console/loop'));
    const output = expectCheckFails(root, [
      'locales/fr/console/secret.json: symlinks are not allowed in the locales tree',
      'locales/fr/console/loop: symlinks are not allowed in the locales tree',
    ]);
    expect(output).not.toContain('leaked');
  });

  test('rejects symlinked manifest, locale directory, and ui index', () => {
    const { root, write } = fixture();
    const outside = temporaryTree();
    const extManifest = outside.write('manifest.json', '["en", "fr"]');
    unlinkSync(join(root, MANIFEST));
    symlinkSync(extManifest, join(root, MANIFEST));
    expectCheckFails(root, ['locales/manifest.json: symlinks are not allowed']);

    unlinkSync(join(root, MANIFEST));
    write(MANIFEST, '["en", "fr"]');
    symlinkSync(outside.root, join(root, 'locales/es'));
    write('ui/locales/en/status.json', { saved: 'Saved' });
    const extIndex = outside.write('index.ts', "export const CATALOG_FILES = { 'en': {} };\n");
    symlinkSync(extIndex, join(root, 'ui/locales/index.ts'));
    expectCheckFails(root, [
      'locales/es: symlinks are not allowed in the locales tree',
      'ui/locales/index.ts: symlinks are not allowed in the locales tree',
    ]);
  });

  test('rejects linked ancestors before discovering documentation', () => {
    const { root } = fixture();
    const outside = temporaryTree();
    outside.write('docs/src/content/docs/guide.md', 'Outside');
    symlinkSync(outside.root, join(root, 'web'));
    expectCheckFails(root, ['web/docs/src/content/docs: symlinks are not allowed']);
  });

  test('rejects symlinked docs and legal entries including intermediate dirs', () => {
    const { root, write } = fixture();
    const outside = temporaryTree();
    outside.write('page.md', 'outside');
    write('web/docs/src/content/docs/guide/intro.md', 'English guide');
    mkdirSync(join(root, 'web/docs/src/content/docs/fr'), { recursive: true });
    symlinkSync(outside.root, join(root, 'web/docs/src/content/docs/fr/guide'));
    write('web/marketing/src/content/legal/terms/en/01.md', 'Terms');
    mkdirSync(join(root, 'web/marketing/src/content/legal/terms/fr'), { recursive: true });
    symlinkSync(join(outside.root, 'page.md'), join(root, 'web/marketing/src/content/legal/terms/fr/01.md'));
    expectCheckFails(
      root,
      [
        'web/docs/src/content/docs/fr/guide: symlinks are not allowed',
        'web/marketing/src/content/legal/terms/fr/01.md: symlinks are not allowed',
      ],
      { strict: ['fr'] },
    );
  });
});

describe('status', () => {

  test('groups missing keys by file with and without --keys', () => {
    const { root, write } = fixture();
    unlinkSync(join(root, 'locales/fr/console/admin/users.json'));
    write('locales/fr/console/lang.json', { name: 'Français' });
    const summary = captureLog(() => status({ root, code: 'fr' }));
    expect(summary.result, summary.output).toBe(0);
    expectIncludesAll(summary.output, [
      'chat: 3/3 keys translated',
      'console: 5/7 keys translated',
      '  locales/fr/console/admin/users.json: 1 missing (new file)',
      '  locales/fr/console/lang.json: 1 missing\n',
    ]);
    expect(summary.output).not.toContain('lang.label');
    const detailed = captureLog(() => status({ root, code: 'fr', showKeys: true }));
    expect(detailed.output).toContain('  locales/fr/console/lang.json: 1 missing\n    lang.label\n');
  });

  test('reports problems and unknown codes', () => {
    const { root, write } = fixture();
    write('locales/fr/website/hero.json', '{');
    const { result, output } = captureLog(() => status({ root, code: 'fr' }));
    expect(result).toBe(1);
    expect(output).toContain('ERROR locales/fr/website/hero.json:');
    expect(() => status({ root, code: 'de' })).toThrow(/not registered/);
  });
});

describe('scaffold', () => {

  test('writes only required keys where English defines them', () => {
    const { root } = fixture();
    const { output } = captureLog(() => scaffold(root, 'es', 'Español', 'es_ES'));
    expect(output).toContain('Created locales/es/ with 3 starter files');
    expect(output).toContain('bun scripts/translations/main.ts status es');
    expect({
      'console/lang.json': readJson(join(root, 'locales/es/console/lang.json')),
      'docs/index.json': readJson(join(root, 'locales/es/docs/index.json')),
      'website/lang.json': readJson(join(root, 'locales/es/website/lang.json')),
    }).toEqual({
      'console/lang.json': { name: 'Español' },
      'docs/index.json': { 'lang.name': 'Español' },
      'website/lang.json': { name: 'Español', ogLocale: 'es_ES' },
    });
    expect(localeCodes(root)).toEqual(['en', 'fr', 'es']);
    expect(captureLog(() => check({ root })).result).toBe(0);
  });

  test('follows nested English files', () => {
    const { root, write } = fixture();
    unlinkSync(join(root, 'locales/en/console/lang.json'));
    unlinkSync(join(root, 'locales/fr/console/lang.json'));
    write('locales/en/console/index.json', { lang: { label: 'Language', name: 'English' } });
    captureLog(() => scaffold(root, 'es', 'Español', 'es_ES'));
    expect(readJson(join(root, 'locales/es/console/index.json'))).toEqual({ lang: { name: 'Español' } });
  });

  test('refuses registered, existing, or dangling-symlink languages', () => {
    const { root, write } = fixture();
    captureLog(() => scaffold(root, 'es', 'Español', 'es_ES'));
    write('locales/de/website/hero.json', { title: 'Hallo' });
    const before = snapshotFiles(root);
    for (const code of ['es', 'de']) {
      expect(() => scaffold(root, code, 'Other', 'es_ES')).toThrow(/already exists/);
    }
    expect(snapshotFiles(root)).toEqual(before);

    symlinkSync(join(root, 'does-not-exist'), join(root, 'locales/it'));
    expect(() => scaffold(root, 'it', 'Italiano', 'it_IT')).toThrow(/already exists/);
  });

  test('rejects bad codes and names', () => {
    const { root } = fixture();
    for (const [code, name, ogLocale] of [
      ['../bad', 'Bad', 'es_ES'],
      ['it', ' ', 'it_IT'],
      ['it', 'Italiano', 'italian'],
    ]) {
      expect(() => scaffold(root, code, name, ogLocale)).toThrow();
    }
  });

  test('new accepts positional and flag arguments', () => {
    for (const args of [
      ['Español', 'es_ES'],
      ['--name', 'Español', '--og-locale', 'es_ES'],
      ['Español', '--og-locale', 'es_ES'],
      ['Español', 'es_ES', '--name', 'Spanish', '--og-locale', 'es_MX'],
    ]) {
      expect(parseCommand(['new', 'es', ...args])).toEqual({
        kind: 'new',
        locale: 'es',
        name: 'Español',
        ogLocale: 'es_ES',
      });
    }
  });
});
