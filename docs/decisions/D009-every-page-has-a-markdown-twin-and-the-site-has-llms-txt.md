# D9. Every page has a Markdown twin, and the site has llms.txt

Status: Proposed.

Proposed on 2026-12-11. Every page has a twin in plain Markdown at its
address with `.md`, such as `/start/install.md`. The twin is the Markdown of
the page with each directive replaced by Markdown: a program becomes its
files in code blocks, and a recording becomes its transcript. `/llms.txt`
is a short index with a link to each twin, and `/llms-full.txt` joins every
twin, each with the address of its page. This is the approach of
chromedp-site.

## Why

An agent that reads the site gets the facts of a page without its HTML and
its scripts. The page and the twin come from the same file, so they hold the
same facts.

## The twins and search engines

Each HTML page links to its twin with `<link rel="alternate"
type="text/markdown">`. The twins are not in the sitemap. GitHub Pages cannot
send a `Link` header with a canonical address for a file, so a twin cannot
point a search engine at its page. Leaving the twins out of the sitemap keeps
a search engine from treating them as pages of their own (D11).
