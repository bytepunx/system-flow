---
id: TH-1487
title: "S-0969 is verified and ready to accept, but only you can: it changes the workflow file"
anchor:
  path: wip/kanban/stories/S-0969-stories-should-not-reach-review-with-unaccepted-criteria.md
  item: S-0969
status: resolved
participants: [orchestrator, alex]
created: 2026-12-15T22:03:24Z
updated: 2026-12-15T22:28:46Z
---

# TH-1487 S-0969 is verified and ready to accept, but only you can: it changes the workflow file

On wip/kanban/stories/S-0969-stories-should-not-reach-review-with-unaccepted-criteria.md.

## Entries

### 2026-12-15T22:03:24Z orchestrator
**Recommended:** accept S-0969 at `938452f63be1e9ec9c218b6e720de0542ab78dcd`:

```sh
flai accept S-0969 --by alex
```

**Why I could not:** the acceptance preview's only blocker is `workflow_file`. The branch changes `design/workflows/board.md`, so only you accept it (ADR-0301 §7).

**What changes for you:** a story with an unticked criterion can no longer move to review until you waive that criterion. You waive it with `flai criteria waive <story> <n> --reason "<why>"`, or on the dashboard's item and review pages. Acceptance still needs every criterion ticked, waived or not.

**What was checked:**

- The close-out passed at the branch's head, `integration` and `smoke` included.
- The verifier found the one criterion met, by reading the diff. The refusal is in `flai/internal/workitem/rules.go` and the three copies of `board.md`. The waiver is in `flai/internal/workitem/waivers.go` and `flai/cmd/criteria.go`.
- `flai guard` refuses the waive command to every agent session flai serve started. There is no MCP tool for it.

**Limits to know before you accept** (none is a reason to hold the story, in my judgement):

- The verifier found that an agent could still write `waivers` into a story's front matter by a hand edit. flai guard does not look for that. ADR-0379 says so.
- A session started by hand with no `FLAI_STORY` counts as you, so it can waive.
- Another project with its own `design/workflows/board.md` keeps the old warning until its operator removes `severity: warn` from `criteria-ticked`.

For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after.

### 2026-12-15T22:28:46Z alex
Resolved: S-0969 was accepted
