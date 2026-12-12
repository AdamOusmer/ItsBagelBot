// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export interface QuoteView {
  number: number;
  text: string;
  added_by?: string;
  created_at: string;
}

export function upsertQuote(quotes: readonly QuoteView[], saved: QuoteView): QuoteView[] {
  return [...quotes.filter((quote) => quote.number !== saved.number), saved];
}
