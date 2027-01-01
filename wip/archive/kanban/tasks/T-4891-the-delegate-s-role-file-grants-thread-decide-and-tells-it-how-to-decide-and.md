---
id: T-4891
type: task
nature: feature
title: The delegate's role file grants thread decide and tells it how to decide, and flai guard keeps deciding to the delegate and confirming to the operator
status: done
parent: S-1136
owner: alex
created: 2027-01-01T02:03:56Z
updated: 2027-01-01T12:08:52Z
transitions:
  - to: ready
    at: 2027-01-01T11:49:31Z
    by: agent-S-1136
  - to: in-progress
    at: 2027-01-01T11:49:31Z
    by: agent-S-1136
  - to: done
    at: 2027-01-01T12:08:52Z
    by: agent-S-1136
stream: S-1136
tags: [cli, template]
touches: [flai/internal/guard/decides.go, flai/internal/guard/decides_test.go, flai/internal/guard/call.go, flai/internal/guard/guard_rules.go, flai/internal/guard/roles.go, flai/internal/guard/delegate_test.go, flai/cmd/guard.go, flai/internal/roles/baseline/delegate.md, template/root/design/workflows/roles/delegate.md, design/workflows/roles/delegate.md, flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/roles/baseline_test.go, docs/users/flai-reference.md, flai/cmd/guard_decides_test.go, flai/cmd/guard_roles_test.go, flai/cmd/role_test.go, flai/cmd/thread_decide_test.go, flai/internal/guard/guard.go, flai/internal/guard/thread_test.go, flai/internal/roles/conditions.go, flai/internal/roles/conditions_test.go]
after: [T-4889]
usage:
  source: log
  seconds: 1161
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 7410
      output: 40117
      cache_read: 4222193
      cache_write: 358983
      cost: 3.9393
---
# T-4891 The delegate's role file grants thread decide and tells it how to decide, and flai guard keeps deciding to the delegate and confirming to the operator

## Work

Let the delegate make the call, and nobody else. It waits for T-4889: the role file may name only a tool and a command that exist, and both tasks regenerate the command reference.

**The role file**, the same in flai's baseline, the template, and this repository. It gains `thread_decide` and `flai thread decide`, and no other write on a thread. Its start prompt and its body stop saying that it decides nothing, and say:

- to read the thread whole, what it is about, and each source it means to cite, before it decides;
- to confirm a recommendation it would stand behind, and to overrule one it would not, with its own answer;
- to name every class that fits, and to leave a thread to the operator when flai refuses the class;
- to cite the source the decision rests on, and to give none rather than one that does not settle it;
- what each field is for, and that the operator reads the verdict alone first;
- to log each decision with `activity_log`, naming the thread and its item;
- to leave these undecided, and log why:
  - a question that needs a credential;
  - one about the delegate itself;
  - a permission prompt;
  - a thread its opener marked for the operator alone, unless it asks for a waiver;
  - a thread whose pending recommendation is marked for the operator alone, unless it asks for a waiver.

The last two are separate marks. flai reads the opener's from the thread's first entry, and the orchestrator puts its own on its recommendation, which `thread_get` shows as `operator_only` there. Without the last rule the delegate could confirm a recommendation to buy or install something. The thread would then leave the operator's list with the act still to do.

A thread that asks for a waiver always has the opener's mark, and there flai itself refuses a confirmation while a criterion is open (T-4886).

**The guard.** One rule for every caller, judged before any role file, on the pattern of `shared.go`:

- `flai thread decide` and `thread_decide` are refused to every sub-agent and to every session `flai serve` started but the delegate's own.
- `flai thread confirm` is refused to every sub-agent and every session `flai serve` started, the delegate's among them, and so is `flai hostapi thread.confirm`. Read in the code on 2027-01-01, the guard refuses it to the orchestrator and to the roles held to a file, and lets a story's agent confirm a recommendation under its own name. That closes here, as ADR-0090 and ADR-0433 say.

The refusal says what to do instead: recommend on the thread, or ask there.

**The check on role files.** A file of another role that names either call is a `roles.grant` error: a decision is the delegate's alone.

Say both rules in `flai guard`'s help and regenerate the reference. Drop `guard/roles.go` or `guard_rules.go` from the touches if nothing in it changes.

## Done when

- Tests let the delegate decide by command and by tool, in its own session and over HTTP with its run's credential.
- Tests refuse a decision to a story's agent, its sub-agent, the planner, the orchestrator, the analyzer, the curator, the merger, the assistant with every permission on, and a role a project defines, by command and by tool.
- Tests refuse a confirmation to each of those and to the delegate, by command and through `flai hostapi`. They let the operator's own session confirm.
- Failure cases are covered: the command second on a line, in a script the line runs, behind a wrapper, and with its role or mark set on the line itself; a project with no role file for the delegate; and one whose file does not parse, where a decision is refused.
- Tests check that the three copies of the role file are equal, name both calls, and hold each rule above, and that `flai role definition delegate` prints them. The rule on a pending recommendation marked for the operator alone is checked apart from the one on the opener's mark.
- The check on role files refuses both calls in the file of another built-in role and of a role a project defines, naming the line.
- `flai test` passes on the paths, the template tier among them.

## Notes
