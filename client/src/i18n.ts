import { signal } from "@preact/signals";

// English is the default language. A translation has the same keys: TypeScript
// refuses a language that misses one.
const en = {
  title: "Temperature blanket",
  place: "De Bilt",
  todo: "To do",
  days: "Days",
  blanket: "Blanket",
  username: "Name",
  password: "Password",
  login: "Log in",
  logout: "Log out",
  loginFailed: "That name or password isn't right.",
  loginWait: "Too many attempts. Try again in 15 minutes.",
  rowsWaiting: (n: number) => (n === 1 ? "1 row to make" : `${n} rows to make`),
  progress: (done: number, total: number) => `${done} of ${total} rows done`,
  rows: (n: number) => (n === 1 ? "1 row" : `${n} rows`),
  next: "Next up",
  after: "After that",
  tickOne: "1 row done",
  tickAll: (n: number) => (n === 2 ? "Both done" : `All ${n} done`),
  caughtUp: "All caught up!",
  caughtUpText: "The next row appears tomorrow morning.",
  finished: "The blanket is finished!",
  finishedText: "Every day of the year has its row.",
  notStarted: "Not started yet",
  notStartedText: (date: string) => `The first row is for ${date}. It appears the morning after.`,
  ticked: (n: number) => (n === 1 ? "Row ticked off" : `${n} rows ticked off`),
  undo: "Undo",
  noDays: "No days yet.",
  done: "Done",
  notDone: "Not made yet",
  tapRow: "Tap the blanket to see which day a row is.",
  yarn: "Yarn",
  below: (max: number) => `below ${max}°`,
  between: (min: number, max: number) => `${min} to ${max}°`,
  above: (min: number) => `${min}° and up`,
  failed: "That didn't work. Check your connection and try again.",
  retry: "Try again",
  loading: "Loading…",
  lastBackup: (date: string) => `Last backup: ${date}`,
  noBackup: "No backup yet",
  source: "Weather data by Open-Meteo.com",
  practice: (year: number) => `Practising with ${year}. On 1 January the ${year + 1} blanket starts, with nothing ticked.`,
  language: "Language",
};

const nl: typeof en = {
  title: "Temperatuurdeken",
  place: "De Bilt",
  todo: "Te doen",
  days: "Dagen",
  blanket: "Deken",
  username: "Naam",
  password: "Wachtwoord",
  login: "Inloggen",
  logout: "Uitloggen",
  loginFailed: "Die naam of dat wachtwoord klopt niet.",
  loginWait: "Te veel pogingen. Probeer het over 15 minuten opnieuw.",
  rowsWaiting: (n) => (n === 1 ? "Nog 1 rij te maken" : `Nog ${n} rijen te maken`),
  progress: (done, total) => `${done} van de ${total} rijen af`,
  rows: (n) => (n === 1 ? "1 rij" : `${n} rijen`),
  next: "Nu aan de beurt",
  after: "Daarna",
  tickOne: "1 rij af",
  tickAll: (n) => (n === 2 ? "Allebei af" : `Alle ${n} af`),
  caughtUp: "Helemaal bij!",
  caughtUpText: "Morgenochtend staat de volgende rij klaar.",
  finished: "De deken is af!",
  finishedText: "Elke dag van het jaar heeft zijn rij.",
  notStarted: "Nog niet begonnen",
  notStartedText: (date) => `De eerste rij is voor ${date}. Die staat de ochtend erna klaar.`,
  ticked: (n) => (n === 1 ? "Rij afgevinkt" : `${n} rijen afgevinkt`),
  undo: "Ongedaan maken",
  noDays: "Nog geen dagen.",
  done: "Af",
  notDone: "Nog niet gemaakt",
  tapRow: "Tik op de deken om te zien welke dag een rij is.",
  yarn: "Wol",
  below: (max) => `onder ${max}°`,
  between: (min, max) => `${min} tot ${max}°`,
  above: (min) => `${min}° en meer`,
  failed: "Dat lukte niet. Controleer je verbinding en probeer het opnieuw.",
  retry: "Opnieuw proberen",
  loading: "Laden…",
  lastBackup: (date) => `Laatste back-up: ${date}`,
  noBackup: "Nog geen back-up",
  source: "Weergegevens van Open-Meteo.com",
  practice: (year: number) => `Oefenen met ${year}. Op 1 januari begint de deken van ${year + 1}, zonder vinkjes.`,
  language: "Taal",
};

const languages = { en, nl };
export type Language = keyof typeof languages;
const locales: Record<Language, string> = { en: "en-GB", nl: "nl-NL" };

function saved(): Language {
  try {
    return localStorage.getItem("language") === "nl" ? "nl" : "en";
  } catch {
    return "en"; // storage can be blocked
  }
}

export const language = signal<Language>(saved());

function apply(): void {
  document.documentElement.lang = language.value;
  document.title = t().title;
}

export function setLanguage(to: Language): void {
  language.value = to;
  apply();
  try {
    localStorage.setItem("language", to);
  } catch {
    // Not remembered, still switched.
  }
}

/** The texts in the chosen language. */
export const t = (): typeof en => languages[language.value];

/** A day such as 2027-01-31, written out. */
export function formatDay(date: string, style: "short" | "long" = "short"): string {
  const month = style === "long" ? "long" : "short";
  return new Intl.DateTimeFormat(locales[language.value], {
    weekday: style === "long" ? "long" : "short",
    day: "numeric",
    month,
    timeZone: "UTC",
  }).format(new Date(`${date}T00:00:00Z`));
}

export const formatMonth = (date: string): string =>
  new Intl.DateTimeFormat(locales[language.value], { month: "long", timeZone: "UTC" }).format(new Date(`${date}T00:00:00Z`));

export const formatTemp = (temp: number): string =>
  `${new Intl.NumberFormat(locales[language.value], { minimumFractionDigits: 1, maximumFractionDigits: 1 }).format(temp)}°`;

apply();
