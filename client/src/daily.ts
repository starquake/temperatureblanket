import { daysBetween } from "./days";

/** Encouragements: some for any day, some that fit how far the rows are. */
export interface Cheers {
  any: string[];
  waiting: string[];
  caughtUp: string[];
}

export type Mood = "waiting" | "caughtUp";

const dayNumber = (date: string): number => daysBetween("2027-01-01", date);

/** Today in local time, as 2027-01-31. */
export function today(now = new Date()): string {
  const two = (n: number) => String(n).padStart(2, "0");
  return `${now.getFullYear()}-${two(now.getMonth() + 1)}-${two(now.getDate())}`;
}

/** The entry of a list for a date: the next one each day, round and round. */
export function daily<T>(list: readonly T[], date: string, n = dayNumber(date)): T {
  return list[((n % list.length) + list.length) % list.length]!;
}

/**
 * The line for a date. Four days out of five it comes from the lines for any
 * day, so it doesn't change when rows get ticked off; every fifth day it fits
 * the mood. Without a mood (not started, or finished) it is always the former.
 */
export function cheer(lines: Cheers, date: string, mood?: Mood): string {
  const n = dayNumber(date);
  if (!mood) return daily(lines.any, date);
  const turn = Math.floor((n + 1) / 5); // mood days so far, this one included
  return (((n % 5) + 5) % 5 === 4) ? daily(lines[mood], date, turn - 1) : daily(lines.any, date, n - turn);
}
