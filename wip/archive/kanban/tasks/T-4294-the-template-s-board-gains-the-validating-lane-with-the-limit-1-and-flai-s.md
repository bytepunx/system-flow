---
id: T-4294
type: task
nature: feature
title: The template's board gains the validating lane with the limit 1, and flai's embedded baseline follows as S-1008's ADR decides
status: done
parent: S-1013
owner: alex
created: 2026-12-18T00:38:22Z
updated: 2026-12-19T02:45:17Z
transitions:
  - to: ready
    at: 2026-12-19T01:39:16Z
    by: agent-S-1013
  - to: in-progress
    at: 2026-12-19T01:39:16Z
    by: agent-S-1013
  - to: done
    at: 2026-12-19T02:45:17Z
    by: agent-S-1013
stream: S-1013
tags: [template, cli]
touches: [template/root/design/workflows/board.md, template/root/wip/kanban/board.md.tmpl, template/CHANGELOG.md, flai/internal/workflow/baseline_test.go, flai/cmd/lane_template_test.go, design/system/template.md, flai/cmd/workflow_e2e_test.go, flai/cmd/suites_e2e_test.go, flai/internal/check/check_items.go, flai/internal/check/sequence_test.go, flai/internal/serve/suites_e2e_test.go, flai/internal/workflow/lane_test.go]
usage:
  source: log
  seconds: 3961
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 757
      output: 38978
      cache_read: 6785973
      cache_write: 289157
      cost: 3.7751
---
# T-4294 The template's board gains the validating lane with the limit 1, and flai's embedded baseline follows as S-1008's ADR decides

## Work

- Read S-1008's ADR for the lane's shape: its name, the move into it from review and who makes it, its `runs`, the `accept` transition leaving from it, its `send-back` transition, and whether the baseline gains it.
- In `template/root/design/workflows/board.md`, add `validating`, of the `waiting` kind with `limit: true`, after `review`. Give it the `runs` the ADR names: the cluster's `deploy` and `checks`, which today sit on `review`, and the slow suites. Move the transition with the `accept` effect so that it leaves from `validating`. Add the move from review into it and its `send-back` transition, each with the `by`, rules, and `verify` the ADR gives.
- In `template/root/wip/kanban/board.md.tmpl`, add `validating: 1` to `wip_limits`.
- If the ADR says the baseline gains the lane, copy the template's file to `flai/internal/workflow/baseline/board.md`, so that `TestBaselineIsTheTemplatesBoard` still holds, and update the tests in `baseline_test.go` that pin the six states, the move map, `by` and effects, rules, and `verify`/`runs`. If it does not, change `TestBaselineIsTheTemplatesBoard` to say what still ties the two files: every baseline state and transition but the acceptance's source is in the template's file. Then say so in `design/system/template.md`, whose structure tree and § Upgrading a project say the two files are the same byte for byte.
- Add `flai/cmd/lane_template_test.go`. It renders the template, as `workflow_e2e_test.go` does. It then shows that `flai check --strict` passes, that `flai board --json` lays `validating` out after `review` with the limit 1, and that `flai board limit validating 2` sets it to 2.
- Add a line under `## Unreleased` in `template/CHANGELOG.md`.
- If a test that renders the template fails on the new state, widen this task's touches to it and fix it here. Candidates are `flai/cmd/workflow_e2e_test.go`, `flai/cmd/suites_e2e_test.go`, and `flai/internal/upgrade/upgrade_test.go`.

This task waits for no other task. It waits for the story's `after`: S-1008's ADR, through S-1012.

## Done when

- `flai test` passes on the task's paths, with `template` and `integration` among the tiers they select.
- `scripts/template-test.sh` passes: the rendered template passes `flai check --strict`.
- `lane_template_test.go` shows `validating` with the limit 1, then 2.

## Notes
