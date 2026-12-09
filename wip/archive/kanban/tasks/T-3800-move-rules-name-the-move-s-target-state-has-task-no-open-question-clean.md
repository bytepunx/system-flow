---
id: T-3800
type: task
nature: remediation
title: "Move rules name the move's target state: has-task, no-open-question, clean-worktree, and criteria-ticked say the state the refused move goes to"
status: done
parent: S-0906
owner: alex
created: 2026-12-09T00:32:31Z
updated: 2026-12-09T01:49:23Z
transitions:
  - to: ready
    at: 2026-12-09T01:39:20Z
    by: agent-S-0906
  - to: in-progress
    at: 2026-12-09T01:39:21Z
    by: agent-S-0906
  - to: done
    at: 2026-12-09T01:49:23Z
    by: agent-S-0906
stream: S-0906
tags: [flai, workflow]
touches: [flai/internal/workitem/rules.go, flai/internal/workitem/rules_test.go, flai/internal/mcpserver/server.go]
usage:
  source: log
  seconds: 602
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 4
      output: 664
      cache_read: 484887
      cache_write: 10645
      cost: 0.1954
---
# T-3800 Move rules name the move's target state: has-task, no-open-question, clean-worktree, and criteria-ticked say the state the refused move goes to

## Work

The fix proposed for I-0403: a rule's refusal or warning names the state the move goes to, `c.to` in `moveCheck`, and never the baseline's `review`, since a project's workflow file may put the rule on any transition (`design/workflows/board.md`). `flai board limit`'s help already names any state whose limit is true since S-0844, so only the rules are left.

In `flai/internal/workitem/rules.go`, change the checks that hard-code `review`:

- `has-task`: "a story needs at least one task before it goes to <to>".
- `no-open-question`: "it needs an answer before it goes to <to>".
- `clean-worktree`: pass "it goes to <to>" to `UncommittedRule`.
- `criteria-ticked`'s warning: "<id> goes to <to> with unticked acceptance criteria".

On the baseline, each still says `review` for the move into review, so `flai/internal/mcpserver/server_test.go`, `flai/internal/workitem/workitem_test.go`, and `flaiover/src/lib/server/writes.test.ts` keep passing unchanged.

In `flai/internal/workitem/rules_test.go`, update the expectations of the moves that are not into review, such as the ready-to-backlog move under the test's own workflow, which then says `backlog`, and add a case that reproduces I-0403: a workflow putting `has-task` on a move into an added state, `testing`, refuses it naming `testing`.

This task waits for none: it is the first layer.

## Done when

- Each of the four rules names the move's target state in its refusal and its warning.
- A test in `flai/internal/workitem/rules_test.go` refuses a move into an added state with `has-task` and checks the refusal names that state.
- `flai test` passes on the changed paths.

## Notes
