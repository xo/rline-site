# Decisions

Every decision of this project is a file in this folder, one per decision,
named by its number and its title. This table is the index. Find the number
here, then open the file.

Each file opens with its status. "Decided" means a maintainer chose it.
"Proposed" means an agent or a peer session suggested it and no maintainer
has confirmed it. Every decision here is Proposed, because a session wrote
the first draft of the site and no maintainer has reviewed it yet.
`TestNoDecisionIsDecided` holds that until a maintainer decides one. A
maintainer who decides one changes its status and that test in the same
change.

A decision that changes an earlier one says so in its status, as "Amends D1",
and the earlier one says it back, as "Amended by D3". A new decision gets the
next number and a file of its own, named `D<nnn>-<title>.md` with the number
in three digits. Add its row here. `TestTheDecisionIndexIsComplete` fails
when a decision has no row or a row is wrong.

| #                                                                          | Decision                                                     | Status   |
| -------------------------------------------------------------------------- | ------------------------------------------------------------ | -------- |
| [D1](D001-every-xo-repository-is-set-up-for-coding-agents-the-same-way.md) | Every xo repository is set up for coding agents the same way | Proposed |
| [D2](D002-the-site-is-static-and-its-pages-are-in-this-repository.md)      | The site is static, and its pages are in this repository     | Proposed |
| [D3](D003-astro-and-starlight-build-the-site.md)                           | Astro and Starlight build the site                           | Proposed |
| [D4](D004-a-page-is-markdown-and-more-is-a-directive.md)                   | A page is Markdown, and more is a directive                  | Proposed |
| [D5](D005-a-program-makes-the-recordings-from-scripts.md)                  | A program makes the recordings from scripts                  | Proposed |
| [D6](D006-the-pages-load-nothing-from-another-host.md)                     | The pages load nothing from another host                     | Proposed |
| [D7](D007-the-recordings-play-in-ghostty-web-when-asked.md)                | The recordings play in ghostty-web, when asked               | Proposed |
| [D8](D008-the-code-has-the-colors-of-transit.md)                           | The code has the colors of transit                           | Proposed |
| [D9](D009-every-page-has-a-markdown-twin-and-the-site-has-llms-txt.md)     | Every page has a Markdown twin, and the site has llms.txt    | Proposed |
| [D10](D010-the-programs-are-in-examples-and-built-against-the-release.md)  | The programs are in examples/, and built against the release | Proposed |
| [D11](D011-the-site-is-made-to-be-found.md)                                | The site is made to be found                                 | Proposed |
| [D12](D012-each-recording-has-a-transcript-as-text.md)                     | Each recording has a transcript as text                      | Proposed |
| [D13](D013-the-live-demo-runs-rline-in-webassembly.md)                     | The live demo runs rline in WebAssembly                      | Proposed |
