// The Markdown twin of each page, at the address of the page with .md, such
// as /start/install.md. See src/lib/twins.ts and D9.
import type { APIRoute, GetStaticPaths } from "astro";
import { siteURL } from "../lib/site.mjs";
import { pages, twin } from "../lib/twins";

export const getStaticPaths: GetStaticPaths = async () =>
  (await pages()).map((page) => ({ params: { slug: page.id }, props: { page } }));

export const GET: APIRoute = ({ props, site }) =>
  new Response(twin(props.page, site ?? new URL(siteURL)), {
    headers: { "Content-Type": "text/markdown; charset=utf-8" },
  });
