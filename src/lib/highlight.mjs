// The code of the site, colored by the grammars of transit and its style
// onedark (D8). scripts/prepare.mjs calls write before each build: it
// collects every code block of the pages and every Go file of examples/, runs
// the program highlight/, and writes src/data/generated/highlight.json.
// highlight/ colors Go, and sh and bash with the grammar of bash, and leaves
// out the other languages. The Satteri plugin of src/lib/directives.mjs then
// shows each text that the file holds with its colored lines. A text that the
// file does not hold, such as a block of text or a page that the dev server
// reloads, keeps the colors of Expressive Code. See docs/CONTENT.md.

import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import { existsSync, mkdirSync, readdirSync, readFileSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";
import { markdownToMdast } from "satteri";

// The root of the repository, where the build and the tests run. Vite
// bundles this file for the endpoints of src/pages/, so a path relative to
// the file does not work.
const root = pathToFileURL(process.cwd() + "/");
const outFile = "src/data/generated/highlight.json";

/** normalize returns a text without its last newlines, as a code block holds it. */
export function normalize(text) {
  return text.replace(/\n+$/, "");
}

/**
 * key returns the key of a text in highlight.json: the language, a colon,
 * and the SHA-256 of the text. highlight/main.go computes the same key.
 */
export function key(language, text) {
  return `${language}:${createHash("sha256").update(normalize(text)).digest("hex")}`;
}

/** escape returns s with the characters that HTML reads replaced. */
export function escape(s) {
  return String(s)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

/** files returns the paths of the files under dir, relative to the root, with the extension. */
export function files(dir, ext) {
  const path = fileURLToPath(new URL(dir, root));
  if (!existsSync(path)) return [];
  return readdirSync(path, { recursive: true })
    .map(String)
    .filter((f) => f.endsWith(ext))
    .sort()
    .map((f) => join(dir, f));
}

/** codeNodes appends the code nodes of an mdast tree that have a language to out. */
function codeNodes(node, out) {
  if (node.type === "code" && node.lang) out.push(node);
  for (const child of node.children ?? []) codeNodes(child, out);
  return out;
}

/**
 * collect returns every code block of the pages that has a language, and
 * every Go file of examples/, once. It parses the Markdown with the parser of
 * the build, so a block has the text that the plugins see.
 */
export function collect() {
  const blocks = new Map();
  const add = (language, text) => {
    blocks.set(key(language, text), { language, text: normalize(text) });
  };
  for (const f of files("src/content/docs/", ".md")) {
    const md = readFileSync(fileURLToPath(new URL(f, root)), "utf8");
    const tree = markdownToMdast(md, {
      position: false,
      features: { directive: true, frontmatter: true },
    });
    for (const node of codeNodes(tree, [])) add(node.lang, node.value);
  }
  for (const f of files("examples/", ".go")) {
    add("go", readFileSync(fileURLToPath(new URL(f, root)), "utf8"));
  }
  return [...blocks.values()];
}

/**
 * write runs highlight/ with every text of collect, and writes
 * highlight.json. It returns the number of texts that highlight/ colored.
 */
export function write() {
  const out = execFileSync("go", ["run", "."], {
    cwd: fileURLToPath(new URL("highlight/", root)),
    input: JSON.stringify(collect()),
    env: { ...process.env, GOWORK: "off" },
    maxBuffer: 64 << 20,
  });
  // git ignores src/data/generated/, so a fresh clone does not have it.
  const file = fileURLToPath(new URL(outFile, root));
  mkdirSync(dirname(file), { recursive: true });
  writeFileSync(file, out);
  cache = undefined;
  return Object.keys(JSON.parse(String(out)).blocks).length;
}

let cache;

/** data returns highlight.json, or undefined when no build has written it. */
function data() {
  if (cache === undefined) {
    const file = new URL(outFile, root);
    cache = existsSync(file) ? JSON.parse(readFileSync(file, "utf8")) : null;
  }
  return cache ?? undefined;
}

/** lines returns the colored lines of a text as HTML, or undefined. */
export function lines(language, text) {
  return data()?.blocks[key(language, text)];
}

// The languages of a shell. Expressive Code draws a block of one of them in
// the frame of a terminal, with a bar at the top, and so does codeHTML.
const terminals = new Set(["sh", "bash"]);

/**
 * codeHTML returns a code block with the colors of transit, or undefined
 * when highlight.json does not hold it. title is the name of a file, or "".
 * The block has the frame and the copy button of Expressive Code, and
 * src/scripts/code.ts copies the text.
 *
 * The block is HTML of one line, and the newlines of the code are the
 * character reference &#10;, which the browser shows in a pre element as a
 * newline. So the block has no blank line, which would end a block of HTML in
 * Markdown.
 */
export function codeHTML(language, text, title = "") {
  const colored = lines(language, text);
  if (!colored) return undefined;
  const terminal = terminals.has(language);
  let bar = "";
  if (terminal) {
    bar = `<figcaption class="rl-code__bar"><span class="sr-only">Terminal window</span></figcaption>`;
  } else if (title !== "") {
    bar = `<figcaption class="rl-code__title">${escape(title)}</figcaption>`;
  }
  return (
    `<figure class="rl-code${terminal ? " rl-code--terminal" : ""}${title !== "" ? " rl-code--titled" : ""} not-content">` +
    bar +
    `<pre class="rl-code__pre" data-language="${escape(language)}" tabindex="0"><code>${colored.join("&#10;")}</code></pre>` +
    `<div class="rl-code__copy"><span class="rl-code__feedback" aria-live="polite"></span>` +
    `<button type="button" title="Copy to clipboard" aria-label="Copy to clipboard"></button></div>` +
    `</figure>`
  );
}
