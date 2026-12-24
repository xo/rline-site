// Runs before `astro dev` and `astro build`. It makes the files that the
// build needs and that git does not keep:
//
// 1. public/admin/, the web editor of the site, from cms/ and from the
//    Sveltia CMS package of package.json (D4). config.yml is cms/config.yml,
//    with one collection for each file of cms/collections/, in file name
//    order. A collection with no fields gets the fields of
//    cms/fields/page.yml. CMS_AUTH_URL fills in the sign-in service. Without
//    it, base_url is left out, and an editor signs in with a GitHub token.
//    The script of Sveltia CMS loads its fonts from cdn.jsdelivr.net. They
//    are copied from their npm packages, and the script points at the
//    copies.
// 2. src/data/generated/highlight.json: the code of the pages and of
//    examples/, colored by the program highlight/ with transit (D8). See
//    src/lib/highlight.mjs.
// 3. public/demo/: the program of examples/web built for GOOS=js
//    GOARCH=wasm and compressed with gzip, and wasm_exec.js, the loader of
//    the Go that built it (D13).
//
// The script writes over the files of an earlier run, and removes nothing.
//
//   node scripts/prepare.mjs

import { execFileSync } from "node:child_process";
import { cp, mkdir, readdir, readFile, writeFile } from "node:fs/promises";
import { join } from "node:path";
import { gzipSync } from "node:zlib";
import { parse, stringify } from "yaml";
import { write as writeHighlight } from "../src/lib/highlight.mjs";

const root = new URL("..", import.meta.url).pathname;
const adminDir = join(root, "public", "admin");
const demoDir = join(root, "public", "demo");
const sveltiaDir = join(root, "node_modules", "@sveltia", "cms", "dist");

// config.yml
const config = parse(await readFile(join(root, "cms", "config.yml"), "utf8"));
const authURL = process.env.CMS_AUTH_URL ?? "";
if (authURL === "") {
  delete config.backend.base_url;
} else {
  config.backend.base_url = authURL.replace(/\/$/, "");
}
const pageFields = parse(await readFile(join(root, "cms", "fields", "page.yml"), "utf8"));
config.collections = [];
const files = (await readdir(join(root, "cms", "collections"))).filter((f) => f.endsWith(".yml"));
for (const file of files.sort()) {
  const collection = parse(await readFile(join(root, "cms", "collections", file), "utf8"));
  if (!collection?.name) throw new Error(`cms/collections/${file} has no name`);
  if (!collection.files && !collection.fields) collection.fields = pageFields;
  config.collections.push(collection);
}
await mkdir(adminDir, { recursive: true });
const header = "# Made by scripts/prepare.mjs from cms/. Do not edit.\n";
await writeFile(join(adminDir, "config.yml"), header + stringify(config, { lineWidth: 0 }));
await cp(join(root, "cms", "admin.html"), join(adminDir, "index.html"));
await cp(join(root, "cms", "editor.js"), join(adminDir, "editor.js"));

// The fonts of Sveltia CMS, by the address that its script loads them from.
// If a new version of Sveltia CMS asks for another font, the build stops
// here: add its npm package to package.json and a line here.
const fonts = [
  [
    "https://cdn.jsdelivr.net/fontsource/fonts/source-sans-3:vf@5.3.2/latin-wght-normal.woff2",
    "@fontsource-variable/source-sans-3/files/source-sans-3-latin-wght-normal.woff2",
  ],
  [
    "https://cdn.jsdelivr.net/fontsource/fonts/source-sans-3:vf@5.3.2/latin-wght-italic.woff2",
    "@fontsource-variable/source-sans-3/files/source-sans-3-latin-wght-italic.woff2",
  ],
  [
    "https://cdn.jsdelivr.net/fontsource/fonts/noto-mono@5.3.1/latin-400-normal.woff2",
    "@fontsource/noto-mono/files/noto-mono-latin-400-normal.woff2",
  ],
  [
    "https://cdn.jsdelivr.net/fontsource/fonts/material-symbols-outlined:vf@5.3.13/latin-wght-normal.woff2",
    "@fontsource-variable/material-symbols-outlined/files/material-symbols-outlined-latin-wght-normal.woff2",
  ],
];
let script = await readFile(join(sveltiaDir, "sveltia-cms.js"), "utf8");
await mkdir(join(adminDir, "fonts"), { recursive: true });
for (const [url, file] of fonts) {
  const name = file.split("/").pop();
  if (!script.includes(url)) throw new Error(`cms: sveltia-cms.js no longer loads ${url}`);
  script = script.replaceAll(url, `/admin/fonts/${name}`);
  await cp(join(root, "node_modules", file), join(adminDir, "fonts", name));
}
const left = script.match(/https:\/\/cdn\.jsdelivr\.net\/fontsource\/[^`"')]+/);
if (left) throw new Error(`cms: sveltia-cms.js loads a font that is not served here: ${left[0]}`);
await writeFile(join(adminDir, "sveltia-cms.js"), script);

// The script loads its chunks from the directory that it is in, and from
// unpkg.com only when they are not there.
await cp(join(sveltiaDir, "chunks"), join(adminDir, "chunks"), {
  recursive: true,
  filter: (src) => !src.endsWith(".map"),
});

// The colors of the code of the pages, from the program highlight/ (D8).
const colored = writeHighlight();
console.log(`highlight: colored ${colored} blocks with transit`);

// The live demo (D13). -trimpath and -s -w leave out the paths of this
// machine and the tables for a debugger, which make the file larger.
// The program is built in node_modules/.cache/, and only the compressed
// file goes to public/demo/, which the build copies to the site.
await mkdir(demoDir, { recursive: true });
const cacheDir = join(root, "node_modules", ".cache", "rline-demo");
await mkdir(cacheDir, { recursive: true });
const wasm = join(cacheDir, "rline.wasm");
execFileSync("go", ["build", "-trimpath", "-ldflags=-s -w", "-o", wasm, "./examples/web"], {
  cwd: root,
  env: { ...process.env, GOOS: "js", GOARCH: "wasm" },
  stdio: "inherit",
});
const raw = await readFile(wasm);
const gz = gzipSync(raw, { level: 9 });
await writeFile(join(demoDir, "rline.wasm.gz"), gz);
const goroot = execFileSync("go", ["env", "GOROOT"], { cwd: root }).toString().trim();
await cp(join(goroot, "lib", "wasm", "wasm_exec.js"), join(demoDir, "wasm_exec.js"));
console.log(
  `demo: rline.wasm is ${raw.length} bytes, and ${gz.length} bytes with gzip, in public/demo/`
);

console.log(
  `cms: wrote public/admin/ with ${config.collections.length} collections` +
    (authURL === "" ? ", and sign-in with a token" : `, and sign-in through ${authURL}`)
);
