---
id: T-4115
type: task
nature: feature
title: Hold the assistant's shell writes to run_commands, and scripts run by any interpreter to run_scripts, in flai guard
status: done
parent: S-0972
owner: alex
created: 2026-12-16T09:39:25Z
updated: 2026-12-16T10:11:26Z
transitions:
  - to: ready
    at: 2026-12-16T09:58:42Z
    by: agent-S-0972
  - to: in-progress
    at: 2026-12-16T09:58:42Z
    by: agent-S-0972
  - to: done
    at: 2026-12-16T10:11:26Z
    by: agent-S-0972
stream: S-0972
tags: [cli]
touches: [flai/internal/guard/assist.go, flai/internal/guard/assist_test.go, flai/internal/guard/roles.go, flai/internal/guard/guard_refusals.go, flai/internal/guard/guard_scripts_test.go, flai/cmd/guard.go, docs/users/flai-reference.md, flai/internal/guard/guard_shell.go, flai/cmd/guard_test.go, flai/internal/guard/interpreters.go, flai/internal/guard/interpreters_test.go]
after: [T-4114]
usage:
  source: log
  seconds: 764
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 2342
      output: 10231
      cache_read: 1629436
      cache_write: 98173
      cost: 1.3249
---
# T-4115 Hold the assistant's shell writes to run_commands, and scripts run by any interpreter to run_scripts, in flai guard

## Work

In `flai guard`, for the role `assist` alone, let a shell command that writes a file outside the temporary folder pass while the role file's `run_commands` entry is on, through the manifest's setting or `FLAI_ALLOW`, by the path `shellWrite` and the ADR-0351 rule in `flai/internal/guard/roles.go` and `writes.go` take today, and refuse it otherwise with a refusal that names the setting and tells the assistant to ask for it. Keep every other refusal as it is while the permission is on: git's writes, a flai command the role file does not grant, a write to the host's configuration (ADR-0220), and an Edit or Write. Then judge a script file run by an interpreter that is not a shell, such as `python3`, `node`, `perl`, `ruby`, or a program whose shebang names one, under `run_scripts` as `runScript` in `guard_refusals.go` judges a shell script; a one-line program given inline, such as `python3 -c`, stays as it is. Say both in the help of `flai guard` in `flai/cmd/guard.go`. Test each case, on, off, and allowed for the message, in `assist_test.go` and `guard_scripts_test.go`.

It waits for T-4114, whose role file entry the guard reads.

## Done when

- With `run_commands` on or allowed, `mkdir -p /some/folder` and `echo x > /some/file` pass for the assistant; with it off they are refused, naming the setting.
- With it on, `git commit`, `flai serve enable x`, and an Edit stay refused.
- `python3 build.py` is refused while `run_scripts` is off and passes while it is on.
- `flai test` passes on the changed paths.

## Notes
