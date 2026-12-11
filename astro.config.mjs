// @ts-check
import { defineConfig } from "astro/config";
import { satteri } from "@astrojs/markdown-satteri";
import starlight from "@astrojs/starlight";
import starlightLinksValidator from "starlight-links-validator";
import { directives } from "./src/lib/directives.mjs";
import { description, siteURL } from "./src/lib/site.mjs";

export default defineConfig({
  // SITE_URL is the address that the build is published at. The canonical
  // links, the sitemap, robots.txt and llms.txt are made from it (D11).
  site: siteURL,
  // Each page is a folder with index.html, and its address ends with a
  // slash. A link without the slash is a redirect on GitHub Pages, so every
  // link of the site has it (D11).
  trailingSlash: "always",
  output: "static",
  build: { format: "directory" },
  markdown: { processor: satteri({ mdastPlugins: [directives()] }) },
  // The bundle of ghostty-web, which plays the recordings and draws the
  // demo, holds its WebAssembly module and is larger than the 500 kB at
  // which Vite warns. A page loads it only when it needs it (D7).
  vite: { build: { chunkSizeWarningLimit: 1000 } },
  integrations: [
    starlight({
      title: "rline",
      description,
      favicon: "/favicon.svg",
      social: [{ icon: "github", label: "GitHub", href: "https://github.com/xo/rline" }],
      editLink: { baseUrl: "https://github.com/xo/rline-site/edit/main/" },
      customCss: ["./src/styles/site.css"],
      // The code blocks have the colors of onedark, as the terminal of the
      // recordings does. transit colors Go and the shell with
      // src/lib/highlight.mjs (D8). Expressive Code colors the other blocks
      // with the same theme of Shiki.
      expressiveCode: { themes: ["one-dark-pro"] },
      components: { Head: "./src/components/Head.astro" },
      // A link to a page that does not exist stops the build. The editor,
      // the twins and the files for agents are not pages of Starlight, so
      // the check leaves them out.
      plugins: [
        starlightLinksValidator({
          exclude: ({ link }) =>
            link === "/admin/" ||
            link === "/llms.txt" ||
            link === "/llms-full.txt" ||
            link === "/robots.txt" ||
            link.endsWith(".md"),
        }),
      ],
      sidebar: [
        { label: "Get started", items: [{ autogenerate: { directory: "start" } }] },
        { label: "Guides", items: [{ autogenerate: { directory: "guides" } }] },
        { label: "Try it", link: "/demo/" },
        {
          label: "Compare and migrate",
          items: [
            { label: "Go readline libraries compared", link: "/compare/" },
            { autogenerate: { directory: "migrate" } },
          ],
        },
        { label: "Project", items: [{ autogenerate: { directory: "project" } }] },
      ],
    }),
  ],
});
