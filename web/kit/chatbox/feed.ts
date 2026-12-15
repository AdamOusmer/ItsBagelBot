// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export type Identity = { id?: string; login?: string; name?: string; color?: string };
export type Part = { t: 'text' | 'emote'; text?: string; id?: string };
type ChatFactBase = { v: 1; channel: string; event_id: string; at: string };
export type ChatMessageFact = ChatFactBase & {
  kind: 'chat';
  id: string;
  user: Identity & { id: string };
  badges?: string[];
  message?: { text?: string; parts?: Part[] };
};
export type ChatRemovalFact = ChatFactBase &
  ({ kind: 'message_deleted'; id: string } | { kind: 'user_cleared'; user: { id: string } } | { kind: 'chat_cleared' });
export type ChatFact = ChatMessageFact | ChatRemovalFact;
export type ChatBatch = { items: unknown[] };
export type FeedEvent = {
  id: string;
  kind: 'chat';
  at: string;
  user?: Identity;
  message?: ChatMessageFact['message'];
  badges?: string[];
  seq: number;
};
