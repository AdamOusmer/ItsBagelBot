// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { actionFetch } from '@bagel/kit/inertia';
import type { OverlayDocument } from '@bagel/kit/overlay-document';

export type SaveConflict = { id: number; revision: number; document: unknown };
export type SaveReply =
  | { ok: true; revision: number; id: number; url?: string }
  | { ok: false; error: string; current?: SaveConflict };

const positiveInteger = (value: number): boolean => Number.isSafeInteger(value) && value > 0;

export async function postSave(id: number, doc: OverlayDocument, send: typeof actionFetch): Promise<SaveReply> {
  const body = new FormData();
  body.set('id', String(id));
  body.set('document', JSON.stringify(doc));
  const result = await send('?/save', body).catch(() => null);
  if (result?.type === 'success') {
    const { id, revision, url } = result.data ?? {};
    const savedId = Number(id);
    const savedRevision = Number(revision);
    if (!positiveInteger(savedId) || !positiveInteger(savedRevision)) return { ok: false, error: '' };
    return { ok: true, revision: savedRevision, id: savedId, url: typeof url === 'string' ? url : undefined };
  }
  const failure = result?.type === 'failure' ? result.data : undefined;
  const message = failure?.error;
  return { ok: false, error: typeof message === 'string' ? message : '', current: failure?.current as SaveConflict | undefined };
}
