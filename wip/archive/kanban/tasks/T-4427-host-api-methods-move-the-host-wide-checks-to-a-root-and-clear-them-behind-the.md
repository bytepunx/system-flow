---
id: T-4427
type: task
nature: improvement
title: Host API methods move the host-wide checks to a root and clear them, behind the host action S-1030 names
status: done
parent: S-1040
owner: alex
created: 2026-12-23T03:59:24Z
updated: 2026-12-24T21:47:45Z
transitions:
  - to: ready
    at: 2026-12-24T21:26:03Z
    by: agent-S-1040
  - to: in-progress
    at: 2026-12-24T21:26:03Z
    by: agent-S-1040
  - to: done
    at: 2026-12-24T21:47:45Z
    by: agent-S-1040
stream: S-1040
tags: [cli]
touches: [flai/internal/hostapi/checks_state.go, flai/internal/hostapi/checks_state_test.go, flai/internal/hostapi/action_spec.go, flai/internal/hostapi/contract_test.go, flai/internal/hostapi/writes_test.go, flai/internal/hostapi/guardreads_test.go, flai/internal/actions/action.go, flai/internal/actions/action_test.go, flaiover/src/lib/server/agent.ts, design/system/flai-cli.md]
usage:
  source: log
  seconds: 1302
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 1431
      output: 27612
      cache_read: 8026848
      cache_write: 267880
      cost: 3.9056
---
# T-4427 Host API methods move the host-wide checks to a root and clear them, behind the host action S-1030 names

## Work

Criterion 1. It waits for nothing in this story; the story waits for S-1031 and S-1032.

- Add two write specs in a new `flai/internal/hostapi/checks_state.go`, `checksStateSpecs()`, and add that table to `writeTables` in `action_spec.go`, which `writeMethods` and `writeSpec` both read.
  - `settings.checks_move`, params `{to: [root, ...]}`: builds `serve checks move --to=<root> ...`. With `to` omitted or empty, it moves the list into the project the request arrives through (`p.Root`). Each root must be an absolute path with no NUL; `flai serve checks move` itself refuses one that is not a system-flow checkout.
  - `settings.checks_clear`, params `{}`: builds `serve checks clear --host-wide`.
  - Both under the `settings` host action for every project (`hostwide`), as `settings.check` and `settings.checks_timeout` are: they write what the host keeps for every project. Give each a `describe`.
- Add `actions.ChecksMove(root string)` (label **Move the checks**, follow `answer`) and `actions.ChecksClear()` (label **Clear the checks**, follow `answer`, a `confirm` question, since it removes the list for good) to `flai/internal/actions/action.go`, with tests.
- Add both methods to the tables in `writes_test.go`, `guardreads_test.go`, and `contract_test.go`, and to flaiover's `REQUIRED_METHODS` (and `METHOD_RELEASES` as the file's convention asks) in `flaiover/src/lib/server/agent.ts`.
- Name them in `design/system/flai-cli.md`'s `flai hostapi` row where it names the settings writes.

## Done when

- Tests in `checks_state_test.go` cover a move to a root given, a move with no root (the request's project), a clear, a root that is not absolute, and a refusal while `settings` is off.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043. Reviewed by agent-S-1040: the host action is `settings` on every project, since `settings.check` and `settings.checks_timeout`, the other writes of the host's checks, take it; the names keep the `settings.` prefix for that reason, and `checks.*` stays the story checks runs' under the `checks` action. The table is added in `writeTables` (`action_spec.go`), not `writes_methods.go`, since that is where the tables are listed.
