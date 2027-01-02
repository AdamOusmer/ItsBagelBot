// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export type ActionOk = { ok?: boolean; error?: string };

export function actionPayload<T = ActionOk>(result: unknown): T | undefined {
  const r = result as { type?: string; data?: T } | null;
  return r?.type === 'success' || r?.type === 'failure' ? r.data : undefined;
}

const SERVER_ERROR = 500;

type ActionReply = { type: string; status?: number; data?: Record<string, unknown> };

export function failureText({ type, status = SERVER_ERROR, data }: ActionReply, fallback: string): string {
  const reason = type === 'failure' && status < SERVER_ERROR ? data?.error : undefined;
  return typeof reason === 'string' ? reason : fallback;
}

export function toastFailure(
  toast: (kind: 'danger', text: string) => unknown
): (payload: ActionOk | null | undefined, fallback: string) => void {
  return (payload, fallback) => {
    toast('danger', payload?.error ?? fallback);
  };
}

export type AdminActionOk = ActionOk & { notice?: string; action?: { ok?: boolean; notice?: string } };

export function adminToastFailure(
  toast: (kind: 'danger', text: string) => unknown
): (payload: AdminActionOk | null | undefined, fallback: string) => void {
  return (payload, fallback) => {
    toast('danger', payload?.action?.notice ?? payload?.notice ?? payload?.error ?? fallback);
  };
}
