---
id: T-3869
type: task
nature: improvement
title: Refuse a strategic role's shell command that writes a file its role file does not let it edit
status: done
parent: S-0920
owner: alex
created: 2026-12-09T05:07:13Z
updated: 2026-12-09T15:24:32Z
transitions:
  - to: ready
    at: 2026-12-09T10:08:04Z
    by: agent-S-0920
  - to: in-progress
    at: 2026-12-09T10:08:04Z
    by: agent-S-0920
  - to: done
    at: 2026-12-09T15:24:32Z
    by: agent-S-0920
stream: S-0920
tags: [guard, go]
touches: [flai/internal/guard/writes.go, flai/internal/guard/roles.go, flai/internal/guard/writes_test.go, flai/internal/guard/roles_test.go, flai/cmd/guard_test.go]
after: [T-3863]
usage:
  source: log
  seconds: 1621
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 66
      output: 343
      cache_read: 3609434
      cache_write: 562684
      cost: 1.6416
---
# T-3869 Refuse a strategic role's shell command that writes a file its role file does not let it edit

## Work

Build the rule T-3863's ADR records; it waits for T-3863 because it implements that decision.

- In `flai/internal/guard/writes.go`, give the guard every file a simple command writes outside the temporary folder, not only the first that `written` returns: a helper beside `written` (for example `writes`), which `written` can be made from so the read-only sub-agent's check in `call.go` keeps its behaviour. Keep the placeholders `patchNames` and `.` as files, so a role is refused them.
- In `flai/internal/guard/roles.go`, `asRole`, case `Shell`: after `refuse` passes each simple command of `parse(c.Command)`, judge each file it writes, and a `flai kluster exec` command's file as `asSubAgent` does, with `held.edit`. Refuse the first file `held.edit` refuses, through `held.refused`, naming the command and the file, with the reason `held.edit` gives. Keep `arguments` for `refuse`, so redirections still neither allow nor refuse a flai or git call (S-0613).
- Tests in `flai/internal/guard/roles_test.go`: each built-in role (`planGuard`, the orchestrator, the analyzer, the curator) and a defined role is refused `echo x > notes.md`, `tee notes.md`, `sed -i s/a/b/ notes.md`, `cp a b`, and `bash -c "echo x > notes.md"`. Each passes `> /tmp/x`, `2>/dev/null`, `2>&1`, and `tee /tmp/x`. The analyzer passes a redirect into `design/analysis/` and is refused one into `design/issues/`. The test `TestARedirectionNeitherAllowsNorRefusesARoleFilesCall` still passes unchanged. Add to `flai/internal/guard/writes_test.go` the case of a command that writes two files, the second outside the temporary folder. Add one end-to-end case to `flai/cmd/guard_test.go` beside `TestGuardRefusesAReadOnlySubAgentsShellWrite`: a hook input with `FLAI_ROLE=plan` and a redirect into the checkout exits 2.

## Done when

- A strategic role's own shell command that writes a file outside the temporary folder, and outside a folder its role file's `files` names, is refused, and the refusal names the command and the file.
- The tests above pass with `flai test` on the changed paths, and the existing guard tests still pass.
- `flai check --strict` passes.

## Notes
