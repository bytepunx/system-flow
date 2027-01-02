---
id: T-4928
type: task
nature: feature
title: flai ledger prints the three lists, or every line with its card as JSON, and flai thread overrule reverses a decision for the operator alone
status: done
parent: S-1140
owner: alex
created: 2027-01-01T02:37:32Z
updated: 2027-01-02T04:17:34Z
transitions:
  - to: ready
    at: 2027-01-02T03:28:58Z
    by: agent-S-1140
  - to: in-progress
    at: 2027-01-02T03:28:58Z
    by: agent-S-1140
  - to: done
    at: 2027-01-02T04:17:34Z
    by: agent-S-1140
stream: S-1140
tags: [cli]
touches: [flai/cmd/ledger.go, flai/cmd/ledger_test.go, flai/cmd/thread_overrule.go, flai/cmd/thread_overrule_test.go, flai/cmd/thread.go, flai/cmd/root.go, flai/cmd/guard_decides_test.go, flai/internal/ledger/ledger.go, flai/internal/ledger/ledger_test.go, flai/internal/overrule/overrule.go, flai/internal/serve/operator_text_test.go, docs/users/flai-reference.md, docs/operators/settings.md]
after: [T-4923, T-4925, T-4926]
usage:
  source: log
  seconds: 2916
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 810
      output: 86509
      cache_read: 7609121
      cache_write: 967297
      cost: 8.4646
---
# T-4928 flai ledger prints the three lists, or every line with its card as JSON, and flai thread overrule reverses a decision for the operator alone

## Work

Give the ledger and the overrule their commands. It waits for T-4926, whose lists it prints; for T-4925, whose reading of the delegate's runs it passes on; and for T-4923, so that an overrule leaves a right digest entry. T-4926 waits for T-4924, which carries an overrule out.

**`flai ledger`** is a read, open to every session.

- It prints `Needs you`, `Decided for you`, and `Done`, each with its lines, the newest first. A line has the time, the class, the verdict, and what it is about, with the thread's ID last. An empty list says so. A line under the lists says how many threads the delegate is still to take, or that it is off.
- `flai ledger TH-nnnn` prints the card of that thread's newest decision, with the command that overrules it.
- `--json` gives each line's fixed fields and its card.
- For an inferred preference it gives the command that strikes it, `flai preference strike`.
- In a role's container a shell cannot read the host's actions. The ledger says there that it does not know whether the delegate is on, and lists what awaits the operator as it stands.

**`flai thread overrule TH-nnnn "<answer>"`** is the operator's.

| Flag | What it does |
|------|--------------|
| `--decision <time>` | The decision that was read. Refused when a newer one was made since |
| `--preference "<rule>"` | One sentence, kept as a stated preference |
| `--applies "<when>"` | When that preference applies. Needs `--preference` |
| `--dry-run` | Prints what the overrule would do and what it cannot undo, and writes nothing |

- It is refused to every session `flai serve` started, a sub-agent's and the assistant's among them, as `flai criteria waive` is, before the thread is read. The refusal says to ask the operator on a thread, and gives the command they can run.
- It takes `--by`, as the other thread commands do for the dashboard, and only with one of the operator's names.
- The answer says what was done: the thread reopened or not, the waivers removed, the files to revert, the draft story, the preference, and the digest entry. It says what `flai serve` does next, and when it does not run.
- It works from the main checkout and from a story's worktree, and mirrors the thread into the narrative.

`flai thread show` prints the mark on the heading of an overrule.

Regenerate the command reference and the index of flags in the same commit, since a test compares each with the commands.

## Done when

- Tests print each list as text and as JSON, an empty ledger, and a card, and read every field of ADR-0433 section 10 from the JSON.
- Tests overrule on an item in each state and on a document, with a preference and without, and find the same as the dry run said.
- Tests refuse the overrule to a story's agent, its sub-agent, the planner, the orchestrator, the analyzer, the curator, the merger, the delegate, the assistant, and a role a project defines. Nothing is written for any.
- Failure cases are covered: no answer, no such thread, a thread with no decision, a newer decision than the one named, `--applies` alone, a name that is not the operator's, a preference flai refuses, and an overrule that stops half way, which the same command finishes.
- A dry run leaves every file as it was.
- A test runs the ledger with no host configuration, and with a `flai serve` that is down.
- `flai test` passes on the paths, the settings index among them.

## Notes
