---
id: T-3842
type: task
nature: remediation
title: Close I-0434 with what fixed it
status: backlog
parent: S-0913
owner: alex
created: 2026-12-09T05:06:02Z
updated: 2026-12-09T05:06:02Z
transitions: []
stream: S-0913
tags: [issues]
touches: [design/issues/I-0434-flai-guard-refuses-a-story-s-agent-a-bash-line-that-names-a-path-under-flai.md, design/issues/summary.md]
after: [T-3839]
---
# T-3842 Close I-0434 with what fixed it

## Work

Second layer: it waits for T-3839, whose fix the reason names. It shares no path with the docs task and runs beside it.

In the story's worktree, run `flai issue close I-0434 --commit --reason "<reason>"`. The reason says that flai guard's parser split a command at a brace inside a word, so a path after a brace expansion was read as the program. It also says that the parser now keeps a brace expansion in its word, with the test that reproduces the line.

## Done when

- I-0434 is closed, and its reason names the fix and its test.
- The close is committed on the story's branch.

## Notes
