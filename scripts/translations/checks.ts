// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { Dirent } from 'node:fs';
import { join } from 'node:path';
import {
  EXTERNAL_INDEX,
  EXTERNAL_SURFACES,
  IGNORED,
  MANIFEST,
  NAME_RULE,
  ROOT_FILES,
  TREE,
  compare,
  englishSurfaces,
  localeCodes,
  missingByFile,
  readCatalog,
  type Catalog,
} from './catalog.ts';
import { contentCoverage } from './coverage.ts';
import { directoryStatus, errorMessage, lstatIfExists, readDirSorted, readTextNoFollow } from './io.ts';

export type CoverageFn = (root: string, codes: string[], strict: string[], showMissing: boolean) => string[];

export interface CheckConfig {
  root: string;
  strict?: string[];
  showMissing?: boolean;
  strictCatalogs?: string[];
  coverage?: CoverageFn | null;
}

type LayoutSpec = { root: string; base: string; allowed: ReadonlySet<string>; nonDirError: string; codes: Set<string> };
type EntryCheck = { kind: 'skip' | 'locale' | 'unregistered'; errors: string[] };
type EntryRule = { match: (spec: LayoutSpec, entry: Dirent) => boolean; kind: EntryCheck['kind']; message?: (spec: LayoutSpec) => string };
type LayoutScan = { symlinked: boolean; valid: string[]; locales: string[]; errors: string[] };
type LocaleScope = { root: string; name: string; list: string[]; set: Set<string> };
type SurfaceRun = { run: CheckRun; surface: string; english: Catalog };
type StatusRequest = { root: string; code: string; showKeys: boolean };

type CheckRun = {
  root: string; codes: string[]; codeSet: Set<string>; targets: string[]; surfaces: string[];
  strict: string[]; strictCatalogSet: Set<string>; showMissing: boolean; coverage: CoverageFn | null;
};

const EXTERNAL_FILES = new Set([EXTERNAL_INDEX]);
const SYMLINK_ERROR = 'symlinks are not allowed in the locales tree';
const MANIFEST_ERROR = `locale absent from manifest; register it in ${MANIFEST} or remove the folder`;

const ENTRY_RULES: readonly EntryRule[] = [
  { match: (_, entry) => entry.isSymbolicLink(), kind: 'skip', message: () => SYMLINK_ERROR },
  { match: (_, entry) => IGNORED.has(entry.name), kind: 'skip' },
  { match: (spec, entry) => entry.isFile() && spec.allowed.has(entry.name), kind: 'skip' },
  { match: (_, entry) => !entry.isDirectory(), kind: 'skip', message: (spec) => spec.nonDirError },
  { match: (spec, entry) => !spec.codes.has(entry.name), kind: 'unregistered', message: () => MANIFEST_ERROR },
];

export function expandLocales(root: string, codes: string[]): string[] {
  if (!codes.includes('all')) return codes;
  const locales = localeCodes(root).filter((code) => code !== 'en');
  return [...new Set([...codes.filter((code) => code !== 'all'), ...locales])].sort();
}

function classifyEntry(spec: LayoutSpec, entry: Dirent): EntryCheck {
  const rule = ENTRY_RULES.find((item) => item.match(spec, entry));
  if (!rule) return { kind: 'locale', errors: [] };
  const errors = rule.message ? [`${spec.base}/${entry.name}: ${rule.message(spec)}`] : [];
  return { kind: rule.kind, errors };
}

function scanLayoutDir(spec: LayoutSpec): LayoutScan {
  const dir = join(spec.root, spec.base);
  if (directoryStatus({ root: spec.root, relative: spec.base }) === 'symlink') {
    return { symlinked: true, valid: [], locales: [], errors: [`${spec.base}: ${SYMLINK_ERROR}`] };
  }
  const scan: LayoutScan = { symlinked: false, valid: [], locales: [], errors: [] };
  for (const entry of readDirSorted(dir)) {
    const result = classifyEntry(spec, entry);
    scan.errors.push(...result.errors);
    if (result.kind === 'locale') scan.valid.push(entry.name);
    if (result.kind !== 'skip') scan.locales.push(entry.name);
  }
  return scan;
}

function localeEntryError(child: Dirent, scope: LocaleScope): string {
  if (child.isFile()) return `files belong inside a surface folder (${scope.list.join(', ')})`;
  if (scope.name === 'en') return `rename the surface folder; ${NAME_RULE}`;
  return `no English counterpart at ${TREE}/en/${child.name}; surfaces are ${scope.list.join(', ')}`;
}

function localeChildErrors(scope: LocaleScope): string[] {
  const label = `${TREE}/${scope.name}`;
  const errors: string[] = [];
  for (const child of readDirSorted(join(scope.root, label))) {
    if (child.isSymbolicLink()) {
      errors.push(`${label}/${child.name}: ${SYMLINK_ERROR}`);
      continue;
    }
    if (IGNORED.has(child.name)) continue;
    if (child.isDirectory() && scope.set.has(child.name)) continue;
    errors.push(`${label}/${child.name}: ${localeEntryError(child, scope)}`);
  }
  return errors;
}

function externalIndexErrors(spec: LayoutSpec, localeDirs: string[]): string[] {
  const indexPath = join(spec.root, spec.base, EXTERNAL_INDEX);
  const listed = lstatIfExists(indexPath)?.isFile() ? readTextNoFollow(indexPath) : '';
  return localeDirs
    .filter((name) => !listed.includes(`'${name}': {`))
    .map((name) => `${spec.base}/${name}: not loaded yet; run \`bun ui/scripts/gen-locales.mjs\` and commit ${spec.base}/${EXTERNAL_INDEX}`);
}

function externalLayoutErrors(spec: LayoutSpec): string[] {
  const scan = scanLayoutDir(spec);
  return scan.symlinked ? scan.errors : [...scan.errors, ...externalIndexErrors(spec, scan.locales)];
}

function layoutErrors(run: CheckRun): string[] {
  const list = run.surfaces.filter((surface) => !Object.hasOwn(EXTERNAL_SURFACES, surface));
  const set = new Set(list);
  const treeSpec: LayoutSpec = {
    root: run.root, base: TREE, allowed: ROOT_FILES, codes: run.codeSet,
    nonDirError: `only locale folders, manifest.json and embed.go belong directly in ${TREE}/`,
  };
  const tree = scanLayoutDir(treeSpec);
  if (tree.symlinked) return tree.errors;
  const errors = [...tree.errors];
  for (const name of tree.valid) errors.push(...localeChildErrors({ root: run.root, name, list, set }));
  for (const [surface, base] of Object.entries(EXTERNAL_SURFACES)) {
    if (!run.surfaces.includes(surface)) continue;
    const nonDirError = `only locale folders and ${EXTERNAL_INDEX} belong directly in ${base}/`;
    errors.push(...externalLayoutErrors({ ...treeSpec, base, allowed: EXTERNAL_FILES, nonDirError }));
  }
  return errors;
}

function printMissing(target: Catalog, missing: Map<string, string[]>): void {
  for (const [relative, keys] of missing) {
    for (const key of keys) console.log(`  MISSING ${target.path(relative)}: ${key}`);
  }
}

function localeChecks(ctx: SurfaceRun, code: string): string[] {
  const target = readCatalog(ctx.run.root, code, ctx.surface);
  const result = compare(ctx.english, target);
  const missing = missingByFile(ctx.english, result.matched);
  let count = 0;
  for (const keys of missing.values()) count += keys.length;
  console.log(`${ctx.surface.padEnd(8)} ${code.padEnd(8)} ${result.matched.size}/${ctx.english.keys.size} keys; ${count} missing; ${result.unknown} unknown`);
  if (ctx.run.showMissing) printMissing(target, missing);
  const errors = [...target.errors, ...result.errors];
  const required = ctx.run.strictCatalogSet.has(code) ? [...missing] : [];
  for (const [relative, keys] of required) {
    errors.push(`${target.path(relative)}: ${keys.length} missing (complete locale required)`);
  }
  return errors;
}

function surfaceChecks(run: CheckRun, surface: string): string[] {
  const english = readCatalog(run.root, 'en', surface);
  if (english.keys.size === 0) return [...english.errors, `${english.label}: English catalog must not be empty`];
  const unit = english.files.length === 1 ? 'file' : 'files';
  console.log(`${surface.padEnd(8)} ${'en'.padEnd(8)} ${english.keys.size} keys in ${english.files.length} ${unit} (reference)`);
  const ctx: SurfaceRun = { run, surface, english };
  return [...english.errors, ...run.targets.flatMap((code) => localeChecks(ctx, code))];
}

function loadCheckRun(config: CheckConfig): CheckRun | null {
  try {
    const { root, strict = [], strictCatalogs = [], showMissing = false } = config;
    const codes = localeCodes(root);
    const surfaces = englishSurfaces(root);
    const coverage = config.coverage === undefined ? contentCoverage : config.coverage;
    const targets = codes.filter((code) => code !== 'en');
    return {
      root, codes, codeSet: new Set(codes), targets, surfaces,
      strict, strictCatalogSet: new Set([...strict, ...strictCatalogs]), showMissing, coverage,
    };
  } catch (error) {
    console.log(`ERROR ${errorMessage(error)}`);
    return null;
  }
}

export function check(config: CheckConfig): number {
  const run = loadCheckRun(config);
  if (!run) return 1;
  const errors = [
    ...[...run.strictCatalogSet].sort().filter((code) => !run.codeSet.has(code)).map((code) => `unknown strict locale: ${code}`),
    ...layoutErrors(run),
    ...run.surfaces.flatMap((surface) => surfaceChecks(run, surface)),
  ];
  if (run.coverage) errors.push(...run.coverage(run.root, run.codes, run.strict, run.showMissing));
  for (const error of errors) console.log(`ERROR ${error}`);
  if (errors.length > 0) {
    console.log('Translation checks failed.');
    return 1;
  }
  console.log('Translation checks passed. Coverage counts entries/files, not translation quality or hardcoded UI text.');
  return 0;
}

function surfaceStatus(req: StatusRequest, surface: string): string[] {
  const english = readCatalog(req.root, 'en', surface);
  const target = req.code === 'en' ? english : readCatalog(req.root, req.code, surface);
  const result = compare(english, target);
  const missing = missingByFile(english, result.matched);
  const targetFiles = new Set(target.files);
  console.log(`${surface}: ${result.matched.size}/${english.keys.size} keys translated`);
  for (const [relative, keys] of missing) {
    const note = targetFiles.has(relative) ? '' : ' (new file)';
    console.log(`  ${target.path(relative)}: ${keys.length} missing${note}`);
    const keyLines = req.showKeys ? keys : [];
    for (const key of keyLines) console.log(`    ${key}`);
  }
  return [...target.errors, ...result.errors];
}

export function status(root: string, code: string, showKeys = false): number {
  if (!localeCodes(root).includes(code)) throw new Error(`${code} is not registered in ${MANIFEST}`);
  const req: StatusRequest = { root, code, showKeys };
  const problems = englishSurfaces(root).flatMap((surface) => surfaceStatus(req, surface));
  for (const problem of problems) console.log(`ERROR ${problem}`);
  return problems.length > 0 ? 1 : 0;
}
