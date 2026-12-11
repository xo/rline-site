// llms.txt: a short index of the site for agents, with a link to the
// Markdown twin of each page. See https://llmstxt.org, src/lib/twins.ts and
// D9.
import type { APIRoute } from "astro";
import { modulePath, pkgURL, repoURL, rlineVersion, siteURL } from "../lib/site.mjs";
import { groups, inGroup, pages, twinPath } from "../lib/twins";

export const GET: APIRoute = async ({ site }) => {
  const base = site ?? new URL(siteURL);
  const all = await pages();
  const lines = [
    "# rline",
    "",
    "> rline is a readline library for Go, written in pure Go with no cgo. It reads a line from a terminal with editing, history, completion, syntax highlighting, hints and colored output.",
    "",
    `- Module: ${modulePath}`,
    `- Version that the pages are tested with: v${rlineVersion}`,
    "- License: MIT",
    `- Install: go get ${modulePath}@v${rlineVersion}`,
    "",
    "Each link below is the Markdown of a page. Every program on the pages is a file of the repository of the site, and it compiles. /llms-full.txt holds every page in one file.",
  ];
  for (const [label, dir] of groups) {
    const ps = all.filter((p) => inGroup(p, dir));
    if (ps.length === 0) continue;
    lines.push("", `## ${label}`, "");
    for (const p of ps) {
      const desc = p.data.description ? `: ${p.data.description}` : "";
      lines.push(`- [${p.data.title}](${new URL(twinPath(p.id), base)})${desc}`);
    }
  }
  lines.push(
    "",
    "## Elsewhere",
    "",
    `- [API reference on pkg.go.dev](${pkgURL}): every type, function and option of rline.`,
    `- [Repository](${repoURL}): the source, the issues and the releases.`
  );
  return new Response(lines.join("\n") + "\n", {
    headers: { "Content-Type": "text/plain; charset=utf-8" },
  });
};
