// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export function createRevisionQueue(opened: number, onIdle: () => void) {
  let newest = opened;
  let waiting = 0;
  let last: Promise<void> = Promise.resolve();

  return {
    get opened() { return opened; },
    async turn(): Promise<(revision?: number) => void> {
      const previous = last;
      let release = () => {};
      last = new Promise((resolve) => (release = resolve));
      waiting++;
      await previous;
      return (revision = 0) => {
        if (revision === opened + 1) opened = revision;
        newest = Math.max(newest, revision);
        waiting--;
        release();
        if (!waiting) onIdle();
      };
    },
    load(revision: number): boolean {
      if (waiting || revision < newest) return false;
      opened = newest = revision;
      return true;
    }
  };
}
