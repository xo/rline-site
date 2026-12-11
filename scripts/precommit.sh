#!/usr/bin/env bash
# The local check. It runs every check of the repository and prints one
# verdict, PASS or FAIL, on its last line. Run it in the repository root:
#
#   bash scripts/precommit.sh
#
# The browser test in test/ runs only when RLINE_SITE_BROWSER_TEST is set,
# so this script vets it and does not run it. CONTRIBUTING.md says how to
# run it.

set -uo pipefail
cd "$(dirname "$0")/.."
export GOWORK=off

failed=()

step() {
  local name=$1
  shift
  echo "== $name"
  if ! "$@"; then
    failed+=("$name")
  fi
}

gofmt_clean() {
  local files
  files=$(gofmt -l cmd internal examples test highlight)
  if [ -n "$files" ]; then
    echo "gofmt would change:"
    echo "$files"
    return 1
  fi
}

vet_web() {
  GOOS=js GOARCH=wasm go vet ./examples/web
}

step gofmt gofmt_clean
step "go vet" go vet ./cmd/... ./internal/... ./examples/...
step "go vet web" vet_web
step "go test" go test ./cmd/... ./internal/...
# test/ and highlight/ are modules of their own, so that chromedp and
# transit stay out of the root go.mod (D7, D8).
step "go vet test" go -C test vet ./...
step "go vet highlight" go -C highlight vet ./...
step "go test highlight" go -C highlight test ./...
step "node test" node --test "src/lib/*.test.mjs"
step prettier pnpm exec prettier --check .
step "astro check" pnpm exec astro check
step build pnpm --silent run build
step "check dist" node scripts/check-dist.mjs

echo
if [ ${#failed[@]} -eq 0 ]; then
  echo "PASS"
else
  echo "FAIL: ${failed[*]}"
  exit 1
fi
