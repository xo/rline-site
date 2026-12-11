// The live demo of the page "Try it" (D13). The program of examples/web,
// built for GOOS=js GOARCH=wasm, runs in the browser, and rline draws its
// line in a terminal of ghostty-web. Nothing loads until a person presses the
// button: then the page fetches wasm_exec.js, the loader that Go ships,
// rline.wasm.gz, which scripts/prepare.mjs compressed with gzip, and
// ghostty-web. The browser takes the gzip off with DecompressionStream, so
// the host need not know the encoding.
//
// The terminal takes every key, Tab and Escape too, because rline reads
// them. Escape pressed twice within a second moves the focus out of the
// terminal, to the button under it, so that a person with a keyboard can
// leave the demo.
//
// window.rlDemo is for the browser test in test/. It holds the state, one of
// "idle", "loading", "running", "ended" or "error", and screen(), the text
// of the rows of the screen.

import type { Terminal } from "ghostty-web";
import { fitFontSize, fontFamily, loadGhostty, themeOf } from "./cast.ts";

/** What examples/web/main.go sets on globalThis. */
interface DemoProgram {
  start(write: (data: Uint8Array) => void, cols: number, rows: number, done: () => void): Session;
}

/** A session of the program: it takes keys and sizes, and end() ends its input. */
interface Session {
  input(data: string): void;
  resize(cols: number, rows: number): void;
  end(): void;
}

/** The Go class of wasm_exec.js. */
interface GoRuntime {
  importObject: WebAssembly.Imports;
  run(instance: WebAssembly.Instance): Promise<void>;
}

type State = "idle" | "loading" | "running" | "ended" | "error";

declare global {
  interface Window {
    rlineDemo?: DemoProgram;
    Go?: new () => GoRuntime;
    rlDemo?: { readonly state: State; screen(): string };
  }
}

// The size of the terminal of the demo. The SQL example of the recordings
// has the same width.
const cols = 80;
const rows = 20;

// The longest time, in milliseconds, between the two presses of Escape that
// leave the terminal.
const leaveWithin = 1000;

// How long, in milliseconds, after the end of the program a press of a key
// on the button does not start the demo again.
const keyAfterEnd = 500;

/** loadScript adds the script at src to the page, and waits until it runs. */
function loadScript(src: string): Promise<void> {
  return new Promise((resolve, reject) => {
    const s = document.createElement("script");
    s.src = src;
    s.onload = () => resolve();
    s.onerror = () => reject(new Error(`loading ${src}`));
    document.head.append(s);
  });
}

/** loadProgram runs rline.wasm once, and returns what it sets on globalThis. */
async function loadProgram(): Promise<DemoProgram> {
  await loadScript("/demo/wasm_exec.js");
  if (window.Go === undefined) throw new Error("wasm_exec.js did not define Go");
  const res = await fetch("/demo/rline.wasm.gz");
  if (!res.ok || res.body === null)
    throw new Error(`rline.wasm.gz: ${res.status} ${res.statusText}`);
  const wasm = await new Response(
    res.body.pipeThrough(new DecompressionStream("gzip"))
  ).arrayBuffer();
  const go = new window.Go();
  const { instance } = await WebAssembly.instantiate(wasm, go.importObject);
  // run ends only when the program ends, which it never does: its functions
  // stay for the page to call.
  void go.run(instance);
  for (let i = 0; i < 100 && window.rlineDemo === undefined; i++) {
    await new Promise((r) => setTimeout(r, 20));
  }
  if (window.rlineDemo === undefined) throw new Error("rline.wasm did not set rlineDemo");
  return window.rlineDemo;
}

const figure = document.querySelector<HTMLElement>("figure.rl-demo");

if (figure !== null) {
  const stage = figure.querySelector<HTMLElement>(".rl-cast__stage");
  const button = figure.querySelector<HTMLButtonElement>(".rl-demo__start");
  const status = figure.querySelector<HTMLElement>(".rl-demo__status");
  let state: State = "idle";
  let term: Terminal | undefined;
  let program: Promise<DemoProgram> | undefined;
  // When the program ended. The Enter that ends it can reach the button,
  // which takes the focus at the end, and must not start the demo again.
  let endedAt = -Infinity;

  const setState = (s: State, message: string) => {
    state = s;
    figure.dataset.state = s;
    if (status !== null) status.textContent = message;
  };

  window.rlDemo = Object.freeze({
    get state() {
      return state;
    },
    screen() {
      if (term === undefined) return "";
      const buf = term.buffer.active;
      const out: string[] = [];
      for (let i = Math.max(0, buf.length - term.rows); i < buf.length; i++) {
        out.push(buf.getLine(i)?.translateToString(true) ?? "");
      }
      return out.join("\n");
    },
  });

  const start = async () => {
    if (stage === null || button === null || state === "loading" || state === "running") return;
    setState("loading", "Loading the demo.");
    try {
      program ??= loadProgram();
      const [ghostty, demo] = await Promise.all([loadGhostty(), program]);
      if (term === undefined) {
        term = new ghostty.Terminal({
          cols,
          rows,
          fontFamily,
          fontSize: fitFontSize(stage.clientWidth, cols),
          theme: themeOf(figure),
          cursorBlink: true,
          smoothScrollDuration: 0,
        });
        const host = document.createElement("div");
        host.className = "rl-cast__term";
        host.setAttribute("aria-label", "The terminal of the demo");
        stage.replaceChildren(host);
        term.open(host);
        figure.classList.add("rl-cast--loaded");
        // ghostty-web takes every turn of the wheel over the terminal, and
        // the page would not scroll.
        stage.addEventListener("wheel", (e) => e.stopPropagation(), { capture: true });
      } else {
        term.write("\x1bc");
      }
      const t = term;
      const session = demo.start(
        (data) => t.write(data),
        cols,
        rows,
        () => {
          endedAt = performance.now();
          setState("ended", "The program ended. Press the button to start it again.");
          button.textContent = "Start the demo again";
          button.hidden = false;
          button.focus();
        }
      );
      let lastEscape = 0;
      t.attachCustomKeyEventHandler((e) => {
        if (e.type !== "keydown" || e.key !== "Escape") return false;
        const now = performance.now();
        if (now - lastEscape < leaveWithin) {
          lastEscape = 0;
          // The first Escape reached rline, which waits for the key after
          // it, as readline does. Escape and Ctrl-G is abort, so the next
          // key that the reader types is not read as Meta and that key.
          if (state === "running") session.input("\x07");
          leave.focus();
          return true;
        }
        lastEscape = now;
        return false;
      });
      const data = t.onData((d) => {
        if (state === "running") session.input(d);
      });
      const ended = () => {
        data.dispose();
      };
      figure.addEventListener("rl-demo-ended", ended, { once: true });
      button.hidden = true;
      setState(
        "running",
        "The demo is running. Escape pressed twice leaves the terminal. \\q or Ctrl-D ends the program."
      );
      t.focus();
    } catch (err) {
      console.error("demo:", err);
      setState("error", `The demo did not load: ${err instanceof Error ? err.message : err}`);
    }
  };

  // The place that Escape pressed twice moves the focus to: the button when
  // it shows, or the caption, which can take the focus for this.
  const leave = {
    focus() {
      if (button !== null && !button.hidden) button.focus();
      else status?.focus();
    },
  };
  status?.setAttribute("tabindex", "-1");
  button?.addEventListener("click", (e) => {
    if (e.detail === 0 && performance.now() - endedAt < keyAfterEnd) return;
    figure.dispatchEvent(new Event("rl-demo-ended"));
    void start();
  });
}
