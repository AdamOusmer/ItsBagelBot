// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export interface NotificationWire {
  id: number;
  scope: 'broadcast' | 'direct';
  title: string;
  body: string;
  level: 'info' | 'success' | 'warning' | 'critical';
  target_user_id?: number;
  created_by_login: string;
  created_at: string;
  expires_at?: string;
  read: boolean;
}
