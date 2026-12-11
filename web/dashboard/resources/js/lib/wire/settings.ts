// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export type Platform = 'macos' | 'windows' | 'linux';

export type DelegationGrant = {
  token: string;
  sections: string[];
  delegate_login: string;
  consumed: boolean;
};

export type DeviceGrantView = {
  grantId: string;
  deviceId: string;
  deviceName: string;
  platform: Platform;
  createdAt: string;
  lastUsedAt: string | null;
  expiresAt: string;
};

export type NotificationWire = {
  id: number;
  scope: 'broadcast' | 'direct';
  title: string;
  body: string;
  level: 'info' | 'success' | 'warning' | 'critical';
  created_by_login: string;
  created_at: string;
  expires_at?: string;
  read: boolean;
};
