---
id: T-4065
type: task
nature: improvement
title: List the open issues the analyzer's report names
status: backlog
parent: S-0959
owner: alex
created: 2026-12-14T06:00:14Z
updated: 2026-12-14T06:00:14Z
transitions: []
stream: S-0959
tags: []
after: [T-4064]
---
# T-4065 List the open issues the analyzer's report names

## Work

Run `scripts/flai.sh issue list --report latest --json` from the project's main checkout, `/home/alex/git/bytepunx/system-flow`, not from this story's worktree.

## Done when

`scripts/flai.sh issue list --report latest --json` exits 0 in the main checkout.

## Notes
