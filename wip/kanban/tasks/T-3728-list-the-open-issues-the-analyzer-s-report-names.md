---
id: T-3728
type: task
nature: improvement
title: List the open issues the analyzer's report names
status: backlog
parent: S-0877
owner: alex
created: 2026-12-07T06:00:55Z
updated: 2026-12-07T06:00:55Z
transitions: []
stream: S-0877
tags: []
after: [T-3727]
---
# T-3728 List the open issues the analyzer's report names

## Work

Run `scripts/flai.sh issue list --report latest --json` from the project's main checkout, `/home/alex/git/bytepunx/system-flow`, not from this story's worktree.

## Done when

`scripts/flai.sh issue list --report latest --json` exits 0 in the main checkout.

## Notes
