---
id: T-3841
type: task
nature: remediation
title: Say in kluster.md and the users' guide that a brace expansion stays in its word for flai guard
status: backlog
parent: S-0913
owner: alex
created: 2026-12-09T05:05:58Z
updated: 2026-12-09T05:05:58Z
transitions: []
stream: S-0913
tags: [docs, guard]
touches: [design/system/kluster.md, docs/users/flai.md]
after: [T-3839]
---
# T-3841 Say in kluster.md and the users' guide that a brace expansion stays in its word for flai guard

## Work

Second layer: it waits for T-3839, since it describes the split T-3839 builds.

- In `design/system/kluster.md`, in the bullet "What `flai guard` refuses on every line", add one sentence: a path that names a `kluster` folder in an argument is no program, even with a brace expansion beside it, since the guard keeps a brace expansion inside its word (S-0913, I-0434).
- In `docs/users/flai.md`, in the paragraph that begins "The guard looks at every word of a command line", add one sentence: a brace expansion such as `dir/{a,b}.go` is one word, and only a group's `{` and `}` split commands.

Bump each document's `updated`.

## Done when

- Both sentences are written and say what T-3839 built.
- The markdown lint passes on both files.

## Notes
