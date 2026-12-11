// Tests of src/lib/site.mjs. Run them in the repository root with:
//
//   node --test "src/lib/*.test.mjs"

import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";
import { description, rlineVersion } from "./site.mjs";

test("go.mod requires the version of rline that the pages name", () => {
  // TestTheProgramsUseTheTestedVersion of internal/repo checks the same.
  const mod = readFileSync("go.mod", "utf8");
  assert.match(mod, new RegExp(`github\\.com/xo/rline v${rlineVersion.replaceAll(".", "\\.")}\\n`));
});

test("the description says what rline is", () => {
  assert.match(description, /^rline is a readline library for Go/);
});
