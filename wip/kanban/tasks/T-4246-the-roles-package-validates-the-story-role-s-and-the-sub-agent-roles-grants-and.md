---
id: T-4246
type: task
nature: feature
title: The roles package validates the story role's and the sub-agent roles' grants, and the floor no file loosens
status: backlog
parent: S-1002
owner: alex
created: 2026-12-17T21:13:01Z
updated: 2027-01-02T09:10:14Z
transitions: []
stream: S-1002
tags: [cli]
touches: [flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/roles/conditions.go, flai/internal/roles/conditions_test.go, flai/internal/roles/story.go, flai/internal/roles/story_test.go, flai/internal/check/check_roles.go, flai/internal/check/roles_test.go, flai/internal/workitem/front-matter-fields.txt]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 12
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 3
          output: 22
          cache_read: 118409
          cache_write: 35715
          cost: 0.1976
---
# T-4246 The roles package validates the story role's and the sub-agent roles' grants, and the floor no file loosens

## Work

Validate the story role's and each sub-agent role's `tools`, `commands`, and `files` as `checker.grant` does a strategic role's, with any conditions the ADR adds for them. Write the floor the ADR settles as `Never` rows in `conditions.go`, so `flai check` reports `roles.grant` for a file that names a floor call: acceptance, push and publish, protected paths, writes under `.claude/` while `auto-approve` is off, kluster outside its tools, the shared paths, `flai criteria waive` and `unwaive` (ADR-0379), the host's configuration, and a sub-agent's changes to items, threads, conversations, and history. Waits for no task.

## Done when

- `roles_test.go` and `conditions_test.go` cover a valid grant, each floor call, and an unknown condition.

## Notes
- Planner (planner-S-1002, 2026-12-29, revised 2026-12-31), from the code. Each point follows S-0997's ADR where it says otherwise:
  - **The settings do not gate these roles.** `checker.grant` in `roles.go` reports a call in `Gated` or `PlainGated`, such as `item_edit`, `item_move`, `flai move`, or `git commit`, unless it stands under a permission. The story's agent makes these calls every day and has no permissions. Judge its file and the sub-agents' by the floor alone.
  - **The `Never` rows for git.** The rows for `git add`, `git commit`, `git switch`, and the like forbid them "in this project". The story's agent commits in its worktree, so those rows do not hold it. `git push` still does. `works_story` already clears the rows marked `StoryAgent`.
  - **`files`.** `checker.folder` refuses the project root, `.claude/`, and the workflows folder, and the story's agent edits its whole worktree. As confirmed on TH-1534, the worktree is the agent's without an entry, as today, and no entry may name those folders.
  - **Conditions.** Today's rules for a sub-agent need two that `conditions.go` lacks: `adr_new` and `flai adr new`, `topics`, and `accept` without a commit (ADR-0127), and `flai components serve` for a sub-agent that is not read-only (ADR-0186).
  - **`flai mcp`.** `Never` has no row for it, though it prints the HTTP MCP server's token (`flai mcp token`) or serves the tools with no gate over them. The floor refuses it to a story's agent, so without the row `flai check` would pass a `story.md` that names it (criteria 1 and 5). A shell line that takes the bearer is no call a file can name, so it needs no row.
- Planner (planner-E-0040, 2027-01-02):
  - **`flai mcp` is in the floor**, as confirmed on TH-1534: add its `Never` row.
  - **Rows that are there already.** Since ADR-0433 `Never` holds `flai thread confirm`, `decide`, and `overrule`, and `flai preference add` and `strike`. They hold the story role and the sub-agents' too. Test that a `story.md` naming one is `roles.grant`.
  - **An unknown condition** drops the whole call, and `flai check` reports it, as confirmed on TH-1536.
  - Each new field or condition name goes in `flai/internal/workitem/front-matter-fields.txt`, now among the touches, as S-0997's ADR decides.
