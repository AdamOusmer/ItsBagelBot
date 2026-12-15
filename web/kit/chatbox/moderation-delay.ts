// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { ChatChange, ChatLine, ChatProjection } from './chat-projection';

type Pending = { due: number; line: ChatLine };

export class ModerationDelay {
  #pending: Pending[] = [];

  constructor(private readonly seconds: number) {}

  receive(change: ChatChange, chat: ChatProjection, now: number): void {
    if (change.reset) this.#pending = [];
    else if (change.removed) this.#pending = this.#pending.filter(({ line }) => !chat.hidden(line));
    const due = now + this.seconds * 1000;
    for (const line of change.added) this.#pending.push({ due, line });
  }

  get nextDue(): number | undefined {
    return this.#pending[0]?.due;
  }

  release(now: number): ChatLine[] | undefined {
    if (!this.#pending.length || this.#pending[0].due > now) return;
    let count = 1;
    while (count < this.#pending.length && this.#pending[count].due <= now) count++;
    return this.#pending.splice(0, count).map(({ line }) => line);
  }
}
