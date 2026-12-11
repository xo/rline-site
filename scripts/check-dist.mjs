// Checks the built site in dist/ (D6, D11):
//
// - No page loads from another host: a script, a style, a font, an image, a
//   frame or a media file. A link that a reader follows is not a load. The
//   editor at dist/admin/ is not checked.
// - Each HTML page has one title, one description, one canonical link to its
//   own address, og:image, one h1 and lang="en". Each page but 404.html has
//   a link to its Markdown twin, and the twin exists.
// - robots.txt, llms.txt, llms-full.txt, the sitemap, og.png and CNAME exist.
//   The sitemap holds HTML pages only.
//
//   node scripts/check-dist.mjs

import { existsSync } from "node:fs";
import { readdir, readFile } from "node:fs/promises";
import { join, relative } from "node:path";

const root = new URL("..", import.meta.url).pathname;
const dist = join(root, "dist");
const site = new URL(process.env.SITE_URL ?? "https://rline.xoxo.sh");
const own = site.host;

async function* walk(dir) {
  for (const entry of await readdir(dir, { withFileTypes: true })) {
    const path = join(dir, entry.name);
    if (entry.isDirectory()) {
      if (path === join(dist, "admin")) continue;
      yield* walk(path);
    } else {
      yield path;
    }
  }
}

function foreign(url) {
  if (!/^(https?:)?\/\//.test(url)) return false;
  return new URL(url, "https://" + own).host !== own;
}

// The tags and attributes that load what they name. A <link> loads only for
// some values of rel.
const loads =
  /<(script|img|iframe|source|video|audio|embed|object)\b[^>]*?\s(?:src|data|poster)="([^"]+)"/gi;
const links = /<link\b([^>]*)>/gi;
const loadingRel =
  /\brel="[^"]*\b(stylesheet|preload|modulepreload|prefetch|icon|manifest|apple-touch-icon)\b/i;
const cssURL = /url\(\s*["']?([^"')]+)["']?\s*\)|@import\s+["']([^"']+)["']/gi;
const svgLoads = /\s(?:href|xlink:href|src)="([^"]+)"/gi;

/** count returns the number of matches of re in s. */
function count(s, re) {
  return [...s.matchAll(re)].length;
}

/** attr returns the value of the attribute name of the first tag that re matches. */
function attr(s, re, name) {
  const tag = s.match(re)?.[0];
  return tag?.match(new RegExp(`\\s${name}="([^"]*)"`))?.[1];
}

const problems = [];
let pages = 0;
for await (const path of walk(dist)) {
  const name = relative(dist, path);
  if (path.endsWith(".html")) {
    const html = await readFile(path, "utf8");
    for (const [, tag, url] of html.matchAll(loads)) {
      if (foreign(url)) problems.push(`${name}: <${tag}> loads ${url}`);
    }
    for (const [, attrs] of html.matchAll(links)) {
      const href = attrs.match(/\bhref="([^"]+)"/)?.[1];
      if (href && loadingRel.test(attrs) && foreign(href)) {
        problems.push(`${name}: <link> loads ${href}`);
      }
    }
    pages++;
    const is404 = name === "404.html";
    const page = "/" + name.replace(/index\.html$/, "").replace(/\.html$/, "/");
    if (count(html, /<title>[^<]+<\/title>/g) !== 1) problems.push(`${name}: not one <title>`);
    if (!/<html[^>]*\slang="en"/.test(html)) problems.push(`${name}: no lang="en"`);
    if (count(html, /<h1\b/g) !== 1) problems.push(`${name}: not one <h1>`);
    const desc = attr(html, /<meta name="description"[^>]*>/, "content");
    if (!desc) {
      problems.push(`${name}: no description`);
    } else if (!is404 && (desc.length < 120 || desc.length > 170)) {
      problems.push(`${name}: the description has ${desc.length} characters`);
    }
    const canonical = attr(html, /<link rel="canonical"[^>]*>/, "href");
    if (!is404 && canonical !== new URL(page, site).href) {
      problems.push(`${name}: the canonical link is ${canonical}, not ${new URL(page, site).href}`);
    }
    if (!attr(html, /<meta property="og:image"[^>]*>/, "content")) {
      problems.push(`${name}: no og:image`);
    }
    if (!is404) {
      const twin = attr(html, /<link rel="alternate" type="text\/markdown"[^>]*>/, "href");
      if (!twin || !existsSync(join(dist, twin))) problems.push(`${name}: no Markdown twin`);
    }
  } else if (path.endsWith(".svg")) {
    const svg = await readFile(path, "utf8");
    for (const [, url] of svg.matchAll(svgLoads)) {
      if (foreign(url)) problems.push(`${name}: loads ${url}`);
    }
    for (const [, a, b] of svg.matchAll(cssURL)) {
      if (foreign(a ?? b)) problems.push(`${name}: loads ${a ?? b}`);
    }
  } else if (path.endsWith(".css")) {
    const css = await readFile(path, "utf8");
    for (const [, a, b] of css.matchAll(cssURL)) {
      if (foreign(a ?? b)) problems.push(`${name}: loads ${a ?? b}`);
    }
  }
}

for (const f of [
  "robots.txt",
  "llms.txt",
  "llms-full.txt",
  "sitemap-index.xml",
  "og.png",
  "CNAME",
]) {
  if (!existsSync(join(dist, f))) problems.push(`${f} does not exist`);
}
if (existsSync(join(dist, "robots.txt"))) {
  const robots = await readFile(join(dist, "robots.txt"), "utf8");
  if (!robots.includes(`Sitemap: ${new URL("sitemap-index.xml", site)}`)) {
    problems.push("robots.txt does not name the sitemap");
  }
}
for await (const path of walk(dist)) {
  if (!/sitemap-\d+\.xml$/.test(path)) continue;
  const xml = await readFile(path, "utf8");
  for (const [, loc] of xml.matchAll(/<loc>([^<]+)<\/loc>/g)) {
    if (!loc.endsWith("/")) problems.push(`the sitemap holds ${loc}, which is not an HTML page`);
    if (loc.includes("/404")) problems.push(`the sitemap holds ${loc}`);
  }
}

if (problems.length > 0) {
  console.error(problems.join("\n"));
  process.exit(1);
}
console.log(`${pages} pages: each has its tags, and none loads from another host than ${own}`);
