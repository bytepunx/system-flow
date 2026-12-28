---
id: T-4552
type: task
nature: improvement
title: List the open issues the analyzer's report names
status: backlog
parent: S-1068
owner: alex
created: 2026-12-28T06:00:10Z
updated: 2026-12-28T06:00:10Z
transitions: []
stream: S-1068
tags: []
after: [T-4551]
---
# T-4552 List the open issues the analyzer's report names

## Work

Run `scripts/flai.sh issue list --report latest --json` from the project's main checkout, `/home/alex/git/bytepunx/system-flow`, not from this story's worktree.

## Done when

`scripts/flai.sh issue list --report latest --json` exits 0 in the main checkout.

## Notes
