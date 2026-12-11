// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export type SecretServiceId = 'users' | 'commands' | 'modules' | 'transactions' | 'notifications';

export type TokenSource = 'scoped' | 'missing';

export interface DbCredentialStatus {
  id: SecretServiceId;
  label: string;
  project: string;
  config: string;
  schema: string;
  expectedUserPrefix: string;
  dbUser: string;
  autoMigrate: string;
  canReadDoppler: boolean;
  tokenSource: TokenSource;
}
