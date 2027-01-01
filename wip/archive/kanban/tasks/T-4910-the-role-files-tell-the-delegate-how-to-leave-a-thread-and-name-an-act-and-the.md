---
id: T-4910
type: task
nature: feature
title: The role files tell the delegate how to leave a thread and name an act, and the orchestrator what its marks mean while the delegate is on
status: done
parent: S-1138
owner: alex
created: 2027-01-01T02:20:32Z
updated: 2027-01-01T14:40:04Z
transitions:
  - to: ready
    at: 2027-01-01T14:36:49Z
    by: agent-S-1138
  - to: in-progress
    at: 2027-01-01T14:36:49Z
    by: agent-S-1138
  - to: done
    at: 2027-01-01T14:40:04Z
    by: agent-S-1138
stream: S-1138
tags: [cli, template]
touches: [flai/internal/roles/baseline/delegate.md, template/root/design/workflows/roles/delegate.md, design/workflows/roles/delegate.md, flai/internal/roles/baseline/orchestrator.md, template/root/design/workflows/roles/orchestrator.md, design/workflows/roles/orchestrator.md, flai/internal/roles/baseline_test.go, flai/internal/harness/harness_test.go, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md]
after: [T-4905, T-4909]
usage:
  source: log
  seconds: 195
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 1663
      output: 11284
      cache_read: 1128201
      cache_write: 63600
      cost: 0.9134
---
# T-4910 The role files tell the delegate how to leave a thread and name an act, and the orchestrator what its marks mean while the delegate is on

## Work

Change what the two roles are told, in the three copies of each file: flai's baseline, the template's, and this repository's. It waits for T-4905 and T-4909, since a role is told only what flai does.

**The delegate.** Since S-1136 its file tells it to leave some threads undecided and to log why. Put in its place:

- **A question that needs a credential** is left with `--needs-credential`, naming what is needed and never a value. Give ADR-0433's definition, and that using a credential the project already has is no such question.
- **A question about the delegate itself**, its role file, its settings, its powers, or ADR-0433, is left with `--leave` and why.
- **A thread whose class is off** is left with `--leave` and every class that fits.
- **Spend, a host change, or an act outside the repository** is decided like any other question. Say who carries it out: the agent that asked or the orchestrator where their access allows it, and otherwise the operator, whose act the decision names.
- **A thread marked for the operator alone**, by its opener or on its recommendation, is decided while its class is on, with the act or with the word that there is none. The two rules that held it back go.
- An act is written for a reader who has not seen the thread: what to do, where, and how they will know that it is done.

Keep what S-1137 writes there on waivers, permission prompts, and acceptances, if it is on main by then. Where it says to log a thread and decide nothing, the delegate now leaves the thread as well.

**The orchestrator.**

- It marks a recommendation for the operator alone as it does today. While the delegate is on, the mark says that the act is the operator's, and the delegate may decide.
- `flai serve` confirms its recommendations after `confirm_after` only while the delegate is off.
- It never answers a thread that needs a credential. It may recommend there, with the mark.

Say these in the start prompt as well as in the body where the file has both, and correct the line on `awaits-delegate` in the README of the role files, here and in the template.

## Done when

- Tests check that the three copies of each file are equal, hold each rule above, and no longer hold the two rules that kept the delegate from a marked thread.
- `flai role definition delegate` and `flai role definition orchestrator` print the new rules, and `flai check` takes both files.
- The tests of the orchestrator's start prompt hold its new words on `confirm_after` and on credentials.
- Failure case: a project whose own copy of either file lacks the new words still starts both roles, and flai refuses there what the file does not say.
- `flai test` passes on the paths, the template tier among them.

## Notes
