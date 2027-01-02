---
id: T-4930
type: task
nature: feature
title: flai guard and the check on role files keep the overrule to the operator, by command and through the host API, and leave the ledger open to read
status: done
parent: S-1140
owner: alex
created: 2027-01-01T02:37:50Z
updated: 2027-01-02T05:20:03Z
transitions:
  - to: ready
    at: 2027-01-02T04:58:52Z
    by: agent-S-1140
  - to: in-progress
    at: 2027-01-02T04:58:52Z
    by: agent-S-1140
  - to: done
    at: 2027-01-02T05:20:03Z
    by: agent-S-1140
stream: S-1140
tags: [cli]
touches: [flai/internal/guard/decides.go, flai/internal/guard/decides_test.go, flai/internal/guard/preferences.go, flai/internal/guard/preferences_test.go, flai/internal/guard/guard.go, flai/internal/guard/guard_tables.go, flai/cmd/guard.go, flai/internal/roles/conditions.go, flai/internal/roles/conditions_test.go, flai/internal/roles/roles_test.go, docs/users/flai-reference.md]
after: [T-4927, T-4929]
usage:
  source: log
  seconds: 1271
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 302
      output: 32214
      cache_read: 2833467
      cache_write: 360200
      cost: 3.152
---
# T-4930 flai guard and the check on role files keep the overrule to the operator, by command and through the host API, and leave the ledger open to read

## Work

An agent that could overrule could write the operator's word. The command refuses it already, and the guard refuses it too, in the rule S-1136 writes for deciding and confirming. It waits for T-4929, whose methods it names and which changes the same table of reads, and for T-4927, whose role file the check must take.

- **The overrule.** `flai thread overrule` and `flai hostapi thread.overrule` are refused to every sub-agent and every session `flai serve` started, whatever its role or permissions, the delegate and the assistant among them. The refusal says to ask the operator on a thread, and that the command is theirs to run.
- **The strike.** `flai hostapi preference.strike` is refused as `flai preference strike` is since S-1139, by the same rule.
- **The ledger.** `flai ledger` and `flai hostapi ledger.get` are reads, open to every role and sub-agent.
- **The check on role files.** A file of any role that names the overrule is a `roles.grant` error.

The operator's own session is not held. Say the rule in `flai guard`'s help and regenerate the reference. Drop `guard_rules.go` from the touches if nothing in it changes.

## Done when

- Tests refuse the overrule and the strike to a story's agent, its sub-agent, the planner, the orchestrator, the analyzer, the curator, the merger, the delegate, the assistant with every permission on, and a role a project defines, by command and through `flai hostapi`.
- Tests let each of them read the ledger both ways, and let the operator's own session overrule.
- Failure cases are covered: the command second on a line, in a script the line runs, behind a wrapper, and with the role or the mark of `flai serve` unset on the line itself; a dry run, which is refused too; and a project with no role file for the delegate.
- The check on role files refuses the overrule in a file of each kind, naming the line, and takes the files flai ships.
- The refusal reads the same for both harnesses.
- `flai test` passes on the paths.

## Notes
