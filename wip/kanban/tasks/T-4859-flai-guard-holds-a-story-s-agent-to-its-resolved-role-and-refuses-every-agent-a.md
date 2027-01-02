---
id: T-4859
type: task
nature: feature
title: flai guard holds a story's agent to its resolved role, and refuses every agent a change of the role that works a story
status: backlog
parent: S-1005
owner: alex
created: 2026-12-31T22:45:22Z
updated: 2027-01-02T09:10:50Z
transitions: []
stream: S-1005
tags: [cli]
touches: [flai/internal/guard/roles.go, flai/internal/guard/roles_test.go, flai/internal/guard/storyrole.go, flai/internal/guard/storyrole_test.go, flai/internal/guard/call.go, flai/internal/guard/claudecode.go, flai/internal/guard/opencode.go, flai/cmd/guard.go, flai/cmd/guard_test.go, flai/cmd/guard_roles_test.go, flai/cmd/mcp_judge.go, flai/cmd/mcp_judge_test.go, docs/users/flai-reference.md]
after: [T-4260, T-4262]
---
# T-4859 flai guard holds a story's agent to its resolved role, and refuses every agent a change of the role that works a story

## Work

Make `flai guard` judge a story's agent by the grants of the role that works its story, in place of `story.md`'s: in the hook (`flai/cmd/guard.go`) and in the HTTP MCP server's judge (`flai/cmd/mcp_judge.go`). Then refuse every session `flai serve` started, and every sub-agent, a change of the `role` of a story or an epic, whatever a role file grants, as S-0997's ADR decides. The operator's own session may change it. Say both in `flai guard`'s help and run `make flai-reference`.

Waits for T-4260, whose resolution it calls, and for T-4262, which changes the same Go package, `flai/cmd`, and the same generated reference.

## Done when

- Tests cover a story on a second role, whose agent is allowed a call that role grants and `story.md` does not, and refused one that `story.md` alone grants, through the hook and through the HTTP server's judge.
- Tests cover a story whose role's file is gone and one whose file does not parse: each is granted nothing beyond the floor, and the refusal names the file. A story with no role is judged as before.
- Tests cover a copy of the role file or of the manifest changed in the story's worktree alone, which changes no grant.
- Tests refuse the role's change, through `flai edit`, `item_edit`, and each other way the ADR closes, to a story's agent, its sub-agent, the planner, and the orchestrator with every permission on. The refusal says the operator changes it. The operator's own session passes, and so does an edit of the item that leaves the role alone.
- `TestReferenceIsCurrent` and every existing guard test pass.

## Notes

- Cut from T-4261 by planner-S-1005 on 2026-12-31, as confirmed on TH-1721.
- **Which copies.** Read the story and its epic from the main checkout's `wip/`, as `workitem.Repo` does from a worktree; a container mounts it. Read the role files and the manifest's mapping as the main branch has them, with git, as S-1002's T-4248 does. A container mounts no `design/` of the main checkout, and the agent may edit its worktree's copies. Follow S-0997's ADR where it says otherwise.
- **The refusal** follows `flai/internal/guard/shared.go`, which holds the shared paths for the same callers and comes before any role's rules in `Decide`. `storyrole.go` is a new file beside it.
- **A direct edit of the item's file.** The guard judges only a `Write` of the whole file (ADR-0298), and `Call` carries no text for an `Edit`. If the ADR closes this way too, `claudecode.go` and `opencode.go` must give `Call` what the edit changes. If it leaves it open, drop the two files from the touches.
- **Creating an item.** If T-4259 lets `item_new` or `flai story new` set the role, refuse it there too, or a planner could draft a story on a role of its choice.
- The manifest's mapping is not refused here. Who accepts a story that changes it is asked on TH-1721.
- Planner (planner-E-0040, 2027-01-02): the delegate confirmed the answer on TH-1721. T-4956 holds a story that changes the mapping for the operator.
