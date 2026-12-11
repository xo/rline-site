// The text of the Markdown twins of the pages, of llms.txt and of
// llms-full.txt, for agents. A twin is the Markdown file of a page, with each
// directive replaced by Markdown (src/lib/directives.mjs). The pages and the
// twins come from the same files, so they hold the same facts. See D9.
import { getCollection, type CollectionEntry } from "astro:content";
import { expand } from "./directives.mjs";

type Page = CollectionEntry<"docs">;

/**
 * The groups of the sidebar, in its order, with the folder or the page of
 * each. A group is a folder, or one page, such as demo for /demo/.
 */
export const groups: [string, string][] = [
  ["Get started", "start"],
  ["Guides", "guides"],
  ["Try it", "demo"],
  ["Compare", "compare"],
  ["Migrate", "migrate"],
  ["Project", "project"],
];

/** inGroup reports whether a page is in the group of dir. */
export function inGroup(p: { id: string }, dir: string): boolean {
  return p.id === dir || p.id.startsWith(dir + "/");
}

/** pages returns the pages of the site, in the order of the sidebar. */
export async function pages(): Promise<Page[]> {
  const all = await getCollection("docs");
  const order = (p: Page) => p.data.sidebar?.order ?? 1000;
  const out: Page[] = all.filter((p) => p.id === "index");
  for (const [, dir] of groups) {
    out.push(
      ...all
        .filter((p) => inGroup(p, dir))
        .sort((a, b) => order(a) - order(b) || a.data.title.localeCompare(b.data.title))
    );
  }
  return out;
}

/** twinPath returns the address of the twin of a page, such as /start/install.md. */
export function twinPath(id: string): string {
  return `/${id}.md`;
}

/** pagePath returns the address of a page, such as /start/install/. */
export function pagePath(id: string): string {
  return id === "index" ? "/" : `/${id}/`;
}

/** twin returns the Markdown twin of a page. */
export function twin(p: Page, site: URL): string {
  const head = [`# ${p.data.title}`, ""];
  if (p.data.description) head.push(`> ${p.data.description}`, "");
  head.push(`The page: ${new URL(pagePath(p.id), site)}`, "", "");
  return head.join("\n") + expand(p.body ?? "", `src/content/docs/${p.id}.md`).trim() + "\n";
}
