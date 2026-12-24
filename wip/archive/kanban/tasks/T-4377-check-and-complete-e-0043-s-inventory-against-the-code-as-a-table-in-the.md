---
id: T-4377
type: task
nature: research
title: Check and complete E-0043's inventory against the code, as a table in the dashboard design
status: done
parent: S-1030
owner: alex
created: 2026-12-23T03:49:05Z
updated: 2026-12-23T04:40:33Z
transitions:
  - to: ready
    at: 2026-12-23T04:27:41Z
    by: agent-S-1030
  - to: in-progress
    at: 2026-12-23T04:27:49Z
    by: agent-S-1030
  - to: done
    at: 2026-12-23T04:40:33Z
    by: agent-S-1030
stream: S-1030
tags: [dashboard, cli]
touches: [design/system/flaiover-dashboard.md]
usage:
  source: log
  seconds: 764
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 891
      output: 68043
      cache_read: 9305004
      cache_write: 445303
      cost: 6.405
---
# T-4377 Check and complete E-0043's inventory against the code, as a table in the dashboard design

## Work

Criterion 1. It waits for nothing.

- Search `flai/cmd`, `flai/internal/serve`, `flai/internal/hostapi`, and `flaiover/src` for operator-facing text that names a command to run, such as "run `flai", "on the host", "flai serve enable", and "upgrade flai". Hand the wide search to the explorer.
- Check each row of E-0043's inventory, sections A, B, and C. Correct the lines and functions that moved. `flai/internal/hostapi/writes_host.go` near line 529 is a log warning in `verifyStatus`, not a refusal: say so. `flai/cmd/image.go`'s matches are help text.
- Add the rows the inventory missed. Known ones: `flai/internal/serve/role.go`, `plan.go`, `analyze.go`, `assistant.go:83`, `agents.go`, `agents_launch.go`, `lane.go:127`, `lane_land.go`, `kluster.go` (`teardownFailureText`, `promoteFailureText`), `budget.go`, `notify.go`, `components.go`, `verifyjob_container.go`, the `rule:` refusals in `flai/cmd/accept.go` and `accept_remote.go`, `preview.DirtyMainMessage` (`flai/internal/preview/accept.go`), and in `flaiover/src` `StoryAgentsPage.svelte`, `HostAgentNotice.svelte`, `harnesses.ts`, `SettingsPanel.svelte`, `HostPanel.svelte`, `HostProcesses.svelte`, `Review.svelte` (`flai release --pending`), and `ProposeChange.svelte`.
- Write the table in a new section of `design/system/flaiover-dashboard.md`, such as `## Actions a message carries (E-0043)`. For each row, give the file, line, function, the text, its audience (operator, story's agent, or both), and the existing method and status if any. Leave the place column for T-4378 and T-4379 to fill.

## Done when

- The section exists, and every row of E-0043's inventory appears in it with a corrected location or a note that it is gone.
- The rows the inventory missed are added.
- `flai check --strict` and the markdown lint pass on the design document.

## Notes

Drafted by planner-E-0043.
