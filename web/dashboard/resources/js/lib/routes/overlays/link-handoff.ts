// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

const links = new Map<number, string>();

export function handOffLink(id: number, url: string): void {
  links.set(id, url);
}

export function takeLink(id: number): string {
  const url = links.get(id) ?? '';
  links.delete(id);
  return url;
}
