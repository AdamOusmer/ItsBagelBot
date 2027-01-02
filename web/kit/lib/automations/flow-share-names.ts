// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { ANY_KEPT_NAME, keptNames, writesName, writesPerson } from './flow-share-text';
import { simpleLower, type Text } from './text';
import type { Action, Params } from './types';

interface Kept {
  token: Text;
  name: unknown;
  texts: readonly Text[];
  reads?: readonly Text[];
}

type Feeds = ReadonlyMap<Text, readonly Text[]>;

export interface KeptNames {
  feeds: Feeds;
  read: ReadonlySet<Text>;
}

const ADDED_NUMBER = 'added';
const variableToken = (scope: unknown): Text => (scope === 'viewer' ? 'viewervar' : 'var');

const KEPT_BY = new Map<Text, (params: Params) => Kept>([
  ['var_set', ({ scope, name }) => ({ token: variableToken(scope), name, texts: ['value'] })],
  ['var_add', ({ scope, name }) => ({ token: variableToken(scope), name, texts: [], reads: [ADDED_NUMBER] })],
  ['text', ({ op, save_as }) => ({ token: 'local', name: save_as, texts: op === 'replace' ? ['input', 'arg2'] : ['input'] })],
  ['math', ({ save_as }) => ({ token: 'local', name: save_as, texts: ['expression'] })],
  ['set_title', () => ({ token: 'title', name: ANY_KEPT_NAME, texts: ['title'] })],
  ['set_game', () => ({ token: 'game', name: ANY_KEPT_NAME, texts: ['game'] })]
]);

const textIn = (params: Params | undefined, key: Text): Text => {
  const value = params?.[key];
  return typeof value === 'string' ? value : '';
};

const keptBy = ({ type, params }: Action): Kept | undefined => KEPT_BY.get(type)?.(params ?? {});

const namesOf = ({ token, name }: Kept): Text[] => [`${token}:${ANY_KEPT_NAME}`, `${token}:${simpleLower(String(name ?? ANY_KEPT_NAME))}`];

function feed(feeds: Map<Text, Text[]>, step: Action): void {
  const kept = keptBy(step);
  if (!kept) return;
  const reads = [...(kept.reads ?? []), ...kept.texts.flatMap((key) => keptNames(textIn(step.params, key)))];
  for (const name of namesOf(kept)) {
    const known = feeds.get(name) ?? [];
    for (const read of reads) known.push(read);
    feeds.set(name, known);
  }
}

const readByLogin = ({ params }: Action): Text[] => keptNames(textIn(params, 'login'));

function reachedNames(reads: readonly Text[], feeds: Feeds): ReadonlySet<Text> {
  const names = new Set(reads);
  for (const name of names) for (const read of feeds.get(name) ?? []) names.add(read);
  return names;
}

export function namesReadByLogins(steps: readonly Action[]): KeptNames {
  const feeds = new Map<Text, Text[]>();
  for (const step of steps) feed(feeds, step);
  return { feeds, read: reachedNames(steps.flatMap(readByLogin), feeds) };
}

export const targetsAddedNumber = (step: Action, { feeds }: KeptNames): boolean => reachedNames(readByLogin(step), feeds).has(ADDED_NUMBER);

export function namedTexts(step: Action, { read }: KeptNames): Text[] {
  const kept = keptBy(step);
  if (!kept || !namesOf(kept).some((name) => read.has(name))) return [];
  return kept.texts.filter((key) => writesName(textIn(step.params, key)));
}

export function comparedToOneViewer(params: Params): Text[] {
  const left = textIn(params, 'left');
  const right = textIn(params, 'right');
  const named: Text[] = [];
  if (writesName(left) && writesPerson(right)) named.push('left');
  if (writesName(right) && writesPerson(left)) named.push('right');
  return named;
}
