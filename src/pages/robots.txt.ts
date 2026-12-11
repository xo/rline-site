// robots.txt, at the root of the site. It allows every crawler, those that
// train models too, and names the sitemap (D11).
import type { APIRoute } from "astro";
import { siteURL } from "../lib/site.mjs";

export const GET: APIRoute = ({ site }) => {
  const sitemap = new URL("sitemap-index.xml", site ?? new URL(siteURL));
  const text = ["User-agent: *", "Allow: /", "", `Sitemap: ${sitemap}`, ""].join("\n");
  return new Response(text, { headers: { "Content-Type": "text/plain; charset=utf-8" } });
};
