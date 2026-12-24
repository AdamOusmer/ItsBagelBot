// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { CommandView, Perm } from '@bagel/kit/types';
import { boardKey, type BoardId } from '../../board-storage.ts';

export interface CommandDraft {
  command_id?: number;
  revision?: number;
  edit: boolean;
  name: string;
  originalName: string;
  aliases: string[];
  response: string;
  perm: Perm;
  cooldown: number;
  user_cooldown: number;
  allowed_user_id: string;
  bump_counter: string;
  stream_online_only: boolean;
  is_active: boolean;
  builtin?: boolean;
}

type CommandVersion = Required<Pick<CommandView, 'command_id' | 'revision'>>;

function validVersion(value: number | undefined): value is number {
  return Number.isSafeInteger(value) && (value ?? 0) > 0;
}

export function draftSavePlan(draft: CommandDraft, live?: CommandView): 'save' | 'unavailable' | CommandVersion {
  if (!draft.edit) return 'save';
  if (validVersion(draft.command_id) && validVersion(draft.revision)) return 'save';
  if (!live || live.builtin) return 'unavailable';
  if (!validVersion(live.command_id) || !validVersion(live.revision)) return 'unavailable';
  return { command_id: live.command_id, revision: live.revision };
}

export function rebaseDraft(current: CommandDraft, saved: CommandView): CommandDraft {
  return { ...current, edit: true, originalName: saved.name, command_id: saved.command_id, revision: saved.revision };
}

export function removedAsNew(draft: CommandDraft, live?: CommandView): CommandDraft | null {
  if (!draft.edit || live) return null;
  return { ...draft, edit: false, originalName: '', command_id: undefined, revision: undefined };
}

export interface DraftRef {
  board: BoardId;
  name: string;
  edit: boolean;
}

const DRAFT_NAME = 'bb-cmd-draft';
const LEGACY_PREFIX = 'bb-cmd-draft:';

export function draftRef(board: BoardId, draft: Pick<CommandDraft, 'originalName' | 'edit'>): DraftRef {
  return { board, name: draft.edit ? draft.originalName : '', edit: draft.edit };
}

export function draftKey(ref: DraftRef): string {
  return `${boardKey(DRAFT_NAME, ref.board)}:${ref.edit ? ref.name : 'new'}`;
}

export function discardLegacyDrafts(): void {
  try {
    const keys = Array.from({ length: sessionStorage.length }, (_, i) => sessionStorage.key(i));
    const legacy = keys.filter((key): key is string => key?.startsWith(LEGACY_PREFIX) === true);
    legacy.forEach((key) => sessionStorage.removeItem(key));
  } catch {}
}

type StoredDraft = Partial<Omit<CommandDraft, 'edit' | 'originalName' | 'builtin'>>;

const isString = (value: unknown): value is string => typeof value === 'string';
const isBoolean = (value: unknown): value is boolean => typeof value === 'boolean';
const isFiniteNumber = (value: unknown): value is number => typeof value === 'number' && Number.isFinite(value);
const isStringArray = (value: unknown): value is string[] => Array.isArray(value) && value.every(isString);
const isRecord = (value: unknown): value is Record<string, unknown> =>
  value !== null && typeof value === 'object' && !Array.isArray(value);

const STORED_FIELDS: Record<string, (value: unknown) => boolean> = {
  command_id: isFiniteNumber,
  revision: isFiniteNumber,
  name: isString,
  aliases: isStringArray,
  response: isString,
  perm: isString,
  cooldown: isFiniteNumber,
  user_cooldown: isFiniteNumber,
  allowed_user_id: isString,
  bump_counter: isString,
  stream_online_only: isBoolean,
  is_active: isBoolean
};

function parseStoredDraft(raw: string): StoredDraft | null {
  const decoded: unknown = JSON.parse(raw);
  if (!isRecord(decoded)) return null;
  const fields = Object.entries(decoded).filter(([key]) => Object.hasOwn(STORED_FIELDS, key));
  if (!fields.every(([key, value]) => STORED_FIELDS[key](value))) return null;
  return Object.fromEntries(fields) as StoredDraft;
}

export function loadDraft(ref: DraftRef): CommandDraft | null {
  flushDraft(ref);
  try {
    const raw = sessionStorage.getItem(draftKey(ref));
    if (!raw) return null;
    const stored = parseStoredDraft(raw);
    if (!stored) return null;
    return {
      edit: ref.edit,
      originalName: ref.name,
      name: ref.name,
      aliases: [],
      response: '',
      perm: 'everyone',
      cooldown: 0,
      user_cooldown: 0,
      allowed_user_id: '',
      bump_counter: '',
      stream_online_only: false,
      is_active: true,
      ...stored
    };
  } catch {
    return null;
  }
}

const WRITE_DELAY_MS = 300;

const pending = new Map<string, { draft: CommandDraft; timer: ReturnType<typeof setTimeout> }>();

let flushHooked = false;

function dropPending(key: string): void {
  const entry = pending.get(key);
  if (!entry) return;
  clearTimeout(entry.timer);
  pending.delete(key);
}

function flushKey(key: string): void {
  const entry = pending.get(key);
  if (!entry) return;
  dropPending(key);
  try {
    sessionStorage.setItem(key, JSON.stringify(entry.draft));
  } catch {}
}

export function flushDraft(ref: DraftRef): void {
  flushKey(draftKey(ref));
}

export function flushDrafts(): void {
  for (const key of Array.from(pending.keys())) flushKey(key);
}

function flushWhenLeaving(): void {
  if (flushHooked || typeof window === 'undefined') return;
  flushHooked = true;
  window.addEventListener('pagehide', flushDrafts);
  document.addEventListener('visibilitychange', () => {
    if (document.hidden) flushDrafts();
  });
}

export function saveDraft(ref: DraftRef, draft: CommandDraft | null): void {
  const key = draftKey(ref);
  dropPending(key);
  try {
    if (draft === null) sessionStorage.removeItem(key);
    else sessionStorage.setItem(key, JSON.stringify(draft));
  } catch {}
}

export function saveDraftSoon(ref: DraftRef, draft: CommandDraft): void {
  flushWhenLeaving();
  const key = draftKey(ref);
  dropPending(key);
  pending.set(key, { draft, timer: setTimeout(() => flushKey(key), WRITE_DELAY_MS) });
}

export function clearDraft(ref: DraftRef): void {
  saveDraft(ref, null);
}

export function hasDraft(ref: DraftRef): boolean {
  flushDraft(ref);
  try {
    return sessionStorage.getItem(draftKey(ref)) !== null;
  } catch {
    return false;
  }
}

export function draftedNames(board: BoardId): Set<string> {
  flushDrafts();
  const prefix = `${boardKey(DRAFT_NAME, board)}:`;
  const names = new Set<string>();
  try {
    for (let i = 0; i < sessionStorage.length; i++) {
      const key = sessionStorage.key(i);
      if (key?.startsWith(prefix)) names.add(key.slice(prefix.length));
    }
  } catch {}
  return names;
}

const CONTENT_FIELDS = [
  'edit',
  'originalName',
  'name',
  'response',
  'perm',
  'cooldown',
  'user_cooldown',
  'allowed_user_id',
  'bump_counter',
  'stream_online_only',
  'builtin'
] as const;

const sameList = (a: readonly string[], b: readonly string[]): boolean =>
  a.length === b.length && a.every((value, i) => value === b[i]);

export function draftsMatch(a: CommandDraft, b: CommandDraft, ignoreActive: boolean): boolean {
  if (!ignoreActive && !Object.is(a.is_active, b.is_active)) return false;
  return sameList(a.aliases, b.aliases) && CONTENT_FIELDS.every((field) => Object.is(a[field], b[field]));
}
