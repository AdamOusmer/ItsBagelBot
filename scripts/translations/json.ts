// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export type JsonValue = string | number | boolean | null | JsonValue[] | JsonObject;
export type JsonObject = { [key: string]: JsonValue };

export function isPlainObject(value: unknown): value is JsonObject {
  return value !== null && typeof value === 'object' && !Array.isArray(value);
}

export function setOwn<T>(target: Record<string, T>, key: string, value: T): void {
  Object.defineProperty(target, key, { value, enumerable: true, configurable: true, writable: true });
}

export function parseJson(text: string): JsonValue {
  const value: JsonValue = JSON.parse(text);
  const objects: Set<string>[] = [];
  for (const [token, key] of text.matchAll(/("(?:[^"\\]|\\.)*")\s*:?|[{}]/g)) {
    if (token === '{') objects.push(new Set());
    if (token === '}') objects.pop();
    if (!key || !token.endsWith(':')) continue;
    const name: string = JSON.parse(key);
    const keys = objects.at(-1)!;
    if (keys.has(name)) throw new Error("duplicate key '" + name + "'");
    keys.add(name);
  }
  return value;
}
