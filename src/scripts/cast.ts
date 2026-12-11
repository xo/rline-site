// Plays each recording figure that src/lib/directives.mjs made, in a terminal
// of ghostty-web. ghostty-web is the terminal of Ghostty built to
// WebAssembly, with the API of xterm.js. The player is the one of the site of
// usql, with two changes: it loads ghostty-web only when a recording comes
// near the viewport or a person presses its button, and it draws no images.
// See D7.
//
// A recording is an asciicast v2 file of public/casts/. The first line is a
// header with the size of the terminal. Each other line is an event,
// [time, code, data], and the player writes the data of each "o" event to
// the terminal at its time. A pause between two events is 2 seconds at most.
//
// Before ghostty-web loads, the figure shows the text of the last screen,
// which the build wrote from the transcript, in a box of the size of the
// terminal. When it loads, the terminal takes the place of that text, at the
// last frame. The player never starts by itself, and its cursor does not
// blink, so nothing moves on the page until a person presses play.
//
// window.rlCasts is for the browser test in test/ and for a person at the
// console of the browser. It holds one entry for each figure, in the order
// of the page:
//
//   rlCasts.players[i].name      the name of the recording, such as "sql"
//   rlCasts.players[i].state     "idle", "loading", "poster", "playing",
//                                "paused", "ended" or "error"
//   rlCasts.players[i].time      the position, in seconds
//   rlCasts.players[i].duration  the length, in seconds
//   rlCasts.players[i].screen()  the text of the rows of the screen
//   rlCasts.players[i].load()    loads the player, as when it comes near
//                                the viewport
//
// The figure also holds the state in data-state.

import type { ITheme, Terminal } from "ghostty-web";

/** The state of a player. */
type State = "idle" | "loading" | "poster" | "playing" | "paused" | "ended" | "error";

/** The output of one event, at its time on the timeline of the player. */
interface Frame {
  time: number;
  data: string;
}

/** A recording, ready to play. */
interface Cast {
  cols: number;
  rows: number;
  frames: Frame[];
  duration: number;
}

/** What window.rlCasts shows of a player. */
interface PlayerView {
  readonly name: string;
  readonly state: State;
  readonly time: number;
  readonly duration: number;
  screen(): string;
  load(): Promise<void>;
}

declare global {
  interface Window {
    rlCasts?: { readonly players: readonly PlayerView[] };
  }
}

// The longest pause, in seconds, between two events.
const idleTimeLimit = 2;

// The title of the window before the output sets one, as the title of a
// terminal that runs bash.
const defaultTitle = "bash";

// titleRE matches the escape sequences that set the title of the window,
// OSC 0 and OSC 2. cmd/record makes bash write them: the command while it
// runs, and bash at the prompt.
const titleRE = /\x1b\][02];([^\x07\x1b]*)(?:\x07|\x1b\\)/g;

const fontFamily =
  'ui-monospace, SFMono-Regular, Menlo, Consolas, "Liberation Mono", "DejaVu Sans Mono", monospace';

// The font sizes, in pixels, that the player picks from to fit the width of
// the terminal to the column of the page.
const maxFontSize = 15;
const minFontSize = 6;

// How near the viewport a recording is when its player starts to load.
const nearViewport = "400px 0px";

// The 16 colors of the terminal, in the order of the variables
// --rl-cast-color-0 to --rl-cast-color-15 of src/styles/site.css.
const colorKeys: (keyof ITheme)[] = [
  "black",
  "red",
  "green",
  "yellow",
  "blue",
  "magenta",
  "cyan",
  "white",
  "brightBlack",
  "brightRed",
  "brightGreen",
  "brightYellow",
  "brightBlue",
  "brightMagenta",
  "brightCyan",
  "brightWhite",
];

// The icons of the buttons, in a box of 24 by 24. They take the color of the
// text of the button.
const icons = {
  play: "M8 5.14v13.72a1 1 0 0 0 1.5.86l11-6.86a1 1 0 0 0 0-1.72l-11-6.86A1 1 0 0 0 8 5.14z",
  pause:
    "M7 5h3a1 1 0 0 1 1 1v12a1 1 0 0 1-1 1H7a1 1 0 0 1-1-1V6a1 1 0 0 1 1-1zm7 0h3a1 1 0 0 1 1 1v12a1 1 0 0 1-1 1h-3a1 1 0 0 1-1-1V6a1 1 0 0 1 1-1z",
  restart:
    "M6 5h2v14H6zM19 6.07v11.86a1 1 0 0 1-1.54.84L9.4 12.84a1 1 0 0 1 0-1.68l8.06-5.93A1 1 0 0 1 19 6.07z",
};

// The speeds that a person can pick, as a factor of the recorded speed.
const speeds = [0.5, 1, 1.5, 2];

/** icon returns an SVG element with the path of an icon. */
function icon(name: keyof typeof icons): SVGSVGElement {
  const ns = "http://www.w3.org/2000/svg";
  const svg = document.createElementNS(ns, "svg");
  svg.setAttribute("viewBox", "0 0 24 24");
  svg.setAttribute("aria-hidden", "true");
  svg.setAttribute("focusable", "false");
  const path = document.createElementNS(ns, "path");
  path.setAttribute("d", icons[name]);
  svg.append(path);
  return svg;
}

/** parseCast reads an asciicast v2 file. */
function parseCast(text: string): Cast {
  const lines = text.split("\n").filter((line) => line.trim() !== "");
  const header = JSON.parse(lines[0] ?? "null");
  if (header?.version !== 2 || !(header.width > 0) || !(header.height > 0)) {
    throw new Error("the file is not an asciicast v2 file");
  }
  const frames: Frame[] = [];
  let last = 0;
  let time = 0;
  for (const line of lines.slice(1)) {
    const [at, code, data] = JSON.parse(line) as [number, string, string];
    time += Math.min(Math.max(at - last, 0), idleTimeLimit);
    last = at;
    if (code === "o" && data !== "") frames.push({ time, data });
  }
  return { cols: header.width, rows: header.height, frames, duration: time };
}

/** clock formats seconds as M:SS. */
function clock(seconds: number): string {
  const s = Math.floor(seconds);
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, "0")}`;
}

/** themeOf reads the colors of the terminal from the variables of figure. */
export function themeOf(figure: HTMLElement): ITheme {
  const style = getComputedStyle(figure);
  const color = (name: string) => style.getPropertyValue(`--rl-cast-${name}`).trim();
  const theme: ITheme = {
    foreground: color("foreground"),
    background: color("background"),
    cursor: color("foreground"),
    cursorAccent: color("background"),
  };
  colorKeys.forEach((key, i) => {
    theme[key] = color(`color-${i}`);
  });
  return theme;
}

const measure = document.createElement("canvas").getContext("2d");

/**
 * fitFontSize returns the largest font size at which cols columns fit in
 * width pixels. ghostty-web makes a column as wide as the letter M, rounded
 * up, and the player measures it the same way.
 */
export function fitFontSize(width: number, cols: number): number {
  if (measure === null) return minFontSize;
  for (let size = maxFontSize; size > minFontSize; size -= 0.5) {
    measure.font = `${size}px ${fontFamily}`;
    if (Math.ceil(measure.measureText("M").width) * cols <= width) return size;
  }
  return minFontSize;
}

export { fontFamily };

let ghosttyPromise: Promise<typeof import("ghostty-web")> | undefined;

/** loadGhostty loads ghostty-web and its WebAssembly once, for every player. */
export function loadGhostty(): Promise<typeof import("ghostty-web")> {
  ghosttyPromise ??= import("ghostty-web").then(async (ghostty) => {
    await ghostty.init();
    return ghostty;
  });
  return ghosttyPromise;
}

/** A player in a figure. */
class Player {
  readonly figure: HTMLElement;
  readonly name: string;
  state: State = "idle";
  time = 0;
  term: Terminal | undefined;

  private cast: Cast = { cols: 0, rows: 0, frames: [], duration: 0 };
  private loading: Promise<void> | undefined;
  // The index of the next frame to write.
  private next = 0;
  // The value of performance.now() at time 0, while the player plays.
  private origin = 0;
  // The speed, as a factor of the recorded speed.
  private speed = 1;
  private timer: ReturnType<typeof setTimeout> | undefined;
  private toggleButton: HTMLButtonElement | undefined;
  private progress: HTMLInputElement | undefined;
  private timeLabel: HTMLElement | undefined;
  private titleLabel: HTMLElement | null;

  constructor(figure: HTMLElement) {
    this.figure = figure;
    this.name = (figure.dataset.cast ?? "").replace(/^.*\//, "").replace(/\.cast$/, "");
    this.titleLabel = figure.querySelector(".rl-cast__title");
    figure.querySelector(".rl-cast__start")?.addEventListener("click", () => {
      void this.load().then(() => this.play());
    });
    this.setState("idle");
  }

  get duration(): number {
    return this.cast.duration;
  }

  /** load loads the player once, and shows the last frame. */
  load(): Promise<void> {
    this.loading ??= this.build().catch((err) => this.fail(err));
    return this.loading;
  }

  // build fetches the recording and ghostty-web, and draws the terminal in
  // the place of the text of the last screen.
  private async build(): Promise<void> {
    this.setState("loading");
    const [ghostty, res] = await Promise.all([
      loadGhostty(),
      fetch(this.figure.dataset.cast as string),
    ]);
    if (!res.ok) throw new Error(`${res.status} ${res.statusText}`);
    this.cast = parseCast(await res.text());
    const { cols, rows } = this.cast;

    const screen = this.figure.querySelector<HTMLElement>(".rl-cast__screen");
    const stage = this.figure.querySelector<HTMLElement>(".rl-cast__stage");
    const bar = this.figure.querySelector<HTMLElement>(".rl-cast__controls");
    if (screen === null || stage === null || bar === null) {
      throw new Error("the figure has no screen, stage or controls");
    }
    const host = document.createElement("div");
    host.className = "rl-cast__term";
    // ghostty-web makes the element focusable when it has no tabindex.
    host.tabIndex = -1;
    const caption = this.figure.querySelector("figcaption")?.textContent?.trim() || this.name;

    const width = stage.clientWidth;
    const term = new ghostty.Terminal({
      cols,
      rows,
      fontFamily,
      fontSize: fitFontSize(width, cols),
      theme: themeOf(this.figure),
      cursorBlink: false,
      disableStdin: true,
      scrollback: 10000,
      smoothScrollDuration: 0,
    });
    // open() focuses the terminal, and the page would scroll to it. A
    // recording takes no input, so it never takes the focus.
    term.focus = () => {};
    stage.replaceChildren(host);
    term.open(host);
    this.term = term;
    // open() makes the element an editable text box. It is a picture of a
    // terminal, which takes no input. The transcript under the figure holds
    // its text.
    host.removeAttribute("contenteditable");
    host.removeAttribute("aria-multiline");
    host.setAttribute("role", "img");
    host.setAttribute("aria-label", `Terminal recording: ${caption}`);
    if (term.textarea !== undefined) {
      term.textarea.tabIndex = -1;
      term.textarea.readOnly = true;
      term.textarea.inputMode = "none";
      term.textarea.setAttribute("aria-hidden", "true");
    }
    bar.replaceChildren(...this.controls());
    bar.removeAttribute("aria-hidden");
    this.figure.classList.add("rl-cast--loaded");

    // ghostty-web takes every turn of the wheel over the terminal, and the
    // page would not scroll. The player stops the event before it reaches
    // ghostty-web, so the page scrolls.
    screen.addEventListener("wheel", (e) => e.stopPropagation(), { capture: true });
    // A click on the terminal plays or pauses it, unless the click selected
    // text to copy.
    screen.addEventListener("click", (e) => {
      if ((e.target as Element).closest("button") !== null || term.hasSelection()) return;
      this.toggle();
    });
    new ResizeObserver(() => this.fit()).observe(stage);

    this.seek(this.cast.duration);
    this.setState("poster");
  }

  /** fail shows that the recording did not load. The text of the last screen stays. */
  private fail(err: unknown): void {
    console.error(`recording ${this.name}:`, err);
    this.setState("error");
  }

  /** screen returns the text of the rows of the screen. */
  screen(): string {
    if (this.term === undefined) return "";
    const buf = this.term.buffer.active;
    const lines: string[] = [];
    for (let i = Math.max(0, buf.length - this.term.rows); i < buf.length; i++) {
      lines.push(buf.getLine(i)?.translateToString(true) ?? "");
    }
    return lines.join("\n");
  }

  /** play plays from the position, or from the start after the end. */
  play(): void {
    if (this.term === undefined || this.state === "playing") return;
    if (this.state === "poster" || this.state === "ended") this.seek(0);
    this.origin = performance.now() - (this.time * 1000) / this.speed;
    this.setState("playing");
    this.tick();
  }

  /** pause stops at the position. */
  pause(): void {
    if (this.state !== "playing") return;
    clearTimeout(this.timer);
    this.time = Math.min(this.now(), this.cast.duration);
    this.setState("paused");
  }

  /** setSpeed plays at speed times the recorded speed, from the position. */
  setSpeed(speed: number): void {
    if (this.state === "playing") {
      this.time = Math.min(this.now(), this.cast.duration);
      this.origin = performance.now() - (this.time * 1000) / speed;
    }
    this.speed = speed;
    if (this.state === "playing") {
      clearTimeout(this.timer);
      this.tick();
    }
  }

  // now returns the position on the timeline of the recording while the
  // player plays.
  private now(): number {
    return ((performance.now() - this.origin) / 1000) * this.speed;
  }

  toggle(): void {
    if (this.state === "playing") this.pause();
    else this.play();
  }

  /**
   * seek shows the frame at time t. A terminal cannot go back, so the
   * player clears it and writes the output from the start up to t.
   */
  seek(t: number): void {
    if (this.term === undefined) return;
    // RIS, the full reset of the terminal, clears the screen and the lines
    // that scrolled off it. The reset() of ghostty-web 0.4.0 makes a new
    // terminal that still shows the rows of the old one.
    this.term.write("\x1bc");
    this.next = 0;
    this.setTitle(defaultTitle);
    // The range input can give the end as a shorter decimal than the
    // duration, which would leave out the last frames. A time within a
    // millisecond of the end is the end.
    const end = this.cast.duration;
    this.time = t >= end - 0.001 ? end : Math.max(t, 0);
    this.feed(this.time);
    if (this.state === "playing") {
      clearTimeout(this.timer);
      this.origin = performance.now() - (this.time * 1000) / this.speed;
      this.tick();
    } else {
      this.setState(this.next >= this.cast.frames.length ? "ended" : "paused");
    }
  }

  // tick writes the frames that are due, and waits for the next one.
  private tick = (): void => {
    const { frames, duration } = this.cast;
    const now = this.now();
    this.feed(now);
    if (this.next >= frames.length) {
      this.time = duration;
      this.setState("ended");
      return;
    }
    this.time = Math.min(now, duration);
    this.update();
    // The wait is a quarter of a second at most, so that the progress bar
    // and the time move.
    const wait = Math.min((frames[this.next].time - now) / this.speed, 0.25);
    this.timer = setTimeout(this.tick, Math.max(wait, 0) * 1000);
  };

  // feed writes the output of the frames up to time t in one write.
  private feed(t: number): void {
    const { frames } = this.cast;
    let data = "";
    while (this.next < frames.length && frames[this.next].time <= t) {
      data += frames[this.next].data;
      this.next++;
    }
    // ghostty-web 0.4.0 throws a RangeError on an empty write.
    if (data === "") return;
    let title: string | undefined;
    for (const m of data.matchAll(titleRE)) title = m[1];
    if (title !== undefined) this.setTitle(title);
    this.term?.write(data);
  }

  // setTitle shows title in the bar of the window.
  private setTitle(title: string): void {
    if (this.titleLabel !== null) this.titleLabel.textContent = title || defaultTitle;
  }

  // fit sets the font size, so that the terminal fills the width of the
  // column.
  private fit(): void {
    const term = this.term;
    const stage = this.figure.querySelector<HTMLElement>(".rl-cast__stage");
    if (term === undefined || stage === null) return;
    const size = fitFontSize(stage.clientWidth, term.cols);
    if (size === term.options.fontSize) return;
    term.options.fontSize = size;
    // ghostty-web 0.4.0 sizes the canvas for a pixel ratio of 1 after a
    // change of the font, and the text is blurred on a screen of a higher
    // ratio. Sizing the canvas again and drawing every row fixes it.
    if (term.renderer !== undefined && term.wasmTerm !== undefined) {
      term.renderer.resize(term.cols, term.rows);
      term.renderer.render(term.wasmTerm, true, term.viewportY, term);
    }
  }

  private setState(state: State): void {
    this.state = state;
    this.figure.dataset.state = state;
    this.update();
  }

  // update shows the state, the position and the time in the controls.
  private update(): void {
    if (this.toggleButton !== undefined) {
      const playing = this.state === "playing";
      this.toggleButton.replaceChildren(icon(playing ? "pause" : "play"));
      this.toggleButton.setAttribute("aria-label", playing ? "Pause" : "Play");
      this.toggleButton.title = playing ? "Pause" : "Play";
    }
    if (this.progress !== undefined) {
      this.progress.max = String(this.cast.duration);
      this.progress.value = String(this.time);
      this.progress.setAttribute(
        "aria-valuetext",
        `${clock(this.time)} of ${clock(this.cast.duration)}`
      );
    }
    if (this.timeLabel !== undefined) {
      this.timeLabel.textContent = `${clock(this.time)} / ${clock(this.cast.duration)}`;
    }
  }

  // controls makes the parts of the bar under the terminal: play from the
  // start, play or pause, the position, the time and the speed.
  private controls(): HTMLElement[] {
    this.toggleButton = this.button("rl-cast__btn rl-cast__toggle", "Play", "play", () =>
      this.toggle()
    );
    const restart = this.button(
      "rl-cast__btn rl-cast__restart",
      "Play from the start",
      "restart",
      () => {
        this.seek(0);
        this.play();
      }
    );
    const progress = document.createElement("input");
    progress.type = "range";
    progress.className = "rl-cast__progress";
    progress.min = "0";
    progress.step = "any";
    progress.setAttribute("aria-label", "Position in the recording");
    progress.addEventListener("input", () => this.seek(Number(progress.value)));
    this.progress = progress;
    const time = document.createElement("span");
    time.className = "rl-cast__time";
    this.timeLabel = time;
    const speed = document.createElement("select");
    speed.className = "rl-cast__speed";
    speed.setAttribute("aria-label", "Speed");
    for (const s of speeds) {
      const o = document.createElement("option");
      o.value = String(s);
      o.textContent = `${s}×`;
      o.selected = s === this.speed;
      speed.append(o);
    }
    speed.addEventListener("change", () => this.setSpeed(Number(speed.value)));
    this.update();
    return [restart, this.toggleButton, progress, time, speed];
  }

  // button makes a button with an icon and a label for screen readers.
  private button(className: string, label: string, name: keyof typeof icons, onClick: () => void) {
    const b = document.createElement("button");
    b.type = "button";
    b.className = className;
    b.setAttribute("aria-label", label);
    b.title = label;
    b.append(icon(name));
    b.addEventListener("click", onClick);
    return b;
  }
}

/** view returns what window.rlCasts shows of p. */
function view(p: Player): PlayerView {
  return Object.freeze({
    name: p.name,
    get state() {
      return p.state;
    },
    get time() {
      return p.time;
    },
    get duration() {
      return p.duration;
    },
    screen: () => p.screen(),
    load: () => p.load(),
  });
}

const figures = document.querySelectorAll<HTMLElement>("figure.rl-cast[data-cast]");

if (figures.length > 0) {
  const players = [...figures].map((figure) => new Player(figure));
  window.rlCasts = Object.freeze({ players: Object.freeze(players.map(view)) });
  // A player loads when its figure comes near the viewport. A page that a
  // person does not scroll to a recording never loads ghostty-web.
  const observer = new IntersectionObserver(
    (entries) => {
      for (const e of entries) {
        if (!e.isIntersecting) continue;
        observer.unobserve(e.target);
        void players.find((p) => p.figure === e.target)?.load();
      }
    },
    { rootMargin: nearViewport }
  );
  for (const p of players) observer.observe(p.figure);
}
