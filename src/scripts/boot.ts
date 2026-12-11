// The one script of every page. It loads the player of the recordings only
// on a page that has a recording, and the live demo only on its page (D7,
// D13). Each of them loads ghostty-web later, when it is needed.

import "./code.ts";

if (document.querySelector("figure.rl-cast[data-cast]") !== null) {
  void import("./cast.ts");
}
if (document.querySelector("figure.rl-demo") !== null) {
  void import("./demo.ts");
}
