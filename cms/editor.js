// The editor components of the site, for the Markdown body of a page. Each
// one turns a directive of the Markdown into a form and back. Each directive
// is one that src/lib/directives.mjs reads (D4).

/** escape returns s with the characters that HTML reads replaced. */
function escape(s) {
  return String(s ?? "")
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

const namePattern = ["^[a-z0-9][a-z0-9-]*$", "Use a-z, 0-9 and -"];

// ::recording[Caption]{name="sql"}
CMS.registerEditorComponent({
  id: "recording",
  label: "Recording",
  fields: [
    {
      name: "name",
      label: "Recording (the name of its script in recordings/, without .yml)",
      widget: "string",
      pattern: namePattern,
    },
    { name: "caption", label: "Caption", widget: "string", required: false },
  ],
  pattern: /^::recording\[([^\]\n]*)\]\{name="([a-z0-9-]+)"\}$/m,
  fromBlock: (match) => ({ caption: match[1], name: match[2] }),
  toBlock: ({ name, caption }) =>
    `::recording[${(caption ?? "").replaceAll("]", "")}]{name="${name ?? ""}"}`,
  toPreview: ({ name, caption }) =>
    `<p><strong>Recording ${escape(name)}</strong>: ${escape(caption)}</p>`,
});

// ::program{name="hello"} and ::program{name="web" file="main.go"}
CMS.registerEditorComponent({
  id: "program",
  label: "Program from examples/",
  fields: [
    {
      name: "name",
      label: "Program (its folder in examples/)",
      widget: "string",
      pattern: namePattern,
    },
    {
      name: "file",
      label: "One file of the program, such as main.go (empty for every file)",
      widget: "string",
      required: false,
      pattern: ["^([a-z0-9_]+\\.go)?$", "Use the name of a .go file, or leave it empty"],
    },
  ],
  pattern: /^::program\{name="([a-z0-9-]+)"(?: file="([a-z0-9_]+\.go)")?\}$/m,
  fromBlock: (match) => ({ name: match[1], file: match[2] ?? "" }),
  toBlock: ({ name, file }) =>
    `::program{name="${name ?? ""}"` + (file ? ` file="${file}"` : "") + "}",
  toPreview: ({ name, file }) =>
    `<p><strong>Program examples/${escape(name)}/${escape(file || "")}</strong></p>`,
});

// ::demo
CMS.registerEditorComponent({
  id: "demo",
  label: "Live demo",
  fields: [],
  pattern: /^::demo$/m,
  fromBlock: () => ({}),
  toBlock: () => "::demo",
  toPreview: () => "<p><strong>The live demo</strong></p>",
});
