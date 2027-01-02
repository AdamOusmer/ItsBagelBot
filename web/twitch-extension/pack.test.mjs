// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import assert from 'node:assert/strict';
import { existsSync, mkdtempSync, readFileSync, readdirSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join } from 'node:path';
import { after, test } from 'node:test';
import { fileURLToPath } from 'node:url';
import { pack } from './pack.mjs';

const root = dirname(fileURLToPath(import.meta.url));
const helper = 'https://extension-files.twitch.tv/helper/v1/twitch-ext.min.js';
const pages = ['panel.html', 'component.html', 'config.html'];
const out = mkdtempSync(join(tmpdir(), 'stream-pet-'));

pack(out);
after(() => rmSync(out, { recursive: true, force: true }));

const source = (name) => readFileSync(join(root, 'src', name), 'utf8');
const shared = (path) => JSON.parse(readFileSync(join(root, '../..', path), 'utf8'));
const catalog = JSON.parse(source('locales.json'));

test('every language has the same keys', () => {
  assert.deepEqual(Object.keys(catalog), ['en', 'de', 'es', 'fr', 'it', 'pt-br', 'ru']);
  const keys = Object.keys(catalog.en).sort();
  Object.entries(catalog).forEach(([lang, lines]) => assert.deepEqual(Object.keys(lines).sort(), keys, lang));
});

test('a line under the Bits snacks says in every language that the Twitch name shows on stream', () => {
  ['panel.html', 'component.html'].forEach((page) => {
    assert.match(source(page), /id="shelf"[^>]*><\/div>\s*<p class="note" data-text="bitsName"><\/p>/, page);
  });
  Object.entries(catalog).forEach(([lang, lines]) => assert.match(lines.bitsName, /Bits.*Twitch/, lang));
});

test('the helper is the first script on every page', () => {
  pages.forEach((page) => {
    const first = source(page).match(/<script[^>]*src="([^"]*)"/)?.[1];
    assert.equal(first, helper, page);
  });
});

test('no page has an inline script, handler or style', () => {
  const inline = [/<script(?![^>]*\ssrc=)/i, /\son[a-z]+\s*=/i, /\sstyle\s*=/i, /<style/i];
  pages.forEach((page) => {
    inline.forEach((pattern) => assert.doesNotMatch(source(page), pattern, page));
  });
});

function references(name) {
  const text = readFileSync(join(out, name), 'utf8');
  const found = text.matchAll(/(?:src="|href="|url\("|fetch\('|NOBODY = ')([^"']+)/g);
  return [...found].map((match) => match[1]).filter((path) => !/^https?:/.test(path));
}

test('the package holds everything the pages reference', () => {
  [...pages, 'pet.css', 'pet.js', 'config.js'].forEach((name) => {
    references(name).forEach((path) => assert.ok(existsSync(join(out, path)), `${name} -> ${path}`));
  });
});

test('the package names no animal, act or snack, so a new one needs no new version', () => {
  const { fields } = shared('internal/domain/overlays/testdata/widget-settings.json').kinds.pet;
  const { touch, acts, snacks } = shared('overlays/pet-menu.json');
  const animals = fields.find(({ key }) => key === 'animal').options;
  const names = [...animals, ...[touch, ...acts, ...snacks].map(({ id }) => id)];
  const named = new RegExp(`\\b(${names.join('|')})\\b`, 'i');
  readdirSync(out, { recursive: true })
    .filter((name) => /\.(html|css|js|json)$/.test(name))
    .forEach((name) => assert.doesNotMatch(readFileSync(join(out, name), 'utf8'), named, name));
});

test('the package holds nothing from dev', () => {
  const packed = readdirSync(out, { recursive: true });
  readdirSync(join(root, 'dev')).forEach((name) => assert.ok(!packed.includes(name), name));
});

test('no text holds an em dash', () => {
  const folders = ['.', 'src', 'dev'];
  const files = folders.flatMap((folder) => readdirSync(join(root, folder))
    .filter((name) => /\.(html|css|js|mjs|json|md)$/.test(name))
    .map((name) => join(root, folder, name)));
  files.forEach((file) => assert.ok(!readFileSync(file, 'utf8').includes('\u2014'), file));
});
