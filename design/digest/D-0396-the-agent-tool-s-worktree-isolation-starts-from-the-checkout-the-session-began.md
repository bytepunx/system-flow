---
id: D-0396
title: The Agent tool's worktree isolation starts from the checkout the session began in, not the story branch, so a task worktree is made by hand from story/S-nnnn
kind: decision
sources: [S-0176, S-0502, S-0417, S-0534, S-0418, S-0546, S-0549, S-0814]
topics: [orchestration, git, conventions]
paths: [design/conventions/delegation.md]
date: 2026-10-28
status: absorbed
absorbed_by: "design/system/agent-context.md#one-worktree-or-one-per-task"
asked_again: []
cited: []
---

# D-0396 The Agent tool's worktree isolation starts from the checkout the session began in, not the story branch, so a task worktree is made by hand from story/S-nnnn

S-0176 made each layer's task worktree with `git worktree add -b task/T-nnnn ... story/S-0176` "rather than by the Agent tool's worktree isolation, so each starts from the story branch and not from the checkout the session started in". The story's agent merged each task worktree back. `design/conventions/delegation.md` gives the command but not this reason, so a later story reaching for the tool's isolation would start its tasks from the wrong base.

S-0502 did the same for its layers 2 and 3: "Layers 2 and 3 ran in task worktrees (`git worktree add -b task/T-nnnn`) beside the story's, since `cmd` and `mcpserver` build `manifest` and `serve` builds `threads`; I applied each diff to the story worktree after review" (wip/archive/agents/S-0502.md, Decisions). Task worktrees also keep one task's half-done package from failing a sibling's build.

S-0417 ran its first layer the same way and for the same reason: "Layer 1 runs at once, each task in its own worktree from `story/S-0417` (`.flai-cache/worktrees/T-nnnn`): the harness and the activity code import the manifest, so a half-done edit in one would fail the others' tests. Their files are copied back to the story's worktree before each close" (wip/archive/agents/S-0417.md, Decisions).

S-0534 did it again: "Layers 2 and 3 ran their Go tasks in task worktrees (`task/T-nnnn`), since T-2283 and T-2288, and T-2284 and T-2285, build one package; I copied each back into the story worktree, their files being disjoint, and removed the worktrees" (wip/archive/agents/S-0534.md, Decisions).

S-0546 did it again, for a reason of the same kind: "T-2400 and T-2411 ran in task worktrees of their own (`task/T-nnnn`), since the sibling task's tests compile the package they changed; their files were copied into the story worktree and closed with `flai task done` there" (wip/archive/agents/S-0546.md, Decisions).

S-0549 did it again: "T-2384 ran in its own worktree, `task/T-2384`, beside T-2385 in the story's, since both build and test `flai/internal/mergequeue`; its diff was applied back to the story's worktree and the task branch removed" (wip/archive/agents/S-0549.md, Decisions).

Sources: S-0176, S-0502, S-0417, S-0534, S-0418, S-0546, S-0549.
