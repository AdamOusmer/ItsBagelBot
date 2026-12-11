// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export interface AuditEntry {
  id: number;
  actor_id: number;
  actor_login: string;
  action: string;
  target?: string;
  detail?: string;
  ok: boolean;
  error?: string;
  created_at: string;
}

export interface AuditPage {
  entries: AuditEntry[];
  page: number;
  page_size: number;
  max_pages: number;
  has_more: boolean;
}

export type AuditPageResult = AuditPage & { error?: string };
