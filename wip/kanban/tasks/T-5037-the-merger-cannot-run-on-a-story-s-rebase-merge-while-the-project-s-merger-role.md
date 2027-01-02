---
id: T-5037
type: task
nature: remediation
title: The merger cannot run on a story's rebase merge while the project's merger role file does not cover one
status: backlog
parent: S-1165
owner: alex
created: 2027-01-02T11:56:05Z
updated: 2027-01-02T11:56:05Z
transitions: []
stream: S-1165
tags: [cli]
touches: [flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/guard/roles.go, flai/internal/serve/merger.go, flai/internal/serve/merger_test.go, flai/internal/serve/mergestall.go, flai/internal/serve/mergestall_test.go]
after: [T-5036]
---
# T-5037 The merger cannot run on a story's rebase merge while the project's merger role file does not cover one

## Work

It waits for T-5036, whose ADR says when a role file covers a story's rebase merge. It shares no file with T-5038 and T-5039, so the three can run together.

- **The rule.** Give `flai/internal/roles` one function that says whether a role covers a story's rebase merge: one of its `files` names the folder of the stories' worktrees, with or without the trailing slash. The folder's name is `StoryWorktrees` in `flai/internal/guard/roles.go`. `guard` imports `roles`, so move the name to `roles` and have the guard use it from there. T-5040's check uses the same function.
- **The gate.** In `flai/internal/serve`, ask it of the role file `mergerAgent` answers, for a story's rebase merge alone: in `mergerOut`, which `MergerCanRun` and `mergeStalled` ask, and in `mergerCheckFor` with a story. A template upgrade session's merger still starts with the older file.
- **The words.** The reason names the project's role file by its path, says that it predates a story's rebase merge, and says that a template upgrade brings the one that covers it. It names no command, since `TestOperatorText` refuses one in a function whose name ends in `CanRun`. `mergerCheckFor`'s refusal carries the action `actions.StartTemplateUpgrade`.

The four places that rebase a story need no change: each falls back on `MergerCanRun`'s no already, and says why.

## Done when

- [ ] A test reproduces I-0607: in a project whose merger role file has the `files` and `start` template 1.1.90 shipped, with `flai serve` serving it and `rebase-merge` on, `MergerCanRun` answers false with a reason that names the role file, and the merger's watch starts no run for a recorded round.
- [ ] `MergerCanRun` answers true with the baseline file, with no file, and with one that does not parse, each of which runs a file that covers it.
- [ ] With the older file, a template upgrade session still starts the merger.
- [ ] With the older file, an open merge of a story in review whose files wait on the merger is judged stalled, with that reason, and a merge whose blocks wait for the operator is not.
- [ ] `mergerCheckFor`'s refusal for a story carries **Start the template upgrade**, and `flai test` passes on the changed paths.

## Notes
