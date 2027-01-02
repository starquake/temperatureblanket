import { signal } from "@preact/signals";

// English is the language when the browser asks for none of these. A translation has the same keys: TypeScript
// refuses a language that misses one.
const en = {
  title: "Temperature blanket",
  todo: "To do",
  days: "Days",
  blanket: "Blanket",
  colours: "Colours",
  coloursText: "The yarn for the mean temperature of a day.",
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
  below: (max: number) => `below ${max}°`,
  between: (min: number, max: number) => `${min} to ${max}°`,
  above: (min: number) => `${min}° and up`,
  addPicture: (date: string) => `Add a picture to ${date}`,
  openPicture: (date: string) => `Open the picture of ${date}`,
  pictureOf: (date: string) => `The picture of ${date}`,
  replacePicture: "Replace",
  removePicture: "Remove",
  removePictureSure: "Remove this picture? It can't be undone.",
  pictureUnreadable: "This browser can't read that picture. Try a JPEG or PNG.",
  close: "Close",
  failed: "That didn't work. Check your connection and try again.",
  retry: "Try again",
  loading: "Loading…",
  lastBackup: (date: string) => `Last backup: ${date}`,
  noBackup: "No backup yet",
  source: "Weather data by Open-Meteo.com",
  practice: (year: number) => `Practising with ${year}. On 1 January the ${year + 1} blanket starts, with nothing ticked.`,
  language: "Language",
  // What Renata the cat says, one a day (daily.ts). Never about being behind.
  cheers: {
    any: [
      "Every row is a day you kept.",
      "A whole year, one row at a time.",
      "I like sitting next to you while you work.",
      "This blanket is going to be so warm. I checked.",
      "Look how far it has come already.",
      "Today's colour suits you.",
      "No hurry. The yarn will wait, and so will I.",
      "Whatever the weather does, you turn it into something pretty.",
      "Every kind of weather gets its own colour.",
      "I'm proud of you. Purr.",
      "Small rows, big blanket.",
      "You make the weather soft.",
      "One day I will sleep on this. Thank you in advance.",
      "The colours look lovely together.",
      "A row a day is plenty.",
      "Your hands know what they're doing.",
      "I'll guard the yarn. Mostly.",
      "It's nice to see you again.",
      "Each stripe remembers a day.",
      "Make yourself comfortable first. Then a row.",
      "Tea, yarn, cat. All you need.",
      "Resting is part of making.",
      "I think this will be a beautiful blanket.",
      "Just here to say: you're doing great.",
    ],
    waiting: [
      "A row is ready whenever you are.",
      "The next colour is waiting. It's a nice one.",
      "Pick a cosy spot. I'll come and sit with you.",
      "One row now, or a few later. Both are fine.",
      "The rows will keep. Take your time.",
      "Shall we do one together?",
    ],
    caughtUp: [
      "All caught up. Time for a nap, I'd say.",
      "Nothing to do but admire it.",
      "You're all caught up. I knew you would be.",
      "Up to date! Is your lap free?",
      "Done for today. Come and sit.",
      "All rows made. The yarn and I are resting.",
    ],
  },
};

const nl: typeof en = {
  title: "Temperatuurdeken",
  todo: "Te doen",
  days: "Dagen",
  blanket: "Deken",
  colours: "Kleuren",
  coloursText: "De wol bij de gemiddelde temperatuur van een dag.",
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
  below: (max) => `onder ${max}°`,
  between: (min, max) => `${min} tot ${max}°`,
  above: (min) => `${min}° en meer`,
  addPicture: (date) => `Foto toevoegen bij ${date}`,
  openPicture: (date) => `Foto van ${date} openen`,
  pictureOf: (date) => `De foto van ${date}`,
  replacePicture: "Vervangen",
  removePicture: "Verwijderen",
  removePictureSure: "Deze foto verwijderen? Dat kan niet ongedaan worden gemaakt.",
  pictureUnreadable: "Deze browser kan die foto niet lezen. Probeer een JPEG of PNG.",
  close: "Sluiten",
  failed: "Dat lukte niet. Controleer je verbinding en probeer het opnieuw.",
  retry: "Opnieuw proberen",
  loading: "Laden…",
  lastBackup: (date) => `Laatste back-up: ${date}`,
  noBackup: "Nog geen back-up",
  source: "Weergegevens van Open-Meteo.com",
  practice: (year: number) => `Oefenen met ${year}. Op 1 januari begint de deken van ${year + 1}, zonder vinkjes.`,
  language: "Taal",
  cheers: {
    any: [
      "Elke rij is een dag die je hebt bewaard.",
      "Een heel jaar, rij voor rij.",
      "Ik zit graag bij je als je bezig bent.",
      "Deze deken wordt heerlijk warm. Ik heb het getest.",
      "Kijk eens hoe ver je al bent.",
      "De kleur van vandaag staat je goed.",
      "Geen haast. De wol wacht wel, en ik ook.",
      "Wat het weer ook doet, jij maakt er iets moois van.",
      "Elk soort weer krijgt zijn eigen kleur.",
      "Ik ben trots op je. Prrr.",
      "Kleine rijen, grote deken.",
      "Jij maakt het weer zacht.",
      "Hier ga ik ooit op slapen. Alvast bedankt.",
      "De kleuren passen mooi bij elkaar.",
      "Eén rij per dag is ruim genoeg.",
      "Je handen weten precies wat ze doen.",
      "Ik pas op de wol. Meestal.",
      "Fijn dat je er weer bent.",
      "Elke streep onthoudt een dag.",
      "Ga eerst lekker zitten. Dan een rij.",
      "Thee, wol, kat. Meer heb je niet nodig.",
      "Uitrusten hoort ook bij het maken.",
      "Volgens mij wordt dit een prachtige deken.",
      "Ik kom alleen even zeggen: je doet het geweldig.",
    ],
    waiting: [
      "Er ligt een rij klaar, wanneer jij zover bent.",
      "De volgende kleur ligt klaar. Het is een mooie.",
      "Zoek een lekker plekje. Ik kom erbij zitten.",
      "Nu één rij, of straks een paar. Allebei prima.",
      "De rijen lopen niet weg. Neem de tijd.",
      "Zullen we er samen een doen?",
    ],
    caughtUp: [
      "Helemaal bij. Tijd voor een dutje, lijkt me.",
      "Niets meer te doen behalve bewonderen.",
      "Je bent helemaal bij. Dat wist ik wel.",
      "Helemaal bij! Is je schoot vrij?",
      "Klaar voor vandaag. Kom lekker zitten.",
      "Alle rijen af. De wol en ik rusten uit.",
    ],
  },
};

const languages = { en, nl };
export type Language = keyof typeof languages;
const locales: Record<Language, string> = { en: "en-GB", nl: "nl-NL" };

const known = (code: string | null | undefined): code is Language => code != null && Object.hasOwn(languages, code);

/** The first of the browser's languages, such as nl-BE, that the app speaks. */
export const fromBrowser = (preferred: readonly string[]): Language =>
  preferred.map((tag) => tag.toLowerCase().split("-")[0]).find(known) ?? "en";

// The one picked with the buttons, if any.
function saved(): Language | undefined {
  try {
    const code = localStorage.getItem("language");
    return known(code) ? code : undefined;
  } catch {
    return undefined; // storage can be blocked
  }
}

export const language = signal<Language>(saved() ?? fromBrowser(navigator.languages));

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
