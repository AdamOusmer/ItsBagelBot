// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { UTIL_NAMES } from '../engine/pure';
import { lex, parseCond, type Token, type VarToken } from '../engine/tmpl';
import { unnest } from '../engine/tmpl-nest';
import { simpleLower, type Text } from './text';

export const ANY_KEPT_NAME = '';
const PERSON_MARK = '\u0000';
const NAME_MARK = 'name';
const PAYLOAD_TOKENS: ReadonlySet<Text> = new Set(['random', 'choice', ...UTIL_NAMES]);
const LOOKUP_TOKENS: ReadonlySet<Text> = new Set(['title', 'game', 'uptime', 'followage', 'accountage', 'points', 'watchtime']);
const NEVER_VIEWER_TOKENS: ReadonlySet<Text> = new Set(['counter', 'count', 'points', 'watchtime', 'event.name', 'event.reward', 'event.cost']);
const PERSON_TOKENS: ReadonlySet<Text> = new Set(['user', 'sender', 'user.id', 'userid', 'user.login', 'touser', 'target', 'event.user', 'event.login', 'event.user_id']);
const KEPT_TOKENS: ReadonlyMap<Text, Text> = new Map([
  ['local', 'local'],
  ['var', 'var'],
  ['viewervar', 'viewervar'],
  ['title', 'title'],
  ['event.title', 'title'],
  ['game', 'game'],
  ['event.category', 'game']
]);
const LEADING_SLASH = /^\s*\//m;
const SLASH_OPENING = /^\/+[a-z]/im;
const BARE_SLASH_END = /(?:^|\n)\/+$/;
const EMPTY_LINE_END = /(?:^|\n)$/;
const OPTION_BREAK = /[,|]/;
const LOGIN_DECORATION = /[@\s]/g;

function written(token: Token): Text[] {
  if (token.kind === 'literal') return [token.text];
  const cond = parseCond(token);
  if (cond) return [cond.then, cond.els];
  const payload = PAYLOAD_TOKENS.has(token.name) ? (token.payload ?? '').split(',') : [];
  return [...payload, token.fallback ?? ''];
}

type Writing = (token: Token) => Text[];

function nestedText(pieces: readonly Text[]): Text {
  const options = pieces.join(',').split(OPTION_BREAK);
  return [...options, lineSoFar(options)].join('\n');
}

const flatTokens = (text: Text, writing: Writing): Token[] => lex(unnest(text, (raws) => raws.map((raw) => nestedText(lex(raw).flatMap(writing)))));

const writes = (text: Text, writing: Writing, wanted: (piece: Text) => boolean): boolean => flatTokens(text, writing).flatMap(writing).some(wanted);

function typedIn(token: Token): Text[] {
  const out = written(token);
  if (token.kind === 'literal') return out;
  const cond = parseCond(token);
  if (cond) return [...out, cond.want ?? '', ...typedIn(cond.ref)];
  return LOOKUP_TOKENS.has(token.name) ? [...out, token.payload ?? ''] : out;
}

const namesIn = (token: Token): Text[] => (token.kind === 'var' && NEVER_VIEWER_TOKENS.has(token.name) ? [...typedIn(token), NAME_MARK] : typedIn(token));

const personsIn = (token: Token): Text[] => (token.kind === 'var' && PERSON_TOKENS.has(token.name) ? [PERSON_MARK] : written(token));

export const writesName = (text: Text): boolean => writes(text, namesIn, (piece) => piece.replace(LOGIN_DECORATION, '') !== '');

export const writesPerson = (text: Text): boolean => writes(text, personsIn, (piece) => piece.includes(PERSON_MARK));

function keptPayload(token: VarToken): Text {
  const payload = token.payload ?? '';
  const builtFromTokens = payload.includes('\n');
  return builtFromTokens ? ANY_KEPT_NAME : simpleLower(payload);
}

export function keptNames(text: Text): Text[] {
  const names: Text[] = [];
  const reading: Writing = (token) => {
    if (token.kind === 'var' && KEPT_TOKENS.has(token.name)) names.push(`${KEPT_TOKENS.get(token.name)}:${keptPayload(token)}`);
    return namesIn(token);
  };
  for (const token of flatTokens(text, reading)) reading(token);
  return names;
}

const choiceWithSlash = (token: Token): boolean => token.kind === 'var' && token.name === 'choice' && token.raw.includes('/');

function lineSoFar(readings: readonly Text[]): Text {
  if (readings.some((reading) => BARE_SLASH_END.test(reading))) return '/';
  return readings.some((reading) => EMPTY_LINE_END.test(reading)) ? '' : '-';
}

export function writesSlashCommand(text: Text): boolean {
  if (LEADING_SLASH.test(text)) return true;
  let line = '';
  for (const token of flatTokens(text, written)) {
    const readings = written(token).map((piece) => line + piece);
    if (choiceWithSlash(token) || readings.some((reading) => SLASH_OPENING.test(reading))) return true;
    line = lineSoFar(readings);
  }
  return false;
}
