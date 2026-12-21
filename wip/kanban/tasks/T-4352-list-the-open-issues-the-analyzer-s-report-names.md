---
id: T-4352
type: task
nature: improvement
title: List the open issues the analyzer's report names
status: backlog
parent: S-1025
owner: alex
created: 2026-12-21T06:00:06Z
updated: 2026-12-21T06:00:06Z
transitions: []
stream: S-1025
tags: []
after: [T-4351]
---
# T-4352 List the open issues the analyzer's report names

## Work

Run `scripts/flai.sh issue list --report latest --json` from the project's main checkout, `/home/alex/git/bytepunx/system-flow`, not from this story's worktree.

## Done when

`scripts/flai.sh issue list --report latest --json` exits 0 in the main checkout.

## Notes
