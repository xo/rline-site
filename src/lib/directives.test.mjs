// Tests of src/lib/directives.mjs. Run them in the repository root with:
//
//   node --test "src/lib/*.test.mjs"

import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";
import {
  expand,
  programFiles,
  recordingHTML,
  recordingMarkdown,
  transcript,
} from "./directives.mjs";

test("a recording has its transcript as text, and a box of its size", () => {
  const tr = transcript("hello");
  const html = recordingHTML("hello", "The first program", "a test");
  assert.ok(html.includes('data-cast="/casts/hello.cast"'));
  assert.ok(html.includes(`--rl-cols:${tr.cols};--rl-rows:${tr.rows}`));
  assert.ok(html.includes("<details"));
  assert.ok(html.includes("<figcaption>The first program</figcaption>"));
  assert.ok(html.includes("<code>hello</code>"));
  assert.ok(!/display:\s*none/.test(html));
  const md = recordingMarkdown("hello", "The first program", "a test");
  assert.ok(md.includes("1. types `hello`, then presses Enter"));
  assert.ok(md.includes(tr.screen));
});

test("a missing recording or program stops the build", () => {
  assert.throws(() => transcript("no-such-recording"), /does not exist/);
  assert.throws(() => programFiles("no-such-program"), /does not exist/);
  assert.throws(() => programFiles("Bad Name"), /needs name/);
  assert.throws(() => programFiles("web", "../x.go"), /does not exist/);
});

test("a program shows its files, main.go first, and never a copy", () => {
  assert.deepEqual(programFiles("sql"), ["main.go", "sql.go"]);
  assert.deepEqual(programFiles("web", "main.go"), ["main.go"]);
  const md = expand('Before\n\n::program{name="hello"}\n\nAfter\n', "a test");
  const hello = readFileSync("examples/hello/main.go", "utf8").replace(/\n+$/, "");
  assert.ok(md.includes('````go title="examples/hello/main.go"\n' + hello + "\n````"));
  assert.ok(md.startsWith("Before\n\n") && md.endsWith("\n\nAfter\n"));
});

test("expand turns every directive into Markdown", () => {
  const md = expand('::recording[Caption]{name="hello"}\n::demo\n', "a test");
  assert.ok(md.startsWith("Recording: Caption."));
  assert.ok(md.includes("live demo"));
  assert.ok(!md.includes("::"));
});
