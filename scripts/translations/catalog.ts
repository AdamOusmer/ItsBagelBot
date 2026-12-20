// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { Dirent } from 'node:fs';
import { join } from 'node:path';
import { directoryStatus, errorMessage, readDirSorted, readJson, splitExt } from './io.ts';
import { isPlainObject, type JsonObject, type JsonValue } from './json.ts';

const NAMED = /\{([A-Za-z_][A-Za-z_0-9.]*)\}/g;
const PRINTF = /%(?:\[[0-9]+\])?[+#0 -]*(?:[0-9]+|\*)?(?:\.(?:[0-9]+|\*))?[vTtbcdoOqxXUeEfFgGsp]/g;
export const LOCALE = /^[a-z]{2,3}(?:-[a-z0-9]{2,4})?$/;
export const MAX_LOCALE_LENGTH = 8;
export const NAME = /^[a-z][a-zA-Z0-9_]*$/;
export const NAME_RULE = 'names start with a lowercase letter and use only letters, digits and _, like timers or channel_points';
export const TREE = 'locales';
export const MANIFEST = `${TREE}/manifest.json`;
export const ROOT_FILES = new Set(['manifest.json', 'embed.go']);
export const IGNORED = new Set(['.DS_Store']);
export const MAX_LEAVES = 150;
const ARRAY_SURFACES = new Set(['console']);
const PRINTF_SURFACES = new Set(['chat']);
const FLAT_SURFACES = new Set(['chat']);
const NESTED_SURFACES = new Set(['console']);
export const EXTERNAL_SURFACES: Readonly<Record<string, string>> = { ui: 'ui/locales' };
export const EXTERNAL_INDEX = 'index.ts';

export type LeafValue = string | string[];
export type LeafMap = Record<string, LeafValue>;

interface Location {
  root: string;
  label: string;
}

export interface Catalog extends Location {
  surface: string;
  keys: Map<string, [LeafValue, string]>;
  files: string[];
  errors: string[];
  path(relative: string): string;
}

export interface Comparison {
  matched: Set<string>;
  unknown: number;
  errors: string[];
}

function isStringList(value: unknown): value is string[] {
  return Array.isArray(value) && value.every((item) => typeof item === 'string');
}

function entryLeaves(name: string, value: JsonValue): LeafMap {
  if (isPlainObject(value)) return flatten(value, name);
  if (typeof value === 'string' || isStringList(value)) return { [name]: value };
  throw new Error(`${name}: expected a string, string array, or object`);
}

function addEntry(leaves: Map<string, LeafValue>, name: string, value: JsonValue): void {
  for (const [path, leaf] of Object.entries(entryLeaves(name, value))) {
    if (leaves.has(path)) throw new Error(`${name}: ambiguous dotted key`);
    leaves.set(path, leaf);
  }
}

export function flatten(tree: unknown, prefix = ''): LeafMap {
  if (!isPlainObject(tree)) throw new Error(`${prefix || 'catalog'}: expected a JSON object`);
  const leaves = new Map<string, LeafValue>();
  for (const [key, value] of Object.entries(tree)) {
    const name = prefix ? `${prefix}.${key}` : key;
    addEntry(leaves, name, value);
  }
  return Object.fromEntries(leaves);
}

export function keyPrefix(relative: string): string {
  const parts = relative.replace(/\.json$/, '').split('/').filter(Boolean);
  if (parts.at(-1) === 'index') parts.pop();
  return parts.join('.');
}

function namedPlaceholders(text: string): Set<string> {
  return new Set([...text.matchAll(NAMED)].map((match) => match[1]));
}

function printfPlaceholders(text: string): string[] {
  return [...text.replaceAll('%%', '').matchAll(PRINTF)].map((match) => match[0]);
}

function placeholderErrors([source, target]: [string, string], usePrintf: boolean): string[] {
  const errors: string[] = [];
  if (source.trim() && !target.trim()) {
    errors.push('empty translation hides non-empty source text');
  }
  if (!Bun.deepEquals(namedPlaceholders(source), namedPlaceholders(target))) {
    errors.push('named placeholders differ from English');
  }
  if (usePrintf && !Bun.deepEquals(printfPlaceholders(source), printfPlaceholders(target))) {
    errors.push('printf placeholders differ in type or order');
  }
  return errors;
}

export function translationErrors(source: LeafValue, target: LeafValue, usePrintf = false): string[] {
  if (typeof source === 'string' && typeof target === 'string') {
    return placeholderErrors([source, target], usePrintf);
  }
  if (!Array.isArray(source) || !Array.isArray(target)) return ['translation changes the value type'];
  if (source.length !== target.length) return ['translation changes the array length'];
  return source.flatMap((item, index) =>
    placeholderErrors([item, target[index]], usePrintf).map((error) => `item ${index}: ${error}`),
  );
}

function validCodes(codes: JsonValue): codes is string[] {
  if (!isStringList(codes) || !codes.length) return false;
  return codes.every(code => LOCALE.test(code));
}

function directory({ root, label }: Location) {
  const status = directoryStatus({ root, relative: label });
  if (status === 'symlink') throw new Error(`${label}: symlinks are not allowed in the locales tree`);
  return status === 'dir';
}

export function localeCodes(root: string, manifest = MANIFEST): string[] {
  directory({ root, label: TREE });
  const codes = readJson(join(root, manifest), manifest);
  if (!validCodes(codes)) {
    throw new Error(`${manifest}: expected lowercase locale codes (maximum ${MAX_LOCALE_LENGTH} characters)`);
  }
  if (new Set(codes).size !== codes.length || !codes.includes('en')) {
    throw new Error(`${manifest}: English is required and codes must be unique`);
  }
  return codes;
}

export function englishSurfaces(root: string): string[] {
  const label = `${TREE}/en`;
  if (!directory({ root, label })) throw new Error(`${label}: the English reference folder is missing`);
  const surfaces = readDirSorted(join(root, label))
    .filter(entry => entry.isDirectory() && NAME.test(entry.name))
    .map(entry => entry.name);
  if (!surfaces.length) throw new Error(`${label}: add at least one surface folder, such as chat or console`);
  for (const [name, base] of Object.entries(EXTERNAL_SURFACES)) {
    if (directory({ root, label: `${base}/en` })) surfaces.push(name);
  }
  return surfaces;
}

function parentKeys(key: string): string[] {
  const parts = key.split('.');
  return parts.slice(0, -1).map((_, index) => parts.slice(0, index + 1).join('.'));
}

function branchErrors(catalog: Catalog): string[] {
  const errors: string[] = [];
  for (const [key, [, relative]] of catalog.keys) {
    for (const parent of parentKeys(key)) {
      const owner = catalog.keys.get(parent);
      if (owner) {
        errors.push(
          `${catalog.path(relative)}: key ${key} needs ${parent} to be a group, but ${catalog.path(owner[1])} defines ${parent} as text; rename one of them`,
        );
      }
    }
  }
  return errors;
}

function entryError(entry: Dirent, catalog: Catalog): string | undefined {
  if (entry.isSymbolicLink()) return 'symlinks are not allowed in the locales tree';
  if (entry.isDirectory()) return folderError(entry, catalog);
  const { stem, ext } = splitExt(entry.name);
  if (!entry.isFile() || ext !== '.json') return 'only .json files belong in the locales tree';
  if (!NAME.test(stem)) return `rename the file; ${NAME_RULE}`;
}

function folderError(entry: Dirent, { surface }: Catalog) {
  if (FLAT_SURFACES.has(surface)) {
    return `${surface} files cannot live in subfolders; keep them directly in ${surface}/ and use dotted keys`;
  }
  if (!NAME.test(entry.name)) return `rename the folder; ${NAME_RULE}`;
}

function walkCatalogFiles(catalog: Catalog, prefix = '') {
  for (const entry of readDirSorted(join(catalog.root, catalog.label, prefix))) {
    if (IGNORED.has(entry.name)) continue;
    const relative = join(prefix, entry.name);
    const error = entryError(entry, catalog);
    if (error) catalog.errors.push(`${catalog.path(relative)}: ${error}`);
    else if (entry.isDirectory()) walkCatalogFiles(catalog, relative);
    else addFile(catalog, relative);
  }
}

function fileErrors(tree: JsonObject, leaves: LeafMap, { surface }: Catalog): string[] {
  const errors: string[] = [];
  const entries = Object.entries(leaves);
  if (entries.length > MAX_LEAVES) {
    errors.push(`${entries.length} keys, over the limit of ${MAX_LEAVES} per file; split it into a folder with index.json plus one file per group`);
  }
  if (!ARRAY_SURFACES.has(surface)) errors.push(...invalidLists(leaves));
  if (FLAT_SURFACES.has(surface)) errors.push(...nestedGroups(tree));
  return errors;
}

function invalidLists(leaves: LeafMap) {
  return Object.entries(leaves)
    .filter(([, value]) => Array.isArray(value))
    .map(([key]) => `${key}: use a string; lists are only allowed in console files`);
}

function nestedGroups(tree: JsonObject) {
  return Object.entries(tree)
    .filter(([, value]) => isPlainObject(value))
    .map(([key]) => `${key}: chat files hold flat "key": "text" pairs; write nested keys with dots`);
}

function mergeLeaves(catalog: Catalog, leaves: LeafMap, relative: string): void {
  for (const [key, value] of Object.entries(leaves)) {
    const owner = catalog.keys.get(key);
    if (owner) {
      catalog.errors.push(
        `${catalog.path(relative)}: key ${key} is also defined in ${catalog.path(owner[1])}; keep each key in one file`,
      );
    } else {
      catalog.keys.set(key, [value, relative]);
    }
  }
}

function addFile(catalog: Catalog, relative: string) {
  const name = catalog.path(relative);
  catalog.files.push(relative);
  try {
    const tree = readJson(join(catalog.root, name), name);
    const leaves = flatten(tree, keyPrefix(relative));
    const problems = fileErrors(tree as JsonObject, leaves, catalog);
    catalog.errors.push(...problems.map(message => `${name}: ${message}`));
    mergeLeaves(catalog, leaves, relative);
  } catch (error) {
    const message = errorMessage(error);
    catalog.errors.push(message.startsWith(name + ':') ? message : `${name}: ${message}`);
  }
}

export function readCatalog(root: string, code: string, surface: string): Catalog {
  const label = Object.hasOwn(EXTERNAL_SURFACES, surface)
    ? `${EXTERNAL_SURFACES[surface]}/${code}` : `${TREE}/${code}/${surface}`;
  const catalog: Catalog = {
    root, label, surface, keys: new Map(), files: [], errors: [],
    path: relative => `${label}/${relative}`,
  };
  try {
    if (directory(catalog)) walkCatalogFiles(catalog);
  } catch (error) {
    catalog.errors.push(errorMessage(error));
  }
  if (NESTED_SURFACES.has(surface)) catalog.errors.push(...branchErrors(catalog));
  return catalog;
}

function placement(
  english: Catalog,
  target: Catalog,
  entry: { key: string; relative: string },
  orphans: Set<string>,
): { placed: boolean; errors: string[] } {
  const { key, relative } = entry;
  if (orphans.has(relative)) return { placed: false, errors: [] };
  const owner = english.keys.get(key);
  if (!owner) {
    return { placed: false, errors: [`${target.path(relative)}: unknown key ${key}; ${english.path(relative)} has no such key`] };
  }
  if (owner[1] !== relative) {
    return {
      placed: false,
      errors: [`${target.path(relative)}: ${key} belongs in ${target.path(owner[1])}, matching ${english.path(owner[1])}`],
    };
  }
  return { placed: true, errors: [] };
}

export function compare(english: Catalog, target: Catalog): Comparison {
  const englishFiles = new Set(english.files);
  const orphans = new Set(target.files.filter((file) => !englishFiles.has(file)));
  const errors = [...orphans]
    .sort()
    .map(
      (relative) =>
        `${target.path(relative)}: no English file at ${english.path(relative)}; use the same file paths as the English folder`,
    );
  const result: Comparison = { matched: new Set(), unknown: 0, errors };
  const usePrintf = PRINTF_SURFACES.has(english.surface);
  for (const [key, [value, relative]] of target.keys) {
    const status = placement(english, target, { key, relative }, orphans);
    result.errors.push(...status.errors);
    if (!status.placed) {
      result.unknown += 1;
      continue;
    }
    result.matched.add(key);
    for (const problem of translationErrors(english.keys.get(key)![0], value, usePrintf)) {
      result.errors.push(`${target.path(relative)}: ${key}: ${problem}`);
    }
  }
  return result;
}

export function missingByFile(english: Catalog, matched: Set<string>): Map<string, string[]> {
  const groups = new Map<string, string[]>();
  for (const [key, [, relative]] of english.keys) {
    if (matched.has(key)) continue;
    const group = groups.get(relative);
    if (group) group.push(key);
    else groups.set(relative, [key]);
  }
  return groups;
}
