import { signal } from "@preact/signals";
import { type ComponentChildren, render } from "preact";
import { useEffect, useMemo, useRef, useState } from "preact/hooks";
import { cheer, daily, type Mood, today } from "./daily";
import { type Day, daysBetween, type Group, groups, type State, type Yarn } from "./days";
import { formatDay, formatMonth, formatTemp, type Language, language, setLanguage, t } from "./i18n";
import { prepare } from "./picture";
import { poses, Renata } from "./renata";
import "./style.css";

type Tab = "todo" | "days" | "blanket" | "colours";

const state = signal<State | undefined>(undefined);
const loggedOut = signal(false);
const failed = signal(false);
const busy = signal(false);
const undo = signal<string[]>([]);
const cheered = signal(0); // rows ticked off since the page opened: Renata reacts to each
let undoTimer: number | undefined;
const sending = signal<string | undefined>(undefined); // the date whose picture is on its way
const viewing = signal<string | undefined>(undefined); // the date whose picture is open
const notice = signal<string | undefined>(undefined);
let noticeTimer: number | undefined;

async function call(path: string, init?: RequestInit): Promise<boolean> {
  try {
    const res = await fetch(path, init);
    if (res.status === 401) {
      loggedOut.value = true;
      return false;
    }
    if (!res.ok) throw new Error(res.statusText);
    state.value = (await res.json()) as State;
    failed.value = false;
    return true;
  } catch {
    failed.value = true;
    return false;
  }
}

const load = () => call("/api/state");

async function tick(dates: string[], done: boolean): Promise<void> {
  if (busy.value) return;
  busy.value = true;
  const ok = await call("/api/ticks", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ dates, done }) });
  busy.value = false;
  if (!ok) return;
  clearTimeout(undoTimer);
  notice.value = undefined;
  undo.value = done ? dates : [];
  if (done) cheered.value++;
  undoTimer = window.setTimeout(() => (undo.value = []), 6000);
}

// At the bottom of the screen, where it shows however far the list is scrolled.
function tell(text: string): void {
  clearTimeout(noticeTimer);
  undo.value = [];
  notice.value = text;
  noticeTimer = window.setTimeout(() => (notice.value = undefined), 6000);
}

/** Sends a picture for a day, or removes the one it has. */
async function setPicture(date: string, file?: File): Promise<boolean> {
  if (busy.value) return false;
  busy.value = true;
  sending.value = date;
  notice.value = undefined;
  let problem: string | undefined;
  try {
    const body = file && await prepare(file).catch(() => undefined);
    if (file && !body) problem = t().pictureUnreadable;
    else if (!await call(`/api/days/${date}/picture`, body ? { method: "PUT", headers: { "Content-Type": "image/jpeg" }, body } : { method: "DELETE" })) {
      failed.value = false; // told here instead of at the top of the page
      problem = t().failed;
    }
  } finally {
    busy.value = false;
    sending.value = undefined;
  }
  if (problem && !loggedOut.value) tell(problem);
  return !problem;
}

const pictureUrl = (name: string, small = false): string => `/api/pictures/${name}${small ? "-small" : ""}.jpg`;

const yarnOf = (s: State, band: number): Yarn => s.yarns[band]!;
const totalDays = (s: State): number => daysBetween(s.start, s.end) + 1;

function range(yarns: Yarn[], i: number): string {
  const min = yarns[i]!.min;
  const max = yarns[i + 1]?.min;
  if (min === null) return t().below(max!);
  return max == null ? t().above(min) : t().between(min, max);
}

const Dot = ({ yarn }: { yarn: Yarn }) => <span class="dot" style={{ backgroundColor: yarn.hex }} />;

function Languages() {
  const button = (code: Language, name: string) => (
    <button type="button" lang={code} aria-pressed={language.value === code} onClick={() => setLanguage(code)}>{name}</button>
  );
  return <div class="languages" role="group" aria-label={t().language}>{button("en", "English")}{button("nl", "Nederlands")}</div>;
}

function Login() {
  const result = new URLSearchParams(location.search).get("login");
  // A plain form, posted to the server: that makes iOS offer to save the password.
  return (
    <main class="login">
      <div class="stripes" aria-hidden="true" />
      <h1>{t().title}</h1>
      <form method="post" action="/login">
        <label for="username">{t().username}</label>
        <input id="username" name="username" autocomplete="username" autocapitalize="none" autocorrect="off" spellcheck={false} required />
        <label for="password">{t().password}</label>
        <input id="password" name="password" type="password" autocomplete="current-password" required />
        {(result === "failed" || result === "wait") && (
          <p class="error" role="alert">{result === "wait" ? t().loginWait : t().loginFailed}</p>
        )}
        <button class="primary" type="submit">{t().login}</button>
      </form>
      <Languages />
    </main>
  );
}

function dates(group: Group): string {
  const first = group.days[0]!.date;
  const last = group.days.at(-1)!.date;
  return first === last ? formatDay(first) : `${formatDay(first)} – ${formatDay(last)}`;
}

function Empty({ title, children }: { title: string; children: ComponentChildren }) {
  return <div class="empty"><h1>{title}</h1>{children}</div>;
}

function Todo({ s }: { s: State }) {
  const [first, ...rest] = useMemo(() => groups(s.days), [s]);
  const done = s.days.filter((d) => d.done).length;
  const progress = t().progress(done, totalDays(s));

  if (s.days.length === 0) return <Empty title={t().notStarted}><p>{t().notStartedText(formatDay(s.start, "long"))}</p></Empty>;
  if (done === totalDays(s)) return <Empty title={t().finished}><p>{t().finishedText}</p></Empty>;
  if (!first) return <Empty title={t().caughtUp}><p>{t().caughtUpText}</p><p>{progress}</p></Empty>;

  const yarn = yarnOf(s, first.band);
  const count = first.days.length;
  return (
    <>
      <h1>{t().rowsWaiting(s.days.length - done)}</h1>
      <p class="progress">{progress}</p>
      <section class="next" aria-label={t().next}>
        <div class="swatch" style={{ backgroundColor: yarn.hex }} />
        <div class="body">
          <p class="kicker">{t().next}</p>
          <h2>{t().rows(count)} {yarn.name}</h2>
          <p>{dates(first)} · {yarn.code}</p>
          <div class="buttons">
            <button class="primary" type="button" disabled={busy.value} onClick={() => tick([first.days[0]!.date], true)}>{t().tickOne}</button>
            {count > 1 && (
              <button type="button" disabled={busy.value} onClick={() => tick(first.days.map((d) => d.date), true)}>{t().tickAll(count)}</button>
            )}
          </div>
        </div>
      </section>
      {rest.length > 0 && (
        <>
          <h2 class="list-title">{t().after}</h2>
          <ol class="list">
            {rest.map((group) => (
              <li key={group.days[0]!.date}>
                <Dot yarn={yarnOf(s, group.band)} />
                <span class="grow"><b>{t().rows(group.days.length)} {yarnOf(s, group.band).name}</b><small>{dates(group)}</small></span>
              </li>
            ))}
          </ol>
        </>
      )}
    </>
  );
}

// Opens the photo library or the camera of a phone.
function ChoosePicture({ date, label, class: name, children }: { date: string; label: string; class: string; children: ComponentChildren }) {
  return (
    <label class={`${name} ${sending.value === date ? "sending" : ""}`}>
      <input class="hidden" type="file" accept="image/*" aria-label={label} disabled={busy.value} onChange={(e) => {
        const input = e.currentTarget;
        const file = input.files?.[0];
        if (file) void setPicture(date, file).finally(() => (input.value = "")); // the same file can be tried again
      }} />
      {children}
    </label>
  );
}

const Camera = () => (
  <svg viewBox="0 0 24 24" aria-hidden="true">
    <path d="M4 7.5h3.2L9 5h6l1.8 2.5H20A1.5 1.5 0 0 1 21.5 9v9a1.5 1.5 0 0 1-1.5 1.5H4A1.5 1.5 0 0 1 2.5 18V9A1.5 1.5 0 0 1 4 7.5Z" />
    <circle cx="12" cy="13.2" r="3.6" />
  </svg>
);

/** The picture of a day, to open it, or a button to add one. */
function DayPicture({ day }: { day: Day }) {
  const date = formatDay(day.date, "long");
  if (!day.picture) return <ChoosePicture date={day.date} label={t().addPicture(date)} class="photo"><Camera /></ChoosePicture>;
  return (
    <button class="photo" type="button" aria-label={t().openPicture(date)} onClick={() => (viewing.value = day.date)}>
      <img src={pictureUrl(day.picture, true)} alt="" loading="lazy" />
    </button>
  );
}

function PictureView({ day }: { day: Day & { picture: string } }) {
  const dialog = useRef<HTMLDialogElement>(null);
  const date = formatDay(day.date, "long");
  useEffect(() => dialog.current!.showModal(), []);
  const remove = () => {
    if (confirm(t().removePictureSure)) void setPicture(day.date);
  };
  return (
    <dialog ref={dialog} class="picture" aria-label={date} onClose={() => (viewing.value = undefined)}>
      {/* Focus starts here, or it would on Remove. */}
      <h2 tabIndex={-1} autofocus>{date}</h2>
      <img key={day.picture} src={pictureUrl(day.picture)} alt={t().pictureOf(date)} />
      {notice.value && <p class="error" role="alert">{notice.value}</p>}
      <div class="buttons">
        <button type="button" disabled={busy.value} onClick={remove}>{t().removePicture}</button>
        <ChoosePicture date={day.date} label={t().replacePicture} class="button">{t().replacePicture}</ChoosePicture>
        <button class="primary" type="button" onClick={() => dialog.current!.close()}>{t().close}</button>
      </div>
    </dialog>
  );
}

function Days({ s }: { s: State }) {
  const months = useMemo(() => {
    const out: { month: string; days: Day[] }[] = [];
    for (const day of [...s.days].reverse()) {
      const month = day.date.slice(0, 7);
      if (out.at(-1)?.month === month) out.at(-1)!.days.push(day);
      else out.push({ month, days: [day] });
    }
    return out;
  }, [s]);

  return (
    <>
      <h1>{t().days}</h1>
      {s.days.length === 0 && <p>{t().noDays}</p>}
      {months.map(({ month, days }) => (
        <section key={month}>
          <h2 class="list-title month">{formatMonth(`${month}-01`)}</h2>
          <ul class="list">
            {days.map((day) => (
              <li key={day.date}>
                <label>
                  <Dot yarn={yarnOf(s, day.band)} />
                  <span class="grow"><b>{formatDay(day.date)}</b><small>{yarnOf(s, day.band).name}</small></span>
                  <span class="temp">{formatTemp(day.temp)}</span>
                  <input type="checkbox" checked={day.done} disabled={busy.value} onChange={(e) => {
                    const box = e.currentTarget;
                    const want = box.checked;
                    box.checked = day.done; // until the server has it
                    void tick([day.date], want);
                  }} />
                </label>
                <DayPicture day={day} />
              </li>
            ))}
          </ul>
        </section>
      ))}
    </>
  );
}

function Blanket({ s }: { s: State }) {
  const [picked, setPicked] = useState<string>();
  const total = totalDays(s);
  const rows = useMemo(() => {
    const out = new Array<Day | undefined>(total).fill(undefined);
    for (const day of s.days) out[daysBetween(s.start, day.date)] = day;
    return out;
  }, [s]);
  const day = s.days.find((d) => d.date === picked);

  const pick = (e: MouseEvent & { currentTarget: HTMLElement }) => {
    const box = e.currentTarget.getBoundingClientRect();
    setPicked(rows[Math.floor(((e.clientY - box.top) / box.height) * total)]?.date);
  };

  return (
    <>
      <h1>{t().blanket}</h1>
      <p class="picked" role="status">
        {day ? (
          <>
            <Dot yarn={yarnOf(s, day.band)} />
            <span class="grow"><b>{formatDay(day.date, "long")}</b> · {formatTemp(day.temp)} · {yarnOf(s, day.band).name} · {day.done ? t().done : t().notDone}</span>
            <DayPicture day={day} />
          </>
        ) : t().tapRow}
      </p>
      {/* The Days tab gives the same rows to a screen reader. */}
      <div class="blanket" aria-hidden="true" onClick={pick}>
        {rows.map((row, i) => (
          <div key={i} class={`${row?.done ? "made" : ""} ${row && row.date === picked ? "chosen" : ""}`}
            style={row && { backgroundColor: yarnOf(s, row.band).hex }} />
        ))}
      </div>
    </>
  );
}

// Which yarn goes with which temperature, warmest on top like a thermometer.
function Colours({ s }: { s: State }) {
  return (
    <>
      <h1>{t().colours}</h1>
      <p class="progress">{t().coloursText}</p>
      <ul class="list colours">
        {s.yarns.map((yarn, i) => (
          <li key={yarn.code}>
            <div class="swatch" style={{ backgroundColor: yarn.hex }} />
            <span class="grow"><b>{range(s.yarns, i)}</b><small>{yarn.name} · {yarn.code}</small></span>
            <span class="temp">{t().rows(s.days.filter((d) => d.band === i).length)}</span>
          </li>
        )).reverse()}
      </ul>
    </>
  );
}

// Renata sits at the bottom of every screen, with one line a day.
function Company({ s }: { s: State }) {
  const date = today();
  const done = s.days.filter((d) => d.done).length;
  const mood: Mood | undefined = s.days.length === 0 || done === totalDays(s) ? undefined : done < s.days.length ? "waiting" : "caughtUp";
  return (
    <div class={`renata ${cheered.value ? "happy" : ""}`}>
      <Renata pose={daily(poses, date)} />
      <p class="says">{cheer(t().cheers, date, mood)}</p>
    </div>
  );
}

function App() {
  const [tab, setTab] = useState<Tab>("todo");

  useEffect(() => {
    const refresh = () => {
      if (document.visibilityState === "visible" && !loggedOut.value && !busy.value) void load();
    };
    void load();
    document.addEventListener("visibilitychange", refresh);
    return () => document.removeEventListener("visibilitychange", refresh);
  }, []);

  if (loggedOut.value) return <Login />;

  const s = state.value;
  const open = s?.days.find((d) => d.date === viewing.value);
  const tabButton = (name: Tab) => (
    <button type="button" aria-current={tab === name ? "page" : undefined} onClick={() => { setTab(name); undo.value = []; notice.value = undefined; scrollTo(0, 0); }}>{t()[name]}</button>
  );
  return (
    <>
      <main>
        {failed.value && <div class="error banner" role="alert">{t().failed} <button type="button" onClick={load}>{t().retry}</button></div>}
        {!s && !failed.value && <p class="center">{t().loading}</p>}
        {s && (
          <>
            {s.practice && <p class="note">{t().practice(Number(s.start.slice(0, 4)))}</p>}
            {tab === "todo" && <Todo s={s} />}
            {tab === "days" && <Days s={s} />}
            {tab === "blanket" && <Blanket s={s} />}
            {tab === "colours" && <Colours s={s} />}
            <footer>
              <Languages />
              <p>{s.lastBackup ? t().lastBackup(formatDay(s.lastBackup)) : t().noBackup}</p>
              <p><a href="https://open-meteo.com/">{t().source}</a></p>
              <form method="post" action="/logout"><button type="submit">{t().logout}</button></form>
            </footer>
            <Company key={cheered.value} s={s} />
          </>
        )}
      </main>
      {open?.picture && <PictureView key={open.date} day={{ ...open, picture: open.picture }} />}
      {notice.value && !open && <div class="toast notice" role="alert">{notice.value}</div>}
      {undo.value.length > 0 && (
        <div class="toast" role="status">
          <span>{t().ticked(undo.value.length)}</span>
          <button type="button" onClick={() => tick(undo.value, false)}>{t().undo}</button>
        </div>
      )}
      <nav>{tabButton("todo")}{tabButton("days")}{tabButton("blanket")}{tabButton("colours")}</nav>
    </>
  );
}

render(<App />, document.getElementById("app")!);
