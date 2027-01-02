// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export type NotificationScope = 'broadcast' | 'direct';
export type NotificationLevel = 'info' | 'success' | 'warning' | 'critical';

export interface NotificationWire {
  id: number;
  scope: NotificationScope;
  title: string;
  body: string;
  level: NotificationLevel;
  target_user_id?: number;
  created_by_login: string;
  created_at: string;
  expires_at?: string;
  read: boolean;
}
