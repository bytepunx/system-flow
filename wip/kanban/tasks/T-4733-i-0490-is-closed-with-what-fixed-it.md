---
id: T-4733
type: task
nature: improvement
title: I-0490 is closed with what fixed it
status: backlog
parent: S-1096
owner: alex
created: 2026-12-30T13:05:13Z
updated: 2026-12-30T13:05:13Z
transitions: []
stream: S-1096
tags: [cli]
touches: [design/issues/I-0490-git-state-in-the-main-checkout-that-stops-a-publish-or-a-landing-is-put-right.md, design/issues/summary.md]
after: [T-4732]
---
# T-4733 I-0490 is closed with what fixed it

## Work

Criterion 2. After T-4732, which files the issue this one's reason names and writes the same summary.

Read I-0490's Remediation section and check each step it lists as open against what was built. Then close it in the story's worktree with `flai issue close I-0490 --reason`. The reason names the six methods, the page, the notice, and the issue that holds what is left.

## Done when

- I-0490 is closed, and its reason names what fixed each of its two instances and the issue for the rest.
- `design/issues/summary.md` no longer lists it.
- `flai check --strict` passes.

## Notes
