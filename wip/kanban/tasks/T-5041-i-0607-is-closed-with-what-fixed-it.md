---
id: T-5041
type: task
nature: remediation
title: I-0607 is closed with what fixed it
status: backlog
parent: S-1165
owner: alex
created: 2027-01-02T11:56:36Z
updated: 2027-01-02T11:56:36Z
transitions: []
stream: S-1165
tags: [cli]
touches: [design/issues/I-0607-flai-serve-starts-the-merger-for-a-story-s-rebase-merge-without-checking-that.md, design/issues/summary.md]
after: [T-5037, T-5038, T-5040]
---
# T-5041 I-0607 is closed with what fixed it

## Work

It waits for T-5037, T-5038, and T-5040, which each fix one part of what the issue proposes.

Close the issue from the worktree with `flai issue close I-0607 --reason`, naming the ADR, the three fixes, and the test that reproduces authstar's merger role file. Say that a project on an older template gets its conflicts settled by the story's agent from this story's flai release on, and by the merger once it upgrades its template.

## Done when

- [ ] I-0607 is closed with a reason that names the ADR, the fixes, and the test, and `design/issues/summary.md` no longer lists it as open.
- [ ] `flai check --strict` passes.

## Notes
