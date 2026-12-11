# Deploy

The repository is `github.com/xo/rline-site`. On 2026-12-11 it holds the
site, and GitHub Pages is on for it with the custom domain `rline.xoxo.sh`.
Pages still uses the "Deploy from a branch" source, so it serves the files of
`main` as they are, and not the built site. Another session sets up the
hosting, the DNS and TLS. This file says what the site expects from them.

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

The steps that are left, in order:

1. Change the source of GitHub Pages to "GitHub Actions".
2. Point `rline.xoxo.sh` at GitHub Pages with a CNAME record. Turn on
   "Enforce HTTPS" when the certificate is ready.
3. Set the variable `PAGES_ENABLED` of the repository to `true`.
4. Open `https://rline.xoxo.sh/` and `https://rline.xoxo.sh/robots.txt`.

The file `CNAME` in the root of the repository was made with the repository,
for the "Deploy from a branch" source. A deploy from GitHub Actions does not
read it. Delete it after step 1.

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
