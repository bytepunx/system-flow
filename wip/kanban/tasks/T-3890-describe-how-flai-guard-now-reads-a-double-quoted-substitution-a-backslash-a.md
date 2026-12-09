---
id: T-3890
type: task
nature: improvement
title: Describe how flai guard now reads a double-quoted substitution, a backslash, a variable, a piped script, and -h
status: backlog
parent: S-0919
owner: alex
created: 2026-12-09T05:08:12Z
updated: 2026-12-09T05:08:12Z
transitions: []
stream: S-0919
tags: [docs, guard]
touches: [docs/users/flai.md, design/system/flai-cli.md, design/system/agent-context.md]
after: [T-3887]
---
# T-3890 Describe how flai guard now reads a double-quoted substitution, a backslash, a variable, a piped script, and -h

## Work

Bring the design and the docs in step with what T-3879, T-3881, T-3883, and T-3887 built, citing T-3876's ADR. It waits for T-3887, the last of them, so that it describes what was built rather than what was planned.

- `docs/users/flai.md` § Sub-agents: replace the sentence that a command hidden on purpose, in a variable or with a backslash in its name, gets past the guard with what the guard now reads and what it refuses, with one example of a refusal. Keep the limit that still stands, a file a script or an interpreter writes, as the ADR words it.
- `design/system/flai-cli.md`, the `flai guard` row: how a line is split, now with double-quoted substitutions, backslashes, the line's own assignments, and a shell's piped or named script, and the help pass-over read with flags' values.
- `design/system/agent-context.md`, the guard paragraph that names the heredoc rule of S-0246: the same, in a sentence.

## Done when

- The three documents say what the guard reads of each form I-0442 names and link the ADR, with no line left saying a backslash or a variable hides a command.
- `flai test` on the three paths passes, the markdown lint among its tiers, and `flai check --strict` is clean.

## Notes
