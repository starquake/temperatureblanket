import type { ComponentChildren } from "preact";

// Renata the cat, who keeps the maker company. The drawing is decoration only;
// what she says is ordinary text next to it. Everything that moves is a named
// group, animated in style.css.

export const poses = ["sit", "loaf", "lying", "shrimp", "bee"] as const;
export type Pose = (typeof poses)[number];

const tabby = "#9a7b5c";
const stripe = "#5b4636";
const dark = "#2e2226";

// The head is drawn around (60, 38) and moved into place for each pose.
function Head({ at, asleep }: { at?: string; asleep?: boolean }) {
  return (
    <g transform={at}>
      <g class="head">
        <path class="ear" d="M41 30 35 5l20 13ZM79 30 85 5 65 18Z" />
        <path d="M42 25 39 11l10 8ZM78 25 81 11l-10 8Z" fill="#f3b5b3" />
        <ellipse class="fur" cx="60" cy="38" rx="25" ry="20" />
        <g clip-path="url(#renata-face)">
          <path d="M56 14Q55 23 47 24.5 40 26 35 31L28 31 28 8Z" fill={tabby} />
          <ellipse cx="52" cy="21.5" rx="4.5" ry="4" fill="#e39a55" />
          <path d="M63 14Q63 28 68 34L75 44Q79 50 86 51L92 46 92 8Z" fill={tabby} />
          <path d="M44 18v5M70 19v7M76 21l-1 7M84 32l-4 3M86 39l-5 2" stroke={stripe} stroke-width="2" />
        </g>
        <ellipse class="ink" cx="60" cy="38" rx="25" ry="20" />
        {asleep ? (
          <path d="M44.5 40q4.5 3 9 0M66.5 40q4.5 3 9 0" stroke={dark} stroke-width="1.5" />
        ) : (
          <g class="eyes">
            <ellipse cx="49" cy="39" rx="5.5" ry="6" fill="#c8c456" />
            <ellipse cx="71" cy="39" rx="5.5" ry="6" fill="#c8c456" />
            <ellipse cx="49" cy="39" rx="2.7" ry="4.7" fill={dark} />
            <ellipse cx="71" cy="39" rx="2.7" ry="4.7" fill={dark} />
            <path d="M47.5 36.5h.01M69.5 36.5h.01" stroke="#fff" stroke-width="2" />
          </g>
        )}
        <path d="M57.3 46.5h5.4L60 49.5Z" fill="#ee959e" stroke="#ee959e" stroke-width="1.5" stroke-linejoin="round" />
        <path class="ink" d="M60 50v1.5q-3 3-6 .5M60 51.5q3 3 6 .5" />
        <path class="ink thin" d="M43 47l-12-2M43 50l-11 3M77 47l12-2M77 50l11 3" />
      </g>
      <path class="heart" d="M96 30c-3-5-10-1-6 4l6 6 6-6c4-5-3-9-6-4Z" fill="#f584a6" />
    </g>
  );
}

// A striped tail: the tabby length, its stripes, and the dark tip.
const Tail = ({ d, stripes, tip }: { d: string; stripes: string; tip: string }) => (
  <g class="tail" stroke-width="8">
    <path d={d} stroke={tabby} />
    <path d={stripes} stroke={stripe} stroke-width="2" />
    <path d={tip} stroke={dark} />
  </g>
);

const Body = ({ children }: { children: ComponentChildren }) => <g class="body">{children}</g>;

const sitting = "M60 50C40 50 32 80 30 98c-1 12 8 16 30 16s31-4 30-16C88 80 80 50 60 50Z";
const sitTail = <Tail d="M91 103Q78 110 60 104" stripes="M85 106.3v-6M78 107.5v-6M71 106.800001v-6" tip="M63 105Q56 103 52 98" />;

const drawings: Record<Pose, ComponentChildren> = {
  sit: (
    <>
      <Body>
        <path class="fur" d={sitting} />
        <path class="ink" d="M39 92c-1 8 2 14 7 17M81 92c1 8-2 14-7 17M53 84v22M67 84v22" />
        <ellipse class="fur" cx="52" cy="110" rx="7.5" ry="4.5" />
        <ellipse class="fur" cx="68" cy="110" rx="7.5" ry="4.5" />
      </Body>
      {sitTail}
      <Head />
    </>
  ),
  // Paws tucked under, tail along her side.
  loaf: (
    <>
      <Body>
        <path class="fur" d="M26 114C12 114 12 86 32 72 50 60 92 59 106 72c14 13 10 42-2 42Z" />
        <path class="ink" d="M86 113c-6-13 2-28 15-31M34 106q9 6 20 0" />
      </Body>
      <Tail d="M111 105Q100 113 84 110" stripes="M104 111v-6M97 112.5v-6M90 113v-6" tip="M86 110.5Q79 110 75 106" />
      <Head at="translate(-20 28)" />
    </>
  ),
  // Stretched out, front paws forward, tail in the air.
  lying: (
    <>
      <Tail d="M108 100Q120 97 117 84" stripes="M112 102l-2-6M118 97l-6-2M120 90h-6" tip="M117.3 86Q117 80 112 76" />
      <Body>
        <path class="fur" d="M40 114C30 100 36 78 56 76c20-2 52 0 58 16 4 12 0 22-6 22Z" />
        <path class="ink" d="M93 113c-6-12 2-25 14-27" />
        <path class="fur" d="M54 99H20a7 7 0 0 0 0 14h36" />
        <path class="ink thin" d="M19 103v6M24 103v6" />
      </Body>
      <Head at="translate(-16 22)" />
    </>
  ),
  // Curled up asleep, nose to tail.
  shrimp: (
    <>
      <Body>
        <ellipse class="fur" cx="72" cy="84" rx="40" ry="29" />
        <path class="ink" d="M88 62c14 9 17 26 7 40" />
      </Body>
      <Tail d="M106 101Q92 116 70 111" stripes="M98 111l-3-6M90 114l-2-6M81 115.5l-1-6" tip="M72 111.5Q65 111 62 106" />
      <Head at="translate(-18 50) rotate(-15 60 38)" asleep />
    </>
  ),
  // Sitting up, batting at a bee.
  bee: (
    <>
      <g class="paw">
        <path d="M74 82 96 59" stroke="var(--edge)" stroke-width="12" />
        <path d="M74 82 96 59" stroke="var(--fur)" stroke-width="9" />
        <path class="ink thin" d="M96 55.5l2.5 2.5M93.5 57l2.5 2.5" />
      </g>
      <Body>
        <path class="fur" d={sitting} />
        <path class="ink" d="M39 92c-1 8 2 14 7 17M81 92c1 8-2 14-7 17M53 84v22" />
        <ellipse class="fur" cx="52" cy="110" rx="7.5" ry="4.5" />
      </Body>
      {sitTail}
      <Head at="rotate(7 60 56)" />
      <g transform="translate(107 41)">
        <g class="bee">
          <path class="ink thin" d="M-3-3.5a3 2 30 1 1 3-1M3-3.5a3 2-30 1 0-3-1" fill="#fff" fill-opacity=".8" />
          <ellipse rx="5" ry="3.6" fill="#f8b44c" />
          <path d="M-1.5-3.2v6.4M1.5-3.2v6.4" stroke={dark} stroke-width="1.5" stroke-linecap="butt" />
          <path d="M-3.5-.5h.01" stroke={dark} stroke-width="1.3" />
        </g>
      </g>
    </>
  ),
};

export function Renata({ pose }: { pose: Pose }) {
  return (
    <svg viewBox="0 0 120 120" aria-hidden="true">
      <g class="hop">{drawings[pose]}</g>
      <clipPath id="renata-face"><ellipse cx="60" cy="38" rx="25" ry="20" /></clipPath>
    </svg>
  );
}
