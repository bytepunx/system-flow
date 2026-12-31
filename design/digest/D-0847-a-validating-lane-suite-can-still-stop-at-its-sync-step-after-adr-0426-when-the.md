---
id: D-0847
title: "A validating lane suite can still stop at its sync step after ADR-0426, when the main checkout holds an uncommitted file under wip or design that both a later commit of main and the branch change; S-1104 left it, as a real conflict"
kind: decision
sources: [S-1104, I-0559]
topics: [workflow, acceptance, cli]
paths: [flai/internal/verify/story.go, flai/internal/serve/statejob.go]
date: 2026-12-31
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0847 A validating lane suite can still stop at its sync step after ADR-0426, when the main checkout holds an uncommitted file under wip or design that both a later commit of main and the branch change; S-1104 left it, as a real conflict

[ADR-0426](../adrs/0426-a-validating-lane-s-state-job-has-flai-verify-judge-the-branch-over-the-commit.md) has each suite of the validating lane's job judge the branch over the commit of main the job rebased over, with `flai verify --over`. So a later commit of main no longer stops a suite's sync step (I-0559). The step still trial-merges the branch with the main checkout's uncommitted files laid over that commit, and those files are as they stand now, not as they stood at the rebase.

S-1104 left one case of that. From its Decisions (`wip/archive/agents/S-1104.md`):

> Left as it is: when the main checkout holds an uncommitted file under wip or design that both a later commit of main and the branch change, a lane suite's trial merge can still stop at the sync step. That is a real conflict, which stopped it before S-1104 too.

So a story sent back from the lane by a stop at the sync step is not by itself I-0559 come back. The finding names the paths, and says the main checkout's uncommitted files are what the merge stops on (`pending` in `flai/internal/verify/story.go`).

Sources: S-1104, I-0559.
