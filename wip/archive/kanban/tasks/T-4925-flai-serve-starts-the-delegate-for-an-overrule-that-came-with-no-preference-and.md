---
id: T-4925
type: task
nature: feature
title: flai serve starts the delegate for an overrule that came with no preference, and can say which threads a run of it left undecided
status: done
parent: S-1140
owner: alex
created: 2027-01-01T02:36:59Z
updated: 2027-01-02T03:28:50Z
transitions:
  - to: ready
    at: 2027-01-02T03:08:25Z
    by: agent-S-1140
  - to: in-progress
    at: 2027-01-02T03:08:25Z
    by: agent-S-1140
  - to: done
    at: 2027-01-02T03:28:50Z
    by: agent-S-1140
stream: S-1140
tags: [cli]
touches: [flai/internal/roles/conditions.go, flai/internal/roles/conditions_test.go, flai/internal/serve/delegate.go, flai/internal/serve/delegate_test.go, flai/domains.yaml]
after: [T-4921, T-4922]
usage:
  source: log
  seconds: 1225
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 393
      output: 41963
      cache_read: 3690965
      cache_write: 469208
      cost: 4.1059
---
# T-4925 flai serve starts the delegate for an overrule that came with no preference, and can say which threads a run of it left undecided

## Work

Two additions to what `flai serve` does with the delegate. It waits for T-4921, whose reading of a thread's decisions both ask.

**An overrule with no preference starts the delegate**, as ADR-0433 sections 2 and 9 say, so that it works a rule out from the operator's answer. The condition `awaits-delegate` gains the case, in the one place where its match is kept. It holds for a thread when:

- its newest decision was overruled, in the last 30 days, and the overrule names no preference;
- no entry of the preferences record names the thread, a struck one included;
- its item is not cancelled.

Such a thread does not await the operator, and on a finished item it is resolved. The launcher reads only the open threads that await them, so have it read these too. It queues each as a reason once for its overrule, told apart from a thread to decide, so that the run knows that nothing is to be decided there. A run that ends well has taken it, whether it wrote a rule or not. A run that fails gives it back, as any reason.

**What became of a thread the delegate was given.** The ledger shows a thread that the delegate failed to decide. `flai serve` keeps the queue and the runs, so give it one exported reading of them. For each thread still undecided, it says when a run that was told of the thread ended without deciding it, or when the delegate could not be started, and why, in the words of the serve journal. A thread that has a newer entry since is not among them. Neither is one the delegate decided or left.

With the host action off, neither happens. With no file, or one that cannot be read, the reading is empty and the caller is told.

Say the new case in the condition's line of help.

## Done when

- Tests overrule without a preference on an open item and on a done one, and find one run for both, each told as an overrule. The next look and the schedule start nothing more for them.
- Tests start nothing for an overrule with a preference, for one whose thread an entry names already, for one on a cancelled item, for one older than 30 days, and for the operator's plain reply after a decision.
- Tests give the reading after a run that ended without a decision, one that failed on its exit, one stopped by the usage limit, and a start that was refused. They find nothing in it after the delegate decides, leaves the thread, or somebody writes there.
- Failure cases are covered: a preferences record that cannot be read, which starts nothing and is logged once; a queue file that is missing or broken; the host action turned off with an overrule queued; and a restart of `flai serve` between the overrule and the run.
- `flai test` passes on the paths, and `flai test race` passes, since this is concurrent code.

## Notes
