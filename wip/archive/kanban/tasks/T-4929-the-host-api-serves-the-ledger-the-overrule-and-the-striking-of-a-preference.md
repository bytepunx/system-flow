---
id: T-4929
type: task
nature: feature
title: The host API serves the ledger, the overrule, and the striking of a preference, and lists them where the dashboard and the guard look
status: done
parent: S-1140
owner: alex
created: 2027-01-01T02:37:43Z
updated: 2027-01-02T04:58:33Z
transitions:
  - to: ready
    at: 2027-01-02T04:17:38Z
    by: agent-S-1140
  - to: in-progress
    at: 2027-01-02T04:17:38Z
    by: agent-S-1140
  - to: done
    at: 2027-01-02T04:58:33Z
    by: agent-S-1140
stream: S-1140
tags: [cli, dashboard]
touches: [flai/internal/hostapi/ledger.go, flai/internal/hostapi/ledger_test.go, flai/internal/hostapi/reads.go, flai/internal/hostapi/reads_test.go, flai/internal/hostapi/writes_actions.go, flai/internal/hostapi/guardreads_test.go, flai/internal/serve/serve.go, flai/internal/guard/guard_tables.go, flaiover/src/lib/server/agent.ts, design/system/flai-cli.md, flai/internal/serve/delegate_test.go]
after: [T-4928]
usage:
  source: log
  seconds: 2455
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 698
      output: 74543
      cache_read: 6556670
      cache_write: 833506
      cost: 7.2938
---
# T-4929 The host API serves the ledger, the overrule, and the striking of a preference, and lists them where the dashboard and the guard look

## Work

Serve the dashboard what the ledger's page will need. The page itself is S-1141's. It waits for T-4928, whose commands the two writes run and whose JSON the read equals.

| Method | What it takes | What it does |
|--------|---------------|--------------|
| `ledger.get` | Nothing | The ledger as `flai ledger --json` prints it, answered in process |
| `thread.overrule` | The thread, the answer, the decision's time, and a preference with when it applies, both optional | Runs `flai thread overrule` as the owner |
| `preference.strike` | The preference, and a reason, which is optional | Runs `flai preference strike` |

- The decision's time is required over this API, so that nobody overrules a decision they did not see.
- `ledger.get` takes from `flai serve` whether the host action is on and what became of the delegate's runs. `hostapi` cannot import `serve`, so `flai serve` passes the reading in, as it passes its say over the host actions.
- No host action gates the two writes, as none gates a reply on a thread.
- A refusal of flai's, such as a newer decision or a preference it does not take, reaches the caller with its words, and writes nothing.
- Each write is a table of its own beside the code it is about, as ADR-0422 and the project's part of `code-quality.md` say. Each method is listed in the dashboard's table in `agent.ts`, among the guard's reads or the writes its test names, and in an item of its own in the CLI's design.

Add no page and no route to the dashboard here.

## Done when

- Tests find the read equal to the command's JSON, with the delegate on, off, and after a run that failed.
- Tests overrule and strike through the API, and find the same files written as by the commands, in the owner's name.
- Failure cases are covered: no answer, no time, a thread that is none, a preference that is none, one struck already, a newer decision, and a `flai serve` whose reading of the runs fails, where the ledger is still served and says so.
- Values that look like flags are passed as values, as the tests of the other writes have it.
- The tests that hold the method lists in step pass: the contract with the dashboard, the guard's reads, and the design's items.
- `flai test` passes on the paths, the dashboard's tier among them.

## Notes
