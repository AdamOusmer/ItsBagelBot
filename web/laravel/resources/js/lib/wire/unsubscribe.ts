// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

type MarketingStatus = 'none' | 'granted' | 'withdrawn';

export type LinkView =
  | { state: 'ready'; status: MarketingStatus; maskedEmail: string }
  | { state: 'invalid' }
  | { state: 'unavailable' };

export type UnsubscribePageData = Record<string, any> & { view: LinkView };
