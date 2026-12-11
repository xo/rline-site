// llms-full.txt: every page of the site as Markdown, in the order of the
// sidebar, in one file. Each page starts with its address. See
// src/lib/twins.ts and D9.
import type { APIRoute } from "astro";
import { siteURL } from "../lib/site.mjs";
import { pages, twin } from "../lib/twins";

export const GET: APIRoute = async ({ site }) => {
  const base = site ?? new URL(siteURL);
  const all = await pages();
  const text = all.map((p) => twin(p, base)).join("\n---\n\n");
  return new Response(text, { headers: { "Content-Type": "text/plain; charset=utf-8" } });
};
