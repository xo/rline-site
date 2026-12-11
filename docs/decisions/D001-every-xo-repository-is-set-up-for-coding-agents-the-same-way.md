# D1. Every xo repository is set up for coding agents the same way

Status: Proposed.

Proposed on 2026-12-11. The maintainer decided on 2026-09-27 that every
repository in the `xo` namespace is set up for coding agents the same way.
dbmeta records the standard as its D110. This decision proposes to adopt it
for rline-site, as usql-site and chromedp-site do.

## The files

In the root:

- `README.md`, for a person who finds the project.
- `AGENTS.md`, which holds the rules for a coding agent.
- `CLAUDE.md`, which holds one line, `@AGENTS.md`, so that Claude Code reads
  the same rules. It is a file and not a symbolic link.
- `CONTRIBUTING.md`, for a person who changes the project, with the command
  that installs the agent skills.
- `skills-lock.json`, which names the source of each skill.
- `.gitignore`, which ignores `.claude/settings.local.json`.
- `.gitattributes`, which holds `* text=auto eol=lf`.

In `docs/`: `PLAN.md`, `BACKLOG.md`, and `decisions/` with one file per
decision and an index.

## The skills

The repository commits `simple-english` and `go-pedantry`, each as an ordinary
folder in `.agents/skills/<name>` and in `.claude/skills/<name>`. They are
copies of the folders of usql-site. `TestSkillsAreCopies` fails on a link, on
a missing copy and on two copies that differ.

## The tests

`internal/repo` checks the files: `TestClaudeImportsAgents`,
`TestTheRootHoldsFourDocuments`, `TestEveryDocumentIsInTheTable`,
`TestSkillsAreCopies`, `TestTheDecisionIndexIsComplete` and
`TestNoDecisionIsDecided`.
