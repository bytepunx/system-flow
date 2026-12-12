---
id: T-4052
type: task
nature: feature
title: flai guard refuses flai migrate settings, but its listing and --dry-run, to every sub-agent and every session flai serve started
status: done
parent: S-0957
owner: alex
created: 2026-12-12T00:23:54Z
updated: 2026-12-12T08:40:59Z
transitions:
  - to: ready
    at: 2026-12-12T08:28:34Z
    by: agent-S-0957
  - to: in-progress
    at: 2026-12-12T08:28:34Z
    by: agent-S-0957
  - to: done
    at: 2026-12-12T08:40:59Z
    by: agent-S-0957
stream: S-0957
tags: [cli]
touches: [flai/internal/guard/hostconfig.go, flai/internal/guard/hostconfig_test.go]
usage:
  source: log
  seconds: 733
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 40
      output: 213
      cache_read: 1248211
      cache_write: 145591
      cost: 0.5577
---
# T-4052 flai guard refuses flai migrate settings, but its listing and --dry-run, to every sub-agent and every session flai serve started

## Work

`flai migrate settings <key>` writes and commits the manifests of every project the host serves, outside the agent's own story. Refuse it, in every form a shell line takes, to every sub-agent and every session `flai serve` started, as `writesHost` in `flai/internal/guard/hostconfig.go` refuses the commands that write the host configuration (ADR-0220). The refusal names the command and says the migration is the operator's, run in their own shell.

Let pass the forms that change nothing: `flai migrate settings` with no key, which lists, and any form with `--dry-run`, or `-h` and `--help` where they stand as flags. The operator's own session, outside `flai serve`, passes.

It waits for no task: the command's name and its flags are fixed by the plan, and the guard reads only the command line.

## Done when

Tests in `hostconfig_test.go` cover a refused run for a sub-agent and for a served story's agent, the listing and `--dry-run` passing, a form inside a compound shell line, and the operator's own session passing. The Go tiers pass under `flai test` on the files.

## Notes
