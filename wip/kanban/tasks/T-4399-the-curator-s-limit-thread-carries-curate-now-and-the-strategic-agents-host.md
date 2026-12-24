---
id: T-4399
type: task
nature: improvement
title: The curator's limit thread carries Curate now, and the strategic agents' host action texts carry Turn on
status: backlog
parent: S-1034
owner: alex
created: 2026-12-23T03:53:39Z
updated: 2026-12-23T03:53:39Z
transitions: []
stream: S-1034
tags: [cli]
touches: [flai/internal/serve/curate.go, flai/internal/serve/curate_test.go, flai/internal/serve/role.go, flai/internal/serve/role_test.go, flai/internal/serve/plan.go, flai/internal/serve/plan_test.go, flai/internal/serve/analyze.go, flai/internal/serve/analyze_test.go, flai/internal/serve/assistant.go, flai/internal/serve/assistant_test.go]
after: [T-4397]
---
# T-4399 The curator's limit thread carries Curate now, and the strategic agents' host action texts carry Turn on

## Work

Criteria 2 and 5. It waits for T-4397, whose constructors it uses.

- `curateLimitText` (`flai/internal/serve/curate.go`, about line 353): `curate.run`.
- The activity-to-command map in `flai/internal/serve/role.go` (about lines 52–57 and 176), `plan.go` (about line 147), `analyze.go` (about line 161), and `assistant.go` (about line 83 and `assistantStarter.Check` near 145): `settings.action` for the host action each names. `flai mcp start` in `assistant.go` keeps its words unless S-1030 settled it otherwise.

## Done when

- Tests in each file's `_test.go` find the action.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
