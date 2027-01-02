// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { Dirent } from 'node:fs';
import { join } from 'node:path';
import { directoryStatus, lstatIfExists, readBytesNoFollow, readDirSorted, splitExt } from './io.ts';

const DOCS_DIR = 'web/docs/src/content/docs';
const LEGAL_DIR = 'web/marketing/src/content/legal';
const DOC_EXTENSIONS = new Set(['.md', '.mdx']);

type CoverageRun = { root: string; codeSet: Set<string>; targets: string[]; strictSet: Set<string>; showMissing: boolean };
type DirTarget = { root: string; relative: string };
type DirResult = { kind: 'dir'; path: string; entries: Dirent[] } | { kind: 'symlink'; error: string } | { kind: 'absent' };
type OpenDir = Extract<DirResult, { kind: 'dir' }>;
type ContentSpec = { relative: string; collect: (run: CoverageRun, dir: OpenDir) => string[] };
type DocScan = { dir: string; run: CoverageRun; english: string[]; symlinks: Set<string>; errors: string[] };
type WalkFrame = { scan: DocScan; dir: string; entries: Dirent[]; prefix: string };
type LegalDoc = { name: string; english: string[]; run: CoverageRun };

function openDir(target: DirTarget): DirResult {
  const path = join(target.root, target.relative);
  const kind = directoryStatus(target);
  if (kind === 'symlink') return { kind, error: `${target.relative}: symlinks are not allowed` };
  if (kind === 'absent') return { kind };
  return { kind: 'dir', path, entries: readDirSorted(path) };
}

function recordDocEntry(frame: WalkFrame, entry: Dirent): void {
  const relative = [frame.prefix, entry.name].filter(Boolean).join('/');
  if (entry.isSymbolicLink()) {
    frame.scan.symlinks.add(relative);
    frame.scan.errors.push(`${DOCS_DIR}/${relative}: symlinks are not allowed`);
    return;
  }
  if (entry.isDirectory()) {
    const dir = join(frame.dir, entry.name);
    walkDocs({ scan: frame.scan, dir, entries: readDirSorted(dir), prefix: relative });
    return;
  }
  if (!entry.isFile() || frame.scan.run.codeSet.has(relative.split('/')[0])) return;
  if (DOC_EXTENSIONS.has(splitExt(relative).ext)) frame.scan.english.push(relative);
}

function walkDocs(frame: WalkFrame): void {
  for (const entry of frame.entries) recordDocEntry(frame, entry);
}

function hasSymlinkPrefix(scan: DocScan, target: string): boolean {
  const parts = target.split('/');
  for (let end = 1; end <= parts.length; end += 1) {
    if (scan.symlinks.has(parts.slice(0, end).join('/'))) return true;
  }
  return false;
}

function isDocTranslated(locale: { scan: DocScan; code: string }, relative: string): boolean {
  const target = `${locale.code}/${relative}`;
  if (hasSymlinkPrefix(locale.scan, target)) return false;
  const targetPath = join(locale.scan.dir, target);
  if (!lstatIfExists(targetPath)?.isFile()) return false;
  return !readBytesNoFollow(targetPath).equals(readBytesNoFollow(join(locale.scan.dir, relative)));
}

function docLocaleErrors(scan: DocScan, code: string): string[] {
  const missing = scan.english.filter((relative) => !isDocTranslated({ scan, code }, relative));
  console.log(`docs pages ${code}: ${scan.english.length - missing.length}/${scan.english.length} translated files`);
  if (scan.run.showMissing) missing.forEach((relative) => console.log(`  MISSING ${DOCS_DIR}/${code}/${relative}`));
  if (missing.length > 0 && scan.run.strictSet.has(code)) {
    return [`docs ${code}: ${missing.length} untranslated pages (missing or identical to English)`];
  }
  return [];
}

function collectDocs(run: CoverageRun, docs: OpenDir): string[] {
  const scan: DocScan = { dir: docs.path, run, english: [], symlinks: new Set(), errors: [] };
  walkDocs({ scan, dir: docs.path, entries: docs.entries, prefix: '' });
  scan.english.sort();
  return [...scan.errors, ...run.targets.flatMap((code) => docLocaleErrors(scan, code))];
}

function readLegalEnglish(target: DirTarget): { ok: boolean; files: string[]; errors: string[] } {
  const en = openDir({ root: target.root, relative: `${target.relative}/en` });
  if (en.kind === 'symlink') return { ok: false, files: [], errors: [en.error] };
  if (en.kind === 'absent') return { ok: false, files: [], errors: [`${target.relative}/en: missing English directory`] };
  const files: string[] = [];
  const errors: string[] = [];
  for (const item of en.entries) {
    if (item.isSymbolicLink()) errors.push(`${target.relative}/en/${item.name}: symlinks are not allowed`);
    else if (item.isFile()) files.push(item.name);
  }
  return { ok: true, files, errors };
}

function scanLegalDir(dir: OpenDir, target: { label: string; names: string[] }): { missing: string[]; errors: string[] } {
  const missing: string[] = [];
  const errors: string[] = [];
  for (const name of target.names) {
    const stat = lstatIfExists(join(dir.path, name));
    if (!stat) {
      missing.push(name);
      continue;
    }
    if (stat.isSymbolicLink()) errors.push(`${target.label}/${name}: symlinks are not allowed`);
    if (!stat.isFile()) missing.push(name);
  }
  return { missing, errors };
}

function legalLocaleErrors(doc: LegalDoc, code: string): string[] {
  const label = `${LEGAL_DIR}/${doc.name}/${code}`;
  const opened = openDir({ root: doc.run.root, relative: label });
  let missing = doc.english;
  let errors: string[] = [];
  if (opened.kind === 'symlink') errors = [opened.error];
  if (opened.kind === 'dir') ({ missing, errors } = scanLegalDir(opened, { label, names: doc.english }));
  console.log(`legal ${doc.name} ${code}: ${doc.english.length - missing.length}/${doc.english.length} files`);
  if (missing.length > 0 && doc.run.strictSet.has(code)) {
    errors.push(`legal ${doc.name} ${code}: missing ${missing.join(', ')}`);
  }
  return errors;
}

function legalDocErrors(run: CoverageRun, entry: Dirent): string[] {
  if (entry.isSymbolicLink()) return [`${LEGAL_DIR}/${entry.name}: symlinks are not allowed`];
  if (!entry.isDirectory()) return [];
  const english = readLegalEnglish({ root: run.root, relative: `${LEGAL_DIR}/${entry.name}` });
  if (!english.ok) return english.errors;
  const doc: LegalDoc = { name: entry.name, english: english.files, run };
  return [...english.errors, ...run.targets.flatMap((code) => legalLocaleErrors(doc, code))];
}

const SPECS: readonly ContentSpec[] = [
  { relative: DOCS_DIR, collect: collectDocs },
  { relative: LEGAL_DIR, collect: (run, legal) => legal.entries.flatMap((entry) => legalDocErrors(run, entry)) },
];

function runSpec(run: CoverageRun, spec: ContentSpec): string[] {
  const opened = openDir({ root: run.root, relative: spec.relative });
  if (opened.kind === 'absent') return [];
  if (opened.kind === 'symlink') return [opened.error];
  return spec.collect(run, opened);
}

export function contentCoverage(root: string, codes: string[], strict: string[] = [], showMissing = false): string[] {
  const targets = codes.filter((code) => code !== 'en');
  const run: CoverageRun = { root, codeSet: new Set(codes), targets, strictSet: new Set(strict), showMissing };
  return SPECS.flatMap((spec) => runSpec(run, spec));
}
