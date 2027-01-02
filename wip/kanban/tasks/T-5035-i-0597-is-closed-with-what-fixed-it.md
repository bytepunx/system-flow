---
id: T-5035
type: task
nature: remediation
title: I-0597 is closed with what fixed it
status: backlog
parent: S-1164
owner: alex
created: 2027-01-02T11:50:22Z
updated: 2027-01-02T11:50:22Z
transitions: []
stream: S-1164
tags: [cli]
touches: [design/issues/I-0597-permission-prompt-takes-the-dashboard-s-own-resolved-entry-as-the-owner-s.md, design/issues/summary.md]
after: [T-5033]
---
# T-5035 I-0597 is closed with what fixed it

## Work

It waits for T-5033, whose test shows that the cause is gone.

Close the issue from the worktree with `flai issue close I-0597 --reason`, naming the ADR, the fix, and the test that reproduces TH-1765. Name D-0843 too, the digest entry that tells agents what a resolve with no reason does on a permission thread, and say that it no longer holds from this story's release on, so that the curator absorbs it.

## Done when

- [ ] I-0597 is closed with a reason that names the ADR, the fix, the test, and D-0843, and `design/issues/summary.md` no longer lists it as open.
- [ ] `flai check --strict` passes.

## Notes
