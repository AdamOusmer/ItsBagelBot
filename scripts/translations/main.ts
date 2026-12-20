#!/usr/bin/env bun
// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { resolve } from 'node:path';
import { parseArgs } from 'node:util';
import { check, expandLocales, status } from './checks.ts';
import { errorMessage } from './io.ts';
import { scaffold } from './scaffold.ts';

export const ROOT = resolve(import.meta.dir, '../..');

const USAGE = `Usage:
  bun scripts/translations/main.ts check [--strict LOCALE]... [--strict-catalogs LOCALE]... [--missing]
  bun scripts/translations/main.ts status <locale> [--keys]
  bun scripts/translations/main.ts new <locale> [name] [og-locale] [--name NAME] [--og-locale OG_LOCALE]

Commands:
  check   validate catalogs and report coverage
  status  list missing keys for one language, grouped by file
  new     create a partial language without overwriting existing work`;

export type Command =
  | { kind: 'help' }
  | { kind: 'check'; strict: string[]; strictCatalogs: string[]; showMissing: boolean }
  | { kind: 'status'; locale: string; showKeys: boolean }
  | { kind: 'new'; locale: string; name: string; ogLocale: string };

class CliUsageError extends Error {}

const parseOptions = { allowPositionals: true, strict: true } as const;
const help = { type: 'boolean', short: 'h' } as const;

function parseCheck(args: string[]): Command {
  const { values, positionals } = parseArgs({
    args,
    ...parseOptions,
    options: {
      help,
      strict: { type: 'string', multiple: true },
      'strict-catalogs': { type: 'string', multiple: true },
      missing: { type: 'boolean' },
    },
  });
  if (values.help) return { kind: 'help' };
  if (positionals.length > 0) throw new CliUsageError(`unexpected arguments: ${positionals.join(' ')}`);
  return {
    kind: 'check',
    strict: values.strict ?? [],
    strictCatalogs: values['strict-catalogs'] ?? [],
    showMissing: values.missing ?? false,
  };
}

function parseStatus(args: string[]): Command {
  const { values, positionals } = parseArgs({
    args,
    ...parseOptions,
    options: { help, keys: { type: 'boolean' } },
  });
  if (values.help) return { kind: 'help' };
  if (positionals.length !== 1) throw new CliUsageError('status requires exactly one locale argument');
  return { kind: 'status', locale: positionals[0], showKeys: values.keys ?? false };
}

function parseNew(args: string[]): Command {
  const { values, positionals } = parseArgs({
    args,
    ...parseOptions,
    options: {
      help,
      name: { type: 'string', default: '' },
      'og-locale': { type: 'string', default: '' },
    },
  });
  if (values.help) return { kind: 'help' };
  if (positionals.length < 1 || positionals.length > 3) {
    throw new CliUsageError('new requires a locale and optional name and og-locale arguments');
  }
  const [locale, name, ogLocale] = positionals;
  return { kind: 'new', locale, name: name || values.name, ogLocale: ogLocale || values['og-locale'] };
}

const parsers = new Map([
  ['check', parseCheck],
  ['status', parseStatus],
  ['new', parseNew],
]);

export function parseCommand([command, ...args]: string[]): Command {
  if (command === undefined) throw new CliUsageError('a command (check, status, or new) is required');
  if (command === '-h' || command === '--help') return { kind: 'help' };
  const parse = parsers.get(command);
  if (!parse) throw new CliUsageError(`unknown command: ${command}`);
  return parse(args);
}

export function runCli(argv: string[], root = ROOT): number {
  let command: Command;
  try {
    command = parseCommand(argv);
  } catch (error) {
    console.error(`ERROR ${errorMessage(error)}\n${USAGE}`);
    return 2;
  }
  if (command.kind === 'help') {
    console.log(USAGE);
    return 0;
  }
  try {
    if (command.kind === 'check') {
      return check({
        root,
        strict: expandLocales(root, command.strict),
        strictCatalogs: expandLocales(root, command.strictCatalogs),
        showMissing: command.showMissing,
      });
    }
    if (command.kind === 'status') {
      return status({ root, code: command.locale, showKeys: command.showKeys });
    }
    scaffold(root, command.locale, command.name, command.ogLocale);
    return 0;
  } catch (error) {
    console.error(`ERROR ${errorMessage(error)}`);
    return 1;
  }
}

if (import.meta.main) {
  process.exit(runCli(process.argv.slice(2)));
}
