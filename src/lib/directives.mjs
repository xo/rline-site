// The directives of the pages, and their text for the Markdown twins of the
// pages. A page is Markdown with these leaf directives, each on a line of its
// own (D4):
//
//   ::recording[Caption]{name="sql"}
//   ::program{name="hello"}
//   ::program{name="web" file="main.go"}
//   ::demo
//
// ::recording shows the recording public/casts/<name>.cast in a player, with
// its transcript from src/data/casts/<name>.json. cmd/record writes both
// (D5, D12). ::program shows the Go files of examples/<name>/, or only the
// file that file names, so that a page never holds a copy of a program (D10).
// ::demo shows the live demo of src/scripts/demo.ts (D13). A wrong directive
// stops the build. The functions of this file give the HTML of the site and
// the Markdown of the twins (src/pages/[...slug].md.ts), so both show the
// same facts. See docs/CONTENT.md.

import { existsSync, readdirSync, readFileSync } from "node:fs";
import { pathToFileURL } from "node:url";
import { codeHTML, escape } from "./highlight.mjs";

// The root of the repository. The build and the tests run there. Vite bundles
// this file for the endpoints of src/pages/, so a path relative to the file
// does not work.
const root = pathToFileURL(process.cwd() + "/");
const nameRE = /^[a-z0-9][a-z0-9-]*$/;
const fileRE = /^[a-z0-9_]+\.go$/;

/** The address of the repository of the site on GitHub, for the links to the files. */
export const repoURL = "https://github.com/xo/rline-site";

/** checkName throws when name is not the name of a recording or a program. */
function checkName(directive, name, where) {
  if (!nameRE.test(name ?? "")) {
    throw new Error(`${where}: ::${directive} needs name="<name>", with a-z, 0-9 and -`);
  }
}

/**
 * transcript reads src/data/casts/<name>.json, which cmd/record writes with
 * public/casts/<name>.cast: the title, the size, the keys in words, and the
 * text of the screen at the end.
 */
export function transcript(name, where = "a page") {
  checkName("recording", name, where);
  const cast = new URL(`public/casts/${name}.cast`, root);
  const file = new URL(`src/data/casts/${name}.json`, root);
  if (!existsSync(cast) || !existsSync(file)) {
    throw new Error(
      `${where}: the recording ${name} does not exist. Run bash scripts/record.sh ${name}`
    );
  }
  return JSON.parse(readFileSync(file, "utf8"));
}

/** inline returns a step of a transcript as HTML, with `text` as code. */
function inline(step) {
  return escape(step).replace(/`([^`]*)`/g, "<code>$1</code>");
}

// The icon of the play button, in a box of 24 by 24.
const playIcon =
  '<svg viewBox="0 0 24 24" aria-hidden="true" focusable="false"><path d="M8 5.14v13.72a1 1 0 0 0 1.5.86l11-6.86a1 1 0 0 0 0-1.72l-11-6.86A1 1 0 0 0 8 5.14z"/></svg>';

/**
 * recordingHTML returns the figure of a recording. The page shows the window
 * of the terminal with the text of the last screen, at the size of the
 * terminal, so that nothing moves when src/scripts/cast.ts draws the
 * terminal in it. Under it are the caption and the transcript, which are text
 * in the HTML for a reader, a search engine and an agent (D12).
 */
export function recordingHTML(name, caption, where) {
  const tr = transcript(name, where);
  const label = caption || tr.title;
  const steps = tr.steps.map((s) => `<li>${inline(s)}</li>`).join("");
  return (
    `<figure class="rl-cast" data-cast="/casts/${name}.cast" data-state="idle" style="--rl-cols:${tr.cols};--rl-rows:${tr.rows}">` +
    `<div class="rl-cast__player not-content">` +
    `<div class="rl-cast__top" aria-hidden="true"><span class="rl-cast__dots"><i></i><i></i><i></i></span>` +
    `<span class="rl-cast__title">bash</span></div>` +
    `<div class="rl-cast__screen"><div class="rl-cast__stage">` +
    `<pre class="rl-cast__poster" aria-hidden="true">${escape(tr.screen)}</pre></div>` +
    `<button type="button" class="rl-cast__start" aria-label="Play the recording: ${escape(label)}">` +
    `${playIcon}Play the recording</button></div>` +
    `<div class="rl-cast__controls rl-cast__controls--empty" aria-hidden="true"></div>` +
    `</div>` +
    `<figcaption>${escape(label)}</figcaption>` +
    `<details class="rl-cast__transcript"><summary>Transcript of the recording</summary>` +
    `<p>The keys, in order:</p><ol>${steps}</ol>` +
    `<p>The screen at the end:</p><pre class="rl-cast__text">${escape(tr.screen)}</pre>` +
    `</details>` +
    `</figure>`
  );
}

/** recordingMarkdown returns the text of a recording for a Markdown twin. */
export function recordingMarkdown(name, caption, where) {
  const tr = transcript(name, where);
  const lines = [
    `Recording: ${caption || tr.title}. A terminal of ${tr.cols} columns and ${tr.rows} rows. ` +
      `The recording is /casts/${name}.cast, in the asciicast v2 format. The keys, in order:`,
    "",
  ];
  tr.steps.forEach((s, i) => lines.push(`${i + 1}. ${s}`));
  lines.push("", "The screen at the end:", "", "```text", tr.screen, "```");
  return lines.join("\n");
}

/**
 * programFiles returns the Go files of examples/<name>/, main.go first, or
 * only file when it is not "". A test file is not part of a program.
 */
export function programFiles(name, file = "", where = "a page") {
  checkName("program", name, where);
  const dir = new URL(`examples/${name}/`, root);
  if (!existsSync(new URL("main.go", dir))) {
    throw new Error(`${where}: examples/${name}/main.go does not exist`);
  }
  if (file !== "") {
    if (!fileRE.test(file) || !existsSync(new URL(file, dir))) {
      throw new Error(`${where}: examples/${name}/${file} does not exist`);
    }
    return [file];
  }
  return readdirSync(dir)
    .filter((f) => f.endsWith(".go") && !f.endsWith("_test.go"))
    .sort((a, b) => (a === "main.go" ? -1 : b === "main.go" ? 1 : a.localeCompare(b)));
}

/** readProgram returns the text of a file of examples/<name>/. */
function readProgram(name, file) {
  return readFileSync(new URL(`examples/${name}/${file}`, root), "utf8");
}

/**
 * programMarkdown returns the files of examples/<name>/ as Markdown code
 * blocks, for the twins. The code is read from the files.
 */
export function programMarkdown(name, file, where) {
  return programFiles(name, file, where)
    .map(
      (f) =>
        `\`\`\`\`go title="examples/${name}/${f}"\n` +
        readProgram(name, f).replace(/\n+$/, "") +
        "\n````"
    )
    .join("\n\n");
}

/**
 * programHTML returns the files of examples/<name>/ as code blocks with the
 * colors of transit, and a link to the folder on GitHub.
 */
export function programHTML(name, file, where) {
  const blocks = programFiles(name, file, where).map((f) => {
    const title = `examples/${name}/${f}`;
    const text = readProgram(name, f);
    return (
      codeHTML("go", text, title) ??
      `<pre class="rl-code__plain" data-language="go"><code>${escape(text)}</code></pre>`
    );
  });
  return blocks.join("");
}

/** demoMarkdown is the text of the live demo for a Markdown twin. */
export const demoMarkdown =
  "The page holds a live demo: the program of `examples/web`, built for " +
  "GOOS=js GOARCH=wasm, runs in the browser on a terminal of ghostty-web. " +
  "It loads only when the reader presses its button.";

/**
 * demoHTML returns the place of the live demo. src/scripts/demo.ts loads the
 * program and the terminal when the reader presses the button, never before
 * (D13).
 */
export function demoHTML() {
  return (
    `<figure class="rl-cast rl-demo" style="--rl-cols:80;--rl-rows:20" data-state="idle">` +
    `<div class="rl-cast__player not-content">` +
    `<div class="rl-cast__top" aria-hidden="true"><span class="rl-cast__dots"><i></i><i></i><i></i></span>` +
    `<span class="rl-cast__title">rline in WebAssembly</span></div>` +
    `<div class="rl-cast__screen"><div class="rl-cast__stage"></div>` +
    `<button type="button" class="rl-cast__start rl-demo__start">${playIcon}Start the demo</button>` +
    `</div></div>` +
    `<figcaption class="rl-demo__status" aria-live="polite">The demo is not loaded. ` +
    `Press the button to load it. It downloads about 1.8 MB.</figcaption>` +
    `</figure>`
  );
}

/**
 * expand returns the Markdown of a page with each directive replaced by its
 * Markdown, for the twins of the pages and for llms-full.txt.
 */
export function expand(markdown, where) {
  return markdown.replace(
    /^::(recording|program|demo)(?:\[([^\]]*)\])?(?:\{([^}]*)\})?[ \t]*$/gm,
    (_, directive, caption = "", attrs = "") => {
      const name = /name="([^"]*)"/.exec(attrs)?.[1] ?? "";
      const file = /file="([^"]*)"/.exec(attrs)?.[1] ?? "";
      switch (directive) {
        case "recording":
          return recordingMarkdown(name, caption, where);
        case "program":
          return programMarkdown(name, file, where);
        default:
          return demoMarkdown;
      }
    }
  );
}

/**
 * The Satteri plugin of the directives, and of the code blocks that transit
 * colors.
 *
 * @returns {NonNullable<import("@astrojs/markdown-satteri").SatteriProcessorOptions["mdastPlugins"]>[number]}
 */
export function directives() {
  return {
    name: "rline-directives",
    leafDirective(node, ctx) {
      const where = ctx.fileURL ? decodeURIComponent(new URL(ctx.fileURL).pathname) : "a page";
      const name = node.attributes?.name ?? "";
      switch (node.name) {
        case "recording":
          return { type: "html", value: recordingHTML(name, ctx.textContent(node).trim(), where) };
        case "program":
          return { type: "html", value: programHTML(name, node.attributes?.file ?? "", where) };
        case "demo":
          return { type: "html", value: demoHTML() };
      }
    },
    // A code block of Go or of a shell gets the colors of transit (D8). The
    // other code blocks, a block with more than a language after its fence,
    // and a text that highlight.json does not hold, stay with Expressive
    // Code.
    code(node) {
      if (!node.lang || node.meta) return;
      const html = codeHTML(node.lang, node.value);
      if (html) return { type: "html", value: html };
    },
  };
}
