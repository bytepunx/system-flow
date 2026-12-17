---
id: T-4193
type: task
nature: improvement
title: Close I-0469 naming flai touches suggest --refs and the planner's guidance
status: backlog
parent: S-0988
owner: alex
created: 2026-12-17T08:33:57Z
updated: 2026-12-17T08:33:57Z
transitions: []
stream: S-0988
tags: [flai, issues]
touches: [design/issues/I-0469-a-planner-s-touches-for-a-removal-story-miss-the-callers-of-what-it-removes.md, design/issues/summary.md]
after: [T-4190, T-4191]
---
# T-4193 Close I-0469 naming flai touches suggest --refs and the planner's guidance

## Work

Close the issue with `flai issue close I-0469 --reason "<reason>"` in the story's worktree, the reason saying what fixed it: `flai touches suggest --refs` lists the files that name what a story removes or renames, which co-change missed in S-0945, and the planner's role file and convention tell it to run it on each such name and keep what it lists among the touches. Name S-0988.

It waits for T-4190 and T-4191, so the issue is closed only once the flag and the guidance it names are written.

## Done when

- `flai issue show I-0469` reports it closed with that reason, and `design/issues/summary.md` no longer lists it.
- `flai check --strict` is clean on both files.

## Notes
