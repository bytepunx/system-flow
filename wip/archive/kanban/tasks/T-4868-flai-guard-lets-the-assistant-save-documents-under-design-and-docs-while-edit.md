---
id: T-4868
type: task
nature: remediation
title: flai guard lets the assistant save documents under design and docs while edit_documents is on, and refuses the files the ADR keeps closed
status: done
parent: S-1131
owner: alex
created: 2026-12-31T23:54:09Z
updated: 2027-01-01T02:38:25Z
transitions:
  - to: ready
    at: 2027-01-01T02:05:27Z
    by: agent-S-1131
  - to: in-progress
    at: 2027-01-01T02:05:27Z
    by: agent-S-1131
  - to: done
    at: 2027-01-01T02:38:25Z
    by: agent-S-1131
stream: S-1131
tags: [flai]
touches: [flai/internal/guard/documents.go, flai/internal/guard/documents_test.go, flai/internal/guard/roles.go, flai/internal/guard/guard.go, flai/internal/guard/guard_tables.go, flai/internal/guard/assist_test.go, flai/cmd/guard.go, docs/users/flai-reference.md, flai/cmd/guard_documents_test.go, flai/internal/hostapi/guardreads_test.go]
after: [T-4867]
usage:
  source: log
  seconds: 1978
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 1212
      output: 60484
      cache_read: 5388827
      cache_write: 548908
      cost: 5.8371
---
# T-4868 flai guard lets the assistant save documents under design and docs while edit_documents is on, and refuses the files the ADR keeps closed

## Work

Hold the assistant's document commands to T-4864's ADR, as `commit.go` and `import.go` hold theirs. Put the rule in a new `flai/internal/guard/documents.go`, called from `held.commandHolds` in `flai/internal/guard/roles.go`.

- Write first the test that reproduces I-0624: an assistant's `flai doc save design/system/overview.md --hash <hash> < /tmp/new.md`, which the guard refuses today because the role file lists no such call.
- Judge the path as the save would reach it: cleaned, from the project's root, with its links followed. Take only one path under the design or docs folder, and refuse the design folder's `workflows/`, saying that a story changes it.
- Refuse `--story` on a save, `--commit` on an ADR, and a path or flag the shell may expand, each time saying the form to write.
- While the permission is off, name the setting and have the assistant ask for it, as for the others.
- Let every agent run the two reads it needs, `flai doc lint` and `flai file show`: add them to `cliReads` in `guard_tables.go`. I-0585 records the refusal of the first.
- Say all this in the package comment, and in the help of `flai guard`. Write `docs/users/flai-reference.md` again with `make flai-reference`.

It waits for T-4867, whose role file entry and condition it holds. That puts it after T-4865 as well, which writes the same reference file.

## Done when

- With the permission on, or allowed for the message, the assistant saves an existing document and a new one, saves the token file, and records and accepts an ADR. Content that names `system-flow.yaml`, `.claude`, or a flai command passes too.
- A test in `flai/cmd` runs the guard on the save and then the save itself, in a project with git, and finds the one commit on main.
- Tests cover the refusals: the permission off, a role file under `workflows/roles`, a formula, the board, a path that reaches one of them through `..` or a link, a path under `wip/`, a path outside both folders, `--story`, `--commit`, and an expansion in the path.
- Tests cover a role file from before the permission, which grants nothing and names no setting, and a project the guard cannot read.
- Another role and a sub-agent are refused the saves as before, and `Edit` and `Write` stay refused to the assistant.
- `flai test` on the changed paths passes.

## Notes
