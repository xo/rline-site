# Deploy

The repository is `github.com/xo/rline-site`. Since 2026-12-11, GitHub Pages
builds it from GitHub Actions, with the custom domain `rline.xoxo.sh`, and
the DNS of `rline.xoxo.sh` points at GitHub Pages. Another session set up the
DNS. This file says what the site expects from the host.

## The build

```bash
pnpm install --frozen-lockfile
pnpm run build
```

`pnpm run build` runs `scripts/prepare.mjs`, then `astro build`. The script
makes `public/admin/`, the colors of the code (D8) and the live demo in
`public/demo/` (D13). The colors and the demo need Go, the version that
`go.mod` names. The output is `dist/`, which is plain files.

| Variable   | What it sets                                                                                       | Default                 |
| ---------- | -------------------------------------------------------------------------------------------------- | ----------------------- |
| `SITE_URL` | the address of the site, for the canonical links, the sitemap, the Open Graph tags and `/llms.txt` | `https://rline.xoxo.sh` |

## GitHub Pages

`.github/workflows/site.yml` runs `scripts/precommit.sh` and the browser test
for every push and pull request. On `main`, it then publishes `dist/` to
GitHub Pages, when the variable `PAGES_ENABLED` of the repository is `true`.
`public/CNAME` holds `rline.xoxo.sh`.

These steps are done:

1. The source of GitHub Pages is "GitHub Actions".
2. `rline.xoxo.sh` points at GitHub Pages with a CNAME record.
3. The variable `PAGES_ENABLED` of the repository is `true`.

One step is left. Turn on "Enforce HTTPS" in the settings of GitHub Pages
when GitHub has issued the certificate for `rline.xoxo.sh`. Then open
`https://rline.xoxo.sh/` and `https://rline.xoxo.sh/robots.txt`.

## What the host must serve

- `/demo/rline.wasm.gz` as it is. The page takes the gzip off itself, so the
  host needs no `Content-Encoding`.
- A file that ends in `.md`, as `text/markdown` or `text/plain`. Either
  works for an agent.
- `/404.html` for a missing page. GitHub Pages does this by itself.

## The editor

The editor is served at `/admin/`. A save is a commit to `main`, which starts
the workflow. An editor signs in with a GitHub token that can write to
`xo/rline-site`: a fine-grained token with "Contents: read and write" for
that repository.
