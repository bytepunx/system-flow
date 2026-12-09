---
id: T-3854
type: task
nature: remediation
title: Close I-0427 with the fix that ended it
status: backlog
parent: S-0911
owner: alex
created: 2026-12-09T05:06:42Z
updated: 2026-12-09T05:06:42Z
transitions: []
stream: S-0911
tags: [issues]
touches: [design/issues/I-0427-a-story-made-from-an-issue-that-is-still-uncommitted-in-the-main-checkout.md, design/issues/summary.md]
after: [T-3851]
---
# T-3854 Close I-0427 with the fix that ended it

## Work

Close I-0427 from the story's worktree with `flai issue close I-0427 --reason "<what fixed it>" --commit`, naming S-0911, the ADR, and the change that ended the cause. It waits for T-3851 because the reason names the fix as built and documented. I-0427 is committed on main, so the worktree holds it.

## Done when

- I-0427 is closed on the story's branch with a reason naming S-0911 and its ADR, and `design/issues/summary.md` no longer lists it.

## Notes
