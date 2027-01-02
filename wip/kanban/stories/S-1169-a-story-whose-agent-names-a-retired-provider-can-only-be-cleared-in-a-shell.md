---
id: S-1169
type: story
nature: improvement
title: "A story whose agent names a retired provider can only be cleared in a shell: item.edit takes no provider"
status: backlog
owner: alex
created: 2027-01-02T08:59:29Z
updated: 2027-01-02T12:08:20Z
transitions: []
tags: [cli]
touches: [flai/internal/hostapi/writes_items.go, flai/internal/hostapi/writes_test.go, flai/internal/actions/refusal_agent.go, flai/internal/actions/refusal_test.go, flai/internal/serve/agents_start.go, flai/internal/serve/agents_test.go, flai/internal/manifest/provider.go, flai/internal/manifest/provider_test.go, design/system/flai-cli.md, design/system/flaiover-dashboard.md, design/system/work-hierarchy.md, docs/operators/index.md, docs/users/flai.md, docs/users/flaiover.md, design/issues/I-0522-a-story-whose-agent-names-a-retired-provider-can-only-be-cleared-in-a-shell.md, design/issues/summary.md, flai/internal/hostapi/contract_test.go]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 62
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 13
          output: 8968
          cache_read: 1592100
          cache_write: 124550
          cost: 1.4942
cost_of_delay:
  inputs:
    time_lost_per_cycle: 4m
    by: flai
    at: 2027-01-02T08:59:29Z
  value: 10
  by: planner-S-1169
  at: 2027-01-02T12:06:30Z
forecast:
  duration: 41m
  delivery: 2027-01-04T13:23:00Z
  basis: "Its own forecast of 41m; 44th in the pull order with an in-progress limit of 2, behind S-1148, S-1160, S-1167, S-1159, S-1156, S-1118, S-1153, S-1149, S-1147, S-1150, S-0241, S-1014, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1119, S-1120, S-1121, S-1122, S-1123, S-1124, S-1125, S-1126, S-1127, S-1128, S-1129, S-1151, S-1154, S-1155, S-1157, S-1158, S-1161, S-1162, S-1163, S-1164, S-1165, S-1166 and S-1168."
  by: flai
  at: 2027-01-02T12:08:20Z
finalized:
  by: orchestrator
  at: 2027-01-02T12:08:09Z
---
# S-1169 A story whose agent names a retired provider can only be cleared in a shell: item.edit takes no provider

## Goal

This story remediates [I-0522](../../../design/issues/I-0522-a-story-whose-agent-names-a-retired-provider-can-only-be-cleared-in-a-shell.md), "A story whose agent names a retired provider can only be cleared in a shell: item.edit takes no provider". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0522 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0522 is closed with `flai issue close I-0522 --reason` saying what fixed it

## Tasks
- T-5052 item.edit takes clear_provider, which removes a story's retired provider and nothing else
- T-5053 The refusal of a start whose agent names a retired provider carries Remove the provider, then Restart the agent
- T-5054 The guides and the design name Remove the provider in place of the command, and I-0522 is closed

## Notes

Cost of delay inputs set by flai from I-0522. time_lost_per_cycle 4m: 5m per occurrence × 1 occurrence ÷ 1.4 cycles of 168h (first reported 2026-12-23T20:51:03Z, 9.5 days before this story).

### Planning

**What goes wrong.** ADR-0369 retired the provider an agent used to name, and `flai serve` refuses to start a story whose agent still names one. The refusal tells the operator to run `flai edit <id> --provider ""`. The dashboard cannot offer that step as a button, because the host API's `item.edit` can only replace a story's agent whole.

**The solution proposed.** `item.edit` takes `clear_provider`, which removes that one key. The refusal carries it as the button **Remove the provider**, with **Restart the agent** after it, as ADR-0402 asks of a step the operator is told to take.

**No hash for that change alone.** Every other edit from the dashboard sends the hash of the file it read, so that it overwrites nobody's change. A button is written when the start is refused and pressed later, so its hash could be stale by then. Removing a key nothing reads overwrites nothing.

**The same message's other command.** The refusal also tells the operator to type `flai serve agent harness ...`, to set the gateway on the harness. T-5053 names the harness's page and the values instead, as S-1056 did for a provider's key. Without that, the message would still send the operator to a shell.

**Not chosen.**

- An action that sends the whole agent without its provider, which `item.edit` takes today: it would put back an older agent over one changed since, and it needs a hash.
- A method of its own, such as `item.clear_provider`: `item.edit` already has the command, the host action, and the follow kind.

**Left as it is.**

- A provider the manifest names, on the default agent or a strategic agent: no flai command removes a retired manifest key (D-0703), and the issue is about a story's agent. The refusal goes on naming the key and the file.
- `flai check`'s finding `item.agent-provider`, which names the command to whoever typed `flai check`.
- The story's editor on the dashboard: it shows no provider, and the button on the refusal is where the operator meets one.

**No ADR.** ADR-0402 decides the button, and ADR-0369 what is retired.

**Touches.** The story declared none, and no folder is kept.

- Goal and the issue: `flai/internal/serve/agents_start.go`, which writes the refusal; `flai/internal/hostapi/writes_items.go`, which holds `item.edit`; the issue's file; and `design/issues/summary.md`, which closing it writes.
- Layout: `flai/internal/actions/refusal_agent.go`, where the actions of a refused start are made; `flai/internal/manifest/provider.go`, which holds the advice on the harness; and the tests beside these, with `flai/internal/hostapi/contract_test.go`, which lists the methods an action may name.
- Design: `docs/operators/index.md`, whose shell list has a row for this step; `design/system/flaiover-dashboard.md`, whose row B42 records the gap; and `design/system/flai-cli.md`, `design/system/work-hierarchy.md`, `docs/users/flai.md`, and `docs/users/flaiover.md`, which describe the refusal or its buttons.
- Left out of co-change and references: `flai/internal/serve/agents.go`, which only mentions the function in a comment; `docs/users/flai-reference.md` and `docs/operators/settings.md`, since no command, flag, or setting changes; `flaiover/src/lib/server/agent.ts`, since no method is added; and the other design files and conventions, which say nothing of this refusal.

**After.** None: the story reads no other story's output. S-1149 also changes `flai/internal/serve/agents_start.go` and `flai/internal/serve/agents_test.go`, which a trial merge judges.

**Forecast.** 41m is flai's own figure for 17 touches and stands. The code is small, but the refusal has several cases to test, and six documents change.

**Cost of delay.** 10.00 USD a week is flai's figure from the input above, 4m a week at 150 USD an hour, and stands. The fault was found in an inventory, and no operator is recorded to have met it.
