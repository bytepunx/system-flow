---
id: S-1035
type: story
nature: improvement
title: A refusal the host API returns carries its steps as actions, and one it could only explain on the host carries the command's own output
status: backlog
parent: E-0043
owner: alex
created: 2026-12-23T03:54:17Z
updated: 2026-12-23T04:25:17Z
transitions: []
tags: [cli]
topics: [dashboard, acceptance]
touches: [flai/internal/hostapi/writes_outcome.go, flai/internal/hostapi/writes_outcome_test.go, flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/writes_test.go, flai/cmd/accept.go, flai/cmd/accept_test.go, flai/cmd/accept_resolve.go, flai/cmd/accept_resolve_test.go, flai/cmd/accept_remote.go, flai/cmd/accept_remote_test.go, flai/cmd/accept_markdown.go, flai/cmd/accept_markdown_test.go, flai/internal/hostapi/writes_items.go, flai/internal/hostapi/writes_items_test.go, flai/internal/hostapi/writes_describe.go, flai/internal/hostapi/writes_describe_test.go, docs/users/flai-reference.md, design/system/flaiover-dashboard.md, design/system/flai-cli.md]
after: [S-1031]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 7
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 3
          output: 17
          cache_read: 104987
          cache_write: 16976
          cost: 0.0457
forecast:
  duration: 1h45m
  delivery: 2026-12-25T14:33:00Z
  basis: "Raised from flai forecast's 44m: actions carried from flai accept's output through accept.run into the refusal cross the CLI and the host API, beside two smaller refusal changes."
  by: system-flow
  at: 2026-12-23T04:12:23Z
finalized:
  by: alex
  at: 2026-12-23T04:25:17Z
---
# S-1035 A refusal the host API returns carries its steps as actions, and one it could only explain on the host carries the command's own output

## Goal

When the host API refuses a write, its refusal says what to do next as actions in `channel.Error.data`, in the shape S-1030's ADR decides, instead of a command for the operator to type. A write refused because its host action is off carries **Turn on** for that action, beside the `{action, enable}` that `notEnabled` already returns. An acceptance refused for something the operator can fix carries **Accept again**, and one that needs a newer flai carries **Upgrade flai**. A test or verify result that today says "run `flai test --json` on the host to see why" returns the command's own output instead.

This is section B of E-0043's inventory, flai's half. S-1036 draws these actions on every page that shows a refusal.

## Acceptance criteria

- [ ] A refusal for a host action that is off (`notEnabled` in `flai/internal/hostapi/writes_outcome.go`, and its host-wide variant in `writes_methods.go`) carries a `settings.action` action for that host action, except for the host actions the operators guide keeps in a shell, which carry the guide's reason instead.
- [ ] `flai accept`'s refusals that end "then run `flai accept <id>` again" (`flai/cmd/accept.go`, `accept_remote.go`, and `accept_markdown.go`) and `accept_resolve.go`'s "accept it with `flai accept`" and "upgrade with `flai self-upgrade`" carry `accept.run` or `host.upgrade`. They carry them in the output `accept.run` reads, and `accept.run` (`flai/internal/hostapi/writes_items.go`) returns them in its refusal's data. The CLI's own words for a shell user stay.
- [ ] `testResult`, `verifyResult`, and `verifyStored` (`flai/internal/hostapi/writes_describe.go`) return the command's standard error, cut to a bounded length, in place of telling the operator to run it on the host to see why.
- [ ] Tests cover each refusal's actions and the returned output. `docs/users/flai-reference.md` (`### flai hostapi`) and the dashboard design's channel section describe a refusal's actions.

## Tasks
- T-4403 A refusal for a host action that is off carries Turn on for it, or the operators guide's reason for a shell-only one
- T-4404 flai accept's fixable refusals carry Accept again or Upgrade flai in the output accept.run reads
- T-4405 Test and verify results return the command's standard error in place of telling the operator to run it on the host
- T-4406 accept.run returns the actions flai accept emitted in its refusal's data
- T-4407 The flai reference and the dashboard design's channel section describe a refusal's actions and returned output

## Notes

The epic's proposed story 3, split in two: this story is flai's side, and S-1036 draws the buttons. The inventory's row for `flai/internal/hostapi/writes_host.go` near line 529 is a log warning, not a refusal, so nothing here changes it.

### Planning

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/hostapi/writes_outcome.go`, `writes_methods.go`, and their tests (`writes_outcome_test.go`, `writes_test.go`) | Criterion 1. Layout: `notEnabled` and the host-wide variant in `methodsFrom`. |
| `flai/cmd/accept.go`, `accept_resolve.go`, `accept_remote.go`, `accept_markdown.go`, and their tests (`accept_markdown_test.go` is new) | Criterion 2, the CLI's half. Layout: the refusals the inventory names. S-1029 and S-1031 change `accept.go` too; a trial merge judges it. |
| `flai/internal/hostapi/writes_items.go`, `writes_items_test.go` | Criterion 2, the host API's half. Layout: `accept.run` and `accept.resolve` map exit 4 to `Refused`. |
| `flai/internal/hostapi/writes_describe.go`, `writes_describe_test.go` (new) | Criterion 3. Layout: `testResult`, `verifyResult`, and `verifyStored`. |
| `docs/users/flai-reference.md`, `design/system/flaiover-dashboard.md` | Criterion 4. |
| `design/system/flai-cli.md` | Co-change, 29%: flai accept's refusals are described there. |

Not taken: `docs/users/flai.md` (31%) and `docs/users/flaiover.md` (29%), which S-1036 changes for what the operator sees, and `docs/operators/settings.md` (22%), since no setting changes. No folder touch.

`after`: S-1031. This story reads its action type, which a refusal's data carries.

Figures:

- Forecast 1h45m, raised from `flai forecast`'s 44m. Carrying actions from `flai accept`'s output through `accept.run` into the refusal crosses the CLI and the host API, beside two smaller changes. S-1020, a page with its route, took about 1h of agent time.
- Cost of delay: waiting for the epic's input on TH-1580.
