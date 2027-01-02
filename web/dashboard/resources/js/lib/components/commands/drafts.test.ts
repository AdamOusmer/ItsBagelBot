// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import assert from 'node:assert/strict';
import { test } from 'node:test';
import { draftedNames, draftRef, draftSavePlan, loadDraft, rebaseDraft, removedAsNew, saveDraft, type CommandDraft } from './drafts.ts';

const draft: CommandDraft = {
  edit: true, originalName: 'hello', name: 'renamed', response: 'Unsaved changes',
  aliases: ['hi'], perm: 'everyone', cooldown: 0, user_cooldown: 0,
  allowed_user_id: '', bump_counter: '', stream_online_only: false, is_active: true
};
const live = { name: 'hello', response: 'Published', is_active: true, command_id: 42, revision: 3 };

test('an older edit draft requires confirmation against the version shown before saving a rename', () => {
  const original = structuredClone(draft);
  const row = { ...live };
  const plan = draftSavePlan(draft, row);
  row.revision++;
  if (typeof plan === 'string') assert.fail('expected a version to review');
  assert.deepEqual(plan, { command_id: 42, revision: 3 });
  assert.deepEqual(draft, original);
  assert.equal(draftSavePlan({ ...draft, ...plan }, row), 'save');
});

test('an unversioned edit cannot replace a missing, builtin or unversioned row', () => {
  for (const row of [undefined, { ...live, builtin: true }, { ...live, revision: 0 }, { ...live, command_id: undefined }]) {
    assert.equal(draftSavePlan(draft, row), 'unavailable');
  }
});

test('partial or invalid draft versions require review', () => {
  for (const version of [{ command_id: 42 }, { revision: 3 }, { command_id: 42, revision: 1.5 }]) {
    assert.deepEqual(draftSavePlan({ ...draft, ...version }, live), { command_id: 42, revision: 3 });
  }
});

test('an edit keeps its own revision for server conflict detection while new drafts need no version', () => {
  const edit = { ...draft, command_id: 18, revision: 7 };
  assert.equal(draftSavePlan(edit, live), 'save');
  assert.deepEqual([edit.command_id, edit.revision], [18, 7]);
  assert.equal(draftSavePlan({ ...draft, edit: false }), 'save');
});

test('edits made while saving keep their contents and use the confirmed identity after a rename or restore', () => {
  const edited = { ...draft, command_id: 27, revision: 7, name: 'next' };
  const saved = { ...live, name: 'renamed' };
  assert.deepEqual(rebaseDraft(edited, saved), { ...edited, originalName: 'renamed', command_id: 42, revision: 3 });
  assert.equal(edited.originalName, 'hello');
});

test('the text typed for a removed command can be saved as a new command', () => {
  const kept = removedAsNew({ ...draft, command_id: 42, revision: 3 });
  if (!kept) assert.fail('expected a new command draft');
  assert.deepEqual(kept, { ...draft, edit: false, originalName: '', command_id: undefined, revision: undefined });
  assert.equal(draftSavePlan(kept), 'save');
  assert.deepEqual(draftRef('board-a', kept), { board: 'board-a', name: '', edit: false });
});

test('an edit of a listed command and a new command are left as they are', () => {
  assert.equal(removedAsNew(draft, live), null);
  assert.equal(removedAsNew({ ...draft, edit: false, originalName: '' }), null);
});

test('a command draft is listed and opened only on its own board', () => {
  saveDraft(draftRef('board-a', draft), draft);
  assert.deepEqual([[...draftedNames('board-a')], [...draftedNames('board-b')]], [['hello'], []]);
  assert.equal(loadDraft(draftRef('board-a', draft))?.name, 'renamed');
  assert.equal(loadDraft(draftRef('board-b', draft)), null);
});
