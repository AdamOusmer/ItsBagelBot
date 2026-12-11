// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export type CampaignStatus = 'draft' | 'approved' | 'sending' | 'paused' | 'done';

export type CampaignContent = { subject: string; html: string; text: string };

export type CampaignWire = {
  id: number;
  name: string;
  revision: number;
  status: CampaignStatus;
  content: Record<string, CampaignContent> | null;
  created_by: string;
  created_at: string;
  approved_by?: string;
  approved_at?: string;
  sends: Record<string, number> | null;
};

export type CampaignAudience = { eligible: Record<string, number>; total: number };
