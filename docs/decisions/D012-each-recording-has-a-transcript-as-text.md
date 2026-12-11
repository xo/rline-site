# D12. Each recording has a transcript as text

Status: Proposed.

Proposed on 2026-12-11. Next to each recording, the page holds a caption and
a transcript in a `<details>` element: the keys of the script in words, such
as "types `sel`, then presses Tab", and the text of the last screen.
`cmd/record` writes the transcript to `src/data/casts/<name>.json` with the
recording. A step of a script can say what it does in words with `say`, as
the password step does.

The transcript is text of the HTML, not only in `noscript` and never hidden
with `display: none`. The twin of the page holds the same transcript (D9).

## Why

A reader who cannot see the animation, a search engine and an agent all get
what the recording shows. The browser test compares the last screen of each
recording, as the player draws it, with the screen of its transcript.
