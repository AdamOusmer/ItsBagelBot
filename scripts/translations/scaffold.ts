// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { join } from 'node:path';
import { LOCALE, MANIFEST, MAX_LOCALE_LENGTH, TREE, keyPrefix, localeCodes, readCatalog } from './catalog.ts';
import { lstatIfExists, readJson, writeTextNoFollow } from './io.ts';
import { isPlainObject, setOwn, type JsonObject } from './json.ts';

const OG_LOCALE = /^[a-z]{2,3}_[A-Z]{2}$/;

function validateScaffold(code: string, name: string, ogLocale: string): void {
  if (!LOCALE.test(code)) {
    throw new Error(`Use a lowercase locale code such as es or pt-br (maximum ${MAX_LOCALE_LENGTH} characters).`);
  }
  if (!name.trim() || !OG_LOCALE.test(ogLocale)) {
    throw new Error('Supply the native language name and an Open Graph locale such as es_ES.');
  }
}

function requiredKeys(name: string, ogLocale: string): Record<string, Record<string, string>> {
  return {
    console: { 'lang.name': name },
    website: { 'lang.name': name, 'lang.ogLocale': ogLocale },
    docs: { 'lang.name': name },
  };
}

function prune(tree: JsonObject, prefix: string, wanted: Record<string, string>): JsonObject {
  const result: JsonObject = {};
  for (const [key, value] of Object.entries(tree)) {
    const fullKey = prefix ? `${prefix}.${key}` : key;
    const kept = isPlainObject(value)
      ? prune(value, fullKey, wanted)
      : Object.hasOwn(wanted, fullKey)
        ? wanted[fullKey]
        : undefined;
    if (kept !== undefined && (isPlainObject(kept) ? Object.keys(kept).length > 0 : Boolean(kept))) {
      setOwn(result, key, kept);
    }
  }
  return result;
}

function starterFiles(root: string, surface: string, wanted: Record<string, string>): [string, JsonObject][] {
  const english = readCatalog(root, 'en', surface);
  const owners = Object.keys(wanted)
    .map((key) => english.keys.get(key)?.[1])
    .filter((file) => file !== undefined);
  const files: [string, JsonObject][] = [];
  for (const relative of [...new Set(owners)].sort()) {
    const path = english.path(relative);
    const tree = readJson(join(root, path), path);
    if (!isPlainObject(tree)) continue;
    files.push([`${surface}/${relative}`, prune(tree, keyPrefix(relative), wanted)]);
  }
  return files;
}

export function scaffoldFiles(root: string, required: Record<string, Record<string, string>>): Record<string, JsonObject> {
  const entries = Object.entries(required).flatMap(([surface, wanted]) => starterFiles(root, surface, wanted));
  return Object.fromEntries(entries);
}

export function scaffold(root: string, code: string, name: string, ogLocale: string): void {
  validateScaffold(code, name, ogLocale);
  const codes = localeCodes(root);
  const folder = join(root, TREE, code);
  if (codes.includes(code) || lstatIfExists(folder) !== null) {
    throw new Error(`${code} already exists; no files changed. Edit its existing files in ${TREE}/${code}/ instead.`);
  }
  const files = scaffoldFiles(root, requiredKeys(name, ogLocale));
  const entries = Object.entries(files);
  for (const [relative, content] of entries) {
    writeTextNoFollow(join(folder, relative), `${JSON.stringify(content, null, 2)}\n`, true);
  }
  writeTextNoFollow(join(root, MANIFEST), `${JSON.stringify([...codes, code], null, 2)}\n`, false);
  console.log(`Created ${TREE}/${code}/ with ${entries.length} starter files and registered the locale. Missing text falls back to English.`);
  console.log(`Translate files from ${TREE}/en/ into the same paths under ${TREE}/${code}/. Leave out text you have not translated yet instead of copying English.`);
  console.log(`Run bun scripts/translations/main.ts status ${code} to see what is left. Guides, legal pages and documentation pages live elsewhere; see TRANSLATIONS.md.`);
}
