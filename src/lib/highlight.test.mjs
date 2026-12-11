// Tests of src/lib/highlight.mjs. They run highlight/, so they need Go. Run
// them in the repository root with:
//
//   node --test "src/lib/*.test.mjs"

import assert from "node:assert/strict";
import { test } from "node:test";
import { codeHTML, collect, key, write } from "./highlight.mjs";

test("the key of a text is the key of highlight/main.go", () => {
  // TestKey of highlight/main_test.go checks the same key.
  assert.equal(
    key("go", "package main"),
    "go:512843855fcc92a51c810b1b58e0731c01eac9a6a23c157bfa02aad71edffbe7"
  );
  assert.equal(key("go", "package main\n\n"), key("go", "package main"));
  assert.notEqual(key("sh", "package main"), key("go", "package main"));
});

test("collect finds the code blocks of the pages and the programs", () => {
  const blocks = collect();
  assert.ok(
    blocks.some((b) => b.language === "sh" && b.text.startsWith("go get github.com/xo/rline"))
  );
  assert.ok(blocks.some((b) => b.language === "go" && b.text.includes("Command hello")));
});

test("codeHTML gives a program its colors, one line of HTML", () => {
  write();
  const html = codeHTML("sh", "go get github.com/xo/rline@v0.18.0");
  assert.ok(html, "highlight.json does not hold the install command");
  assert.ok(html.includes('<span style="color:#61afef">go</span>'));
  assert.ok(html.includes("rl-code--terminal"));
  assert.ok(!html.includes("\n"));
  assert.equal(codeHTML("go", "not a block of any page"), undefined);
});
