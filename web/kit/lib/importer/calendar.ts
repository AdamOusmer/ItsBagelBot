// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

interface CalendarDay {
  y: number;
  mo: number;
  d: number;
}

interface ClockTime {
  h: number;
  mi: number;
  s: number;
}

export function isRFC3339(s: string): boolean {
  const m = /^(\d{4})-(\d{2})-(\d{2})[Tt](\d{2}):(\d{2}):(\d{2})(\.\d+)?(?:[Zz]|[+-]\d{2}:\d{2})$/.exec(s);
  if (!m) return false;
  const day: CalendarDay = { y: +m[1], mo: +m[2], d: +m[3] };
  const time: ClockTime = { h: +m[4], mi: +m[5], s: +m[6] };
  return validCalendarDay(day) && validClock(time);
}

export function validCalendarDay(day: CalendarDay): boolean {
  if (day.d < 1) return false;
  const days = monthLength(day);
  if (days === null) return false;
  return day.d <= days;
}

function monthLength({ y, mo }: CalendarDay): number | null {
  if (mo < 1 || mo > 12) return null;
  const daysInMonth = [31, isLeapYear(y) ? 29 : 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31];
  return daysInMonth[mo - 1];
}

function isLeapYear(y: number): boolean {
  return (y % 4 === 0 && y % 100 !== 0) || y % 400 === 0;
}

export function validClock(time: ClockTime): boolean {
  return time.h <= 23 && time.mi <= 59 && time.s <= 60;
}
