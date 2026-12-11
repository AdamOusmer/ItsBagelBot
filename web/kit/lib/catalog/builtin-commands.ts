// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { BUILTIN_COMMANDS as GENERATED_BUILTINS } from './builtin-commands.generated';
import type { BuiltinCommandDef } from './module-def';

export type { BuiltinCommandDef } from './module-def';
export const BUILTIN_COMMANDS: readonly BuiltinCommandDef[] = GENERATED_BUILTINS;

export function builtinDef(id: string): BuiltinCommandDef | undefined {
  return BUILTIN_COMMANDS.find((b) => b.id === id);
}

export const BUILTIN_NAMES: ReadonlySet<string> = new Set(BUILTIN_COMMANDS.map((b) => b.id));
