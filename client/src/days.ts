export interface Yarn {
  name: string;
  code: string;
  hex: string;
  min: number | null;
}

export interface Day {
  date: string;
  temp: number;
  band: number;
  done: boolean;
  /** At /api/pictures/<picture>.jpg, and -small.jpg for in a list. */
  picture?: string;
}

export interface State {
  start: string;
  practice: boolean;
  end: string;
  yarns: Yarn[];
  days: Day[];
  lastBackup: string;
}

/** Rows to make one after the other in the same yarn. */
export interface Group {
  band: number;
  days: Day[];
}

const dayMs = 24 * 60 * 60 * 1000;

/** The number of days from one date to another. */
export const daysBetween = (from: string, to: string): number => Math.round((Date.parse(to) - Date.parse(from)) / dayMs);

/** The rows still to make, oldest first, with neighbours of one colour together. */
export function groups(days: Day[]): Group[] {
  const out: Group[] = [];
  for (const day of days) {
    if (day.done) continue;
    const last = out.at(-1);
    const previous = last?.days.at(-1);
    if (last && previous && last.band === day.band && daysBetween(previous.date, day.date) === 1) last.days.push(day);
    else out.push({ band: day.band, days: [day] });
  }
  return out;
}
