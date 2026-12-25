// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export type BoardId = string;
type ItemName = string;

export function boardKey(name: ItemName, board: BoardId): string {
  return `${name}@${board}`;
}

export function boardItem(name: ItemName, board: BoardId) {
  const key = boardKey(name, board);
  function open<T>(use: (storage: Storage) => T): T | null {
    try {
      sessionStorage.removeItem(name);
      return use(sessionStorage);
    } catch {
      return null;
    }
  }
  return {
    read: () => open((storage) => storage.getItem(key)),
    write: (value: string) => open((storage) => storage.setItem(key, value)),
    remove: () => open((storage) => storage.removeItem(key))
  };
}
