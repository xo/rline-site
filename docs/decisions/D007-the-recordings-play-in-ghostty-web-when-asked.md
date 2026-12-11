# D7. The recordings play in ghostty-web, when asked

Status: Proposed.

Proposed on 2026-12-11. A recording plays in a terminal of ghostty-web, with
the player of usql-site in `src/scripts/cast.ts`: a window with three dots, a
play button over the last frame, and the controls under it. Three things
differ from usql-site:

- A page loads the player only when it has a recording, and the player loads
  ghostty-web only when a recording comes within 400 pixels of the viewport,
  or when a reader presses its button. A page with no recording loads
  neither.
- Before ghostty-web loads, the figure shows the text of the last screen in a
  box of the size of the terminal, so that the page does not move when the
  terminal takes its place.
- Nothing plays by itself.

## Why

ghostty-web holds its WebAssembly module, and is larger than the rest of a
page. A reader who does not scroll to a recording does not download it. The
box of the right size keeps the layout still, which a reader and a search
engine both notice.
