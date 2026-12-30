---
id: T-4675
type: task
nature: improvement
title: Say in guard's help, the guides, and the design how flai guard reads an interpreter's code, show it through the hook, and close I-0479
status: done
parent: S-1087
owner: alex
created: 2026-12-30T06:09:02Z
updated: 2026-12-30T07:04:57Z
transitions:
  - to: ready
    at: 2026-12-30T07:00:20Z
    by: agent-S-1087
  - to: in-progress
    at: 2026-12-30T07:00:21Z
    by: agent-S-1087
  - to: done
    at: 2026-12-30T07:04:57Z
    by: agent-S-1087
stream: S-1087
tags: [flai]
touches: [flai/cmd/guard.go, flai/cmd/guard_test.go, docs/users/flai-reference.md, docs/users/flai.md, docs/operators/settings.md, design/system/strategic-agents.md, design/system/flai-cli.md, design/system/agent-context.md, design/issues/I-0479-flai-guard-s-reading-of-a-role-s-shell-line-knows-no-interpreter-that-writes.md, design/issues/summary.md]
after: [T-4674]
usage:
  source: log
  seconds: 276
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 88
      output: 5711
      cache_read: 462860
      cache_write: 20183
      cost: 0.3686
---
# T-4675 Say in guard's help, the guides, and the design how flai guard reads an interpreter's code, show it through the hook, and close I-0479

## Work

It waits for T-4674, since it describes and tests the finished rule, and closes the issue that rule fixes.

- `flai/cmd/guard.go`'s help lists the programs that write and says "A write by an interpreter or a script, such as python -c or make, is not seen." Say what is seen now and what is not, then run `make flai-reference`.
- `docs/users/flai.md`: the three paragraphs on how the guard reads a line, one of which names `python -c` as unseen, and what `run_commands` and `run_scripts` cover for the assistant.
- `docs/operators/settings.md`: the rows of `run_scripts` and `run_commands`.
- `design/system/strategic-agents.md`: the shell-write item under Role files, the paragraph on what a container does not keep off the host, and the assistant's "Commands that write" and "Script files" items, which say the guard follows no symbolic link.
- `design/system/flai-cli.md`'s `flai guard` row and `design/system/agent-context.md`'s guard paragraph. Where another open story changes the same row, write a paragraph below the table instead.
- Tests in `flai/cmd/guard_test.go` that feed the hook's input to `flai guard`, one line for each of the issue's three forms.
- Close the issue in the worktree with `flai issue close I-0479 --reason "<what fixed it>" --commit`.

## Done when

- Through the hook, `python3 -c` that writes, `env -S 'git commit -m x'`, and a write through a link under the temporary folder each exit 2 for a role, and code that only reads exits 0
- Each document names the new rule once, links the ADR, and lists what the guard still does not see; no line still says an interpreter's code is not seen
- `docs/users/flai-reference.md` is current, and `flai test` and `flai check --strict` pass
- I-0479 is closed with a reason that names the ADR and the tests

## Notes
