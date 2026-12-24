// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { ImportDiagnostic } from './types';
import { CODE, warnDiag } from './validate';

const MAX_RESPONSE_LINE_BYTES = 500;
export const MAX_RESPONSE_LINES = 5;

const encoder = new TextEncoder();
const decoder = new TextDecoder();

export function canonicalizeResponse(
  raw: string,
  itemIndex: number
): { lines: string[]; diags: ImportDiagnostic[] } {
  raw = raw.replaceAll('\r\n', '\n').replaceAll('\r', '\n');

  const diags: ImportDiagnostic[] = [];
  const lines = raw
    .split('\n')
    .map((piece) => chatLine(piece, itemIndex, diags))
    .filter((line): line is string => line !== null);

  if (lines.length > MAX_RESPONSE_LINES) {
    const extra = lines.length - MAX_RESPONSE_LINES;
    diags.push(
      warnDiag(
        itemIndex,
        CODE.responseLineDropped,
        `${extra} response line(s) dropped past the ${MAX_RESPONSE_LINES}-line limit`
      )
    );
    lines.length = MAX_RESPONSE_LINES;
  }
  return { lines, diags };
}

function chatLine(piece: string, itemIndex: number, diags: ImportDiagnostic[]): string | null {
  const line = piece.trim();
  if (line === '') return null;
  const bytes = encoder.encode(line);
  if (bytes.length <= MAX_RESPONSE_LINE_BYTES) return line;
  const cut = truncateBytes(bytes, MAX_RESPONSE_LINE_BYTES);
  diags.push(
    warnDiag(
      itemIndex,
      CODE.responseTruncated,
      `response line cut from ${bytes.length} to ${cut.length} bytes (Twitch per-message limit)`
    )
  );
  return decoder.decode(cut);
}

function truncateBytes(bytes: Uint8Array, limit: number): Uint8Array {
  let cut = limit;
  while (cut > 0 && (bytes[cut] & 0xc0) === 0x80) cut--;
  return bytes.slice(0, cut);
}
