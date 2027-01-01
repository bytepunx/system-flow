---
id: T-4919
type: task
nature: feature
title: flai guard keeps the preferences record to the operator, and to the delegate's own flai preference add, by command, by a document save, and by an edit
status: done
parent: S-1139
owner: alex
created: 2027-01-01T02:26:55Z
updated: 2027-01-01T14:25:23Z
transitions:
  - to: ready
    at: 2027-01-01T14:13:28Z
    by: agent-S-1139
  - to: in-progress
    at: 2027-01-01T14:13:28Z
    by: agent-S-1139
  - to: done
    at: 2027-01-01T14:25:23Z
    by: agent-S-1139
stream: S-1139
tags: [cli]
touches: [flai/internal/guard/preferences.go, flai/internal/guard/preferences_test.go, flai/internal/guard/call.go, flai/internal/guard/guard.go, flai/internal/guard/guard_tables.go, flai/internal/guard/roles.go, flai/internal/guard/hostapi_test.go, flai/cmd/guard.go, flai/cmd/guard_preferences_test.go, docs/users/flai-reference.md]
after: [T-4913, T-4918]
usage:
  source: log
  seconds: 715
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 969
      output: 22627
      cache_read: 2914143
      cache_write: 122812
      cost: 2.0216
---
# T-4919 flai guard keeps the preferences record to the operator, and to the delegate's own flai preference add, by command, by a document save, and by an edit

## Work

An agent that could write a preference could tell the delegate how to decide. Add one rule for every session `flai serve` started and every sub-agent, whatever its role or permissions, on the pattern of `shared.go`. It waits for T-4918, whose role file grants the delegate its command, and for T-4913, which writes this repository's record by hand while an agent still can.

- **By command.** `flai preference add` and `strike` are refused to all but the delegate, which may add and not strike. `flai preference list` is a read, open to every role and sub-agent.
- **By a document save.** `flai doc save` and `flai file save` of the record, in the main checkout or a story's worktree, and `flai hostapi` with a method that saves a document. This holds for the assistant too, whatever its permission to edit documents opens.
- **By an edit.** The harness's edit tools, and a shell command that writes the file as the guard already reads one, in any checkout. The path decides, whatever the edit says.

The delegate's own edits are refused as they are for every file.

The refusal says that the record is the operator's, how they change it (`flai preference`, or the document on the dashboard), and that a session asks for a change on a thread. The operator's own session is not held.

The guard reads a command line and not what a program then writes. Say so in the guard's own text, as it does for the delegate's classes.

Say the rule in `flai guard`'s help and regenerate the reference. Drop `guard_rules.go` or `call.go` from the touches if nothing in it changes.

Once this lands on the story's branch, its agent may no longer edit the record there. Settle what the review finds in it before this task, or ask the operator.

## Done when

- Tests refuse each way above to a story's agent, its sub-agent, the planner, the orchestrator, the analyzer, the curator, the merger, the assistant with every permission on, a role a project defines, and the delegate, but for its `add`. They let each of them list.
- Tests let the delegate add, in its own session and over HTTP with its run's credential, and refuse its sub-agent.
- Tests let the operator's own session make each change, and let a story's agent edit every other document of the same folder.
- Failure cases are covered: the command second on a line, in a script the line runs, and behind a wrapper; a path written with `..`, in full, or through a link; a project whose design folder has another name; a project with no record yet, where making one is refused; and a manifest that does not read.
- The refusal reads the same for both harnesses.
- `flai test` passes on the paths.

## Notes

- flai has no MCP tool that adds a preference, so there is nothing to let through over HTTP: the delegate adds with `flai preference add` in its shell, which the guard's hook judges. `TestTheDelegateAddsAsItsRoleFileSays` shows it let through there, and refused to the delegate's sub-agent.
- A story's agent may still change the record by a program the line does not show: a script the project tracks, a formatter, or a command given a folder above the record's. The command's help says so.
