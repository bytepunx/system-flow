---
id: T-4102
type: task
nature: remediation
title: Add flai criteria waive and unwaive, and the waive verb of the host action item.criteria
status: done
parent: S-0969
owner: alex
created: 2026-12-15T20:25:13Z
updated: 2026-12-15T20:48:39Z
transitions:
  - to: ready
    at: 2026-12-15T20:33:18Z
    by: agent-S-0969
  - to: in-progress
    at: 2026-12-15T20:33:18Z
    by: agent-S-0969
  - to: done
    at: 2026-12-15T20:48:39Z
    by: agent-S-0969
stream: S-0969
tags: [cli]
touches: [flai/internal/itemedit/criteria.go, flai/internal/itemedit/criteria_test.go, flai/cmd/criteria.go, flai/cmd/criteria_test.go, flai/internal/hostapi/writes_items.go, flai/internal/hostapi/writes_test.go, docs/users/flai-reference.md, design/system/flai-cli.md, docs/operators/settings.md, flai/cmd/items.go, flai/internal/itemedit/itemedit.go, flai/internal/mcpserver/criteria.go, flai/internal/workitem/fields_test.go, flai/internal/workitem/front-matter-fields.txt, flai/internal/workitem/item.go, flai/internal/workitem/store.go, flai/internal/workitem/store_test.go, flai/internal/workitem/unknown.go, flai/internal/workitem/waivers.go, flai/internal/workitem/waivers_test.go]
after: [T-4101]
usage:
  source: log
  seconds: 921
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 1352
      output: 14395
      cache_read: 1873600
      cache_write: 100378
      cost: 1.4692
---
# T-4102 Add flai criteria waive and unwaive, and the waive verb of the host action item.criteria

## Work

Build the waiver T-4101's ADR decides.

- In `flai/internal/itemedit/criteria.go`, record and remove a waiver on a story's criterion as the ADR says: the criterion by its text, `by`, `at`, and the reason. Refuse a number with no box, a ticked criterion, a task or epic, and a closed or archived story, with the hash guard `Tick` has. Give `Criteria` each criterion's waiver, so a reader such as the move's rule can ask whether an unticked criterion is waived.
- In `flai/cmd/criteria.go`, add `flai criteria waive <story> <n>... --reason "<why>"` and `flai criteria unwaive <story> <n>...`, with `--by` defaulting as `tick` does. `--reason` is required for `waive`. `flai criteria list` marks a waived criterion and prints who waived it and why; `--json` carries it.
- In `flai/internal/hostapi/writes_items.go`, let `item.criteria` take the verbs `waive` and `unwaive`, with the reason, and build the same `flai criteria` arguments. No MCP tool is added.
- Regenerate `docs/users/flai-reference.md` with `make flai-reference`.

Waits for T-4101: the ADR fixes where the waiver is recorded and who may write it.

## Done when

- `flai criteria waive S-nnnn 2 --reason "..."` records the waiver, `list` shows it, and `unwaive` removes it; each refusal above is tested in `flai/cmd/criteria_test.go` and `flai/internal/itemedit/criteria_test.go`.
- `item.criteria` with `waive` and `unwaive` is tested in `flai/internal/hostapi/writes_test.go`.
- `flai test` passes on the changed paths.

## Notes
