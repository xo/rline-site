// The facts about the site and about rline that more than one file needs:
// the address, the version of rline that the pages are tested with, and the
// one-line description. go.mod requires the same version, and
// src/lib/site.test.mjs makes sure of it.

/** siteURL is the address that the build is published at, from SITE_URL (D11). */
export const siteURL = (process.env.SITE_URL ?? "https://rline.xoxo.sh").replace(/\/*$/, "/");

/** rlineVersion is the release of rline that every program of examples/ is built with. */
export const rlineVersion = "0.19.0";

/** modulePath is the module path of rline. */
export const modulePath = "github.com/xo/rline";

/** repoURL is the repository of rline. */
export const repoURL = "https://github.com/xo/rline";

/** pkgURL is the documentation of the API of rline. */
export const pkgURL = "https://pkg.go.dev/github.com/xo/rline";

/** description says what rline is, in one sentence. */
export const description =
  "rline is a readline library for Go, written in pure Go with no cgo: line editing, history, completion, highlighting and hints in a terminal.";
