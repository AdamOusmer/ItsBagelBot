// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { IMPORT_SOURCES } from '@bagel/kit/importer/types';
import { boardItem, type BoardId } from '../board-storage.ts';
import type { ImportSnapshot } from './session.svelte';

const KEY = 'bb-welcome-import';
const SELECTION_KEY = 'bb-welcome-import-selection';

let retained: { board: BoardId; snap: ImportSnapshot } | null = null;

export function retainedSnapshot(board: BoardId): ImportSnapshot | null {
  return retained?.board === board ? retained.snap : null;
}

export function retainSnapshot(board: BoardId, snap: ImportSnapshot) {
  retained = { board, snap };
}

function isObject(v: unknown): v is Record<string, unknown> {
  return typeof v === 'object' && v !== null && !Array.isArray(v);
}

const objectOr = <T>(v: unknown, fallback: T): T => (isObject(v) ? (v as unknown as T) : fallback);

const sourceOf = (v: unknown): ImportSnapshot['source'] => IMPORT_SOURCES.find((source) => source === v) ?? '';

const stageOf = (v: unknown, stages: readonly string[]): string =>
  typeof v === 'string' && stages.includes(v) ? v : 'pick';

function snapshotFrom(v: Record<string, unknown>, stages: readonly string[]): ImportSnapshot {
  return {
    source: sourceOf(v.source),
    stage: stageOf(v.stage, stages),
    overwrite: v.overwrite === true,
    previewResult: objectOr<ImportSnapshot['previewResult']>(v.previewResult, null),
    commitResult: objectOr<ImportSnapshot['commitResult']>(v.commitResult, null),
    selected: objectOr<ImportSnapshot['selected']>(v.selected, {})
  };
}

export function parseSnapshot(raw: string | null, stages: readonly string[]): ImportSnapshot | null {
  if (!raw) return null;
  try {
    const v: unknown = JSON.parse(raw);
    return isObject(v) ? snapshotFrom(v, stages) : null;
  } catch {
    return null;
  }
}

export function loadSnapshot(board: BoardId, stages: readonly string[]): ImportSnapshot | null {
  const base = parseSnapshot(boardItem(KEY, board).read(), stages);
  const selection = boardItem(SELECTION_KEY, board).read();
  if (!base) return null;
  try {
    const sel = JSON.parse(selection ?? 'null') as unknown;
    if (isObject(sel)) {
      base.selected = (sel.selected as ImportSnapshot['selected']) ?? base.selected;
      base.overwrite = sel.overwrite === true;
    }
    return base;
  } catch {
    return null;
  }
}

export function saveSnapshot(board: BoardId, snap: ImportSnapshot) {
  retainSnapshot(board, snap);
  boardItem(KEY, board).write(JSON.stringify({ ...snap, selected: undefined, overwrite: undefined }));
  saveSelection(board, snap);
}

export function saveSelection(board: BoardId, snap: Pick<ImportSnapshot, 'selected' | 'overwrite'>) {
  boardItem(SELECTION_KEY, board).write(JSON.stringify({ selected: snap.selected, overwrite: snap.overwrite }));
}

export function clearSnapshot(board: BoardId) {
  retained = null;
  boardItem(KEY, board).remove();
  boardItem(SELECTION_KEY, board).remove();
}
