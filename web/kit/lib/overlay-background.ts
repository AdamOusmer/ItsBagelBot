// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export const swatches = ['#1A1A1D', '#173B3A', '#535286', '#853D55', '#F3E6CB'] as const;
export const GRADIENTS = ['linear', 'radial', 'conic', 'random'] as const;
export type ColorStop = { color: string; position: number };
export interface OverlayBackground {
  kind: 'solid' | 'cover' | (typeof GRADIENTS)[number];
  stops: ColorStop[];
  opacity: number;
  angle: number;
  seed: number;
  fade: number;
}

export const inRange = (value: number, min: number, max: number) => Number.isInteger(value) && Math.min(Math.max(value, min), max) === value;
export const overlayColor = /^#[0-9a-f]{6}$/i;

function validStop(stop: ColorStop, index: number, stops: ColorStop[]) {
  if (typeof stop?.color !== 'string' || !overlayColor.test(stop.color)) return false;
  const previous = stops[index - 1]?.position ?? -1;
  return inRange(stop.position, 0, 100) && stop.position > previous;
}

function validStops(bg: OverlayBackground) {
  if (!Array.isArray(bg.stops) || !bg.stops.every(validStop)) return false;
  if (bg.kind === 'solid') return bg.stops.length === 1;
  if (bg.kind === 'cover') return bg.stops.length === 0;
  return bg.stops.length >= 2 && GRADIENTS.includes(bg.kind);
}

export function validBackground(bg: OverlayBackground) {
  if (!validStops(bg)) return false;
  if (!inRange(bg.fade, 0, 100) || !inRange(bg.seed, 0, 4294967295)) return false;
  return inRange(bg.opacity, 0, 100) && inRange(bg.angle, 0, 360);
}

export function chatBackground(value: unknown): OverlayBackground | undefined {
  if (!value || typeof value !== 'object') return;
  const bg = value as OverlayBackground;
  if (bg.kind !== 'cover' && validBackground(bg)) return bg;
}
