// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export type AdminRole = 'moderator' | 'admin' | 'owner';

export interface AdminAcct {
  id: number;
  login: string;
  display_name: string;
  role: AdminRole;
  active: boolean;
  added_by: number;
  created_at: string;
}

export type RosterBundle = { staff: AdminAcct[]; degraded: boolean };
