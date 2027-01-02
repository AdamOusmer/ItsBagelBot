// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { MessageKey } from './i18n/keys';

export function greetingKey(hour: number): MessageKey {
  if (hour < 4) return 'overview.greetingLateNight';
  if (hour < 12) return 'overview.greetingMorning';
  if (hour < 17) return 'overview.greetingAfternoon';
  return 'overview.greetingEvening';
}
