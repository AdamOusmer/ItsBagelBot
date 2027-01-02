// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import {
  closeSync,
  constants,
  fstatSync,
  lstatSync,
  mkdirSync,
  openSync,
  readFileSync,
  readdirSync,
  writeFileSync,
  type Dirent,
  type Stats,
  type PathLike,
} from 'node:fs';
import { dirname, join, posix } from 'node:path';
import { parseJson, type JsonValue } from './json.ts';

const UTF8 = new TextDecoder('utf-8', { fatal: true, ignoreBOM: true });

export function errorMessage(error: unknown): string {
  return error instanceof Error ? error.message : String(error);
}

function errorCode(error: unknown) {
  return error instanceof Error && 'code' in error ? error.code : undefined;
}

export function splitExt(name: string): { stem: string; ext: string } {
  const ext = posix.extname(name);
  return { stem: ext ? name.slice(0, -ext.length) : name, ext };
}

export function lstatIfExists(path: PathLike): Stats | null {
  try {
    return lstatSync(path);
  } catch (error) {
    const code = errorCode(error);
    if (code === 'ENOENT' || code === 'ENOTDIR') return null;
    throw error;
  }
}

export function directoryStatus({ root, relative }: { root: string; relative: string }) {
  let path = root;
  for (const part of relative.split('/')) {
    path = join(path, part);
    const info = lstatIfExists(path);
    if (!info) return 'absent';
    if (info.isSymbolicLink()) return 'symlink';
    if (!info.isDirectory()) return 'absent';
  }
  return 'dir';
}

export function readDirSorted(dir: PathLike): Dirent[] {
  return readdirSync(dir, { withFileTypes: true }).sort((a, b) => a.name < b.name ? -1 : a.name > b.name ? 1 : 0);
}

export function readBytesNoFollow(path: PathLike): Buffer {
  let fd: number;
  try {
    fd = openSync(path, constants.O_RDONLY | constants.O_NOFOLLOW);
  } catch (error) {
    if (errorCode(error) === 'ELOOP') throw new Error('symlinks are not allowed');
    throw error;
  }
  try {
    if (!fstatSync(fd).isFile()) throw new Error('expected a regular file');
    return readFileSync(fd);
  } finally {
    closeSync(fd);
  }
}

export function readTextNoFollow(path: PathLike): string {
  return UTF8.decode(readBytesNoFollow(path));
}

export function readJson(path: PathLike, label = String(path)): JsonValue {
  try {
    return parseJson(readTextNoFollow(path));
  } catch (error) {
    throw new Error(`${label}: ${errorMessage(error)}`);
  }
}

export function writeTextNoFollow(path: string, content: string, exclusive: boolean): void {
  mkdirSync(dirname(path), { recursive: true });
  const flags = constants.O_WRONLY | constants.O_NOFOLLOW | (exclusive ? constants.O_CREAT | constants.O_EXCL : constants.O_TRUNC);
  const fd = openSync(path, flags, 0o644);
  try {
    writeFileSync(fd, content, 'utf8');
  } finally {
    closeSync(fd);
  }
}
