---
id: T-4206
type: task
nature: improvement
title: Document flai host's start at boot in the operators guide, the install and delete runbooks, and the user guides, and close I-0492
status: done
parent: S-0986
owner: alex
created: 2026-12-17T08:36:19Z
updated: 2026-12-17T12:58:34Z
transitions:
  - to: ready
    at: 2026-12-17T12:55:42Z
    by: agent-S-0986
  - to: in-progress
    at: 2026-12-17T12:55:42Z
    by: agent-S-0986
  - to: done
    at: 2026-12-17T12:58:34Z
    by: agent-S-0986
stream: S-0986
tags: [docs, host]
touches: [docs/operators/index.md, docs/operators/runbooks/install.md, docs/operators/runbooks/delete.md, docs/users/flai.md, docs/users/flaiover.md, design/issues/I-0492-nothing-starts-flai-host-and-the-dashboard-again-after-the-machine-restarts-so.md]
after: [T-4203, T-4205]
usage:
  source: log
  seconds: 172
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 42
      output: 15223
      cache_read: 2647692
      cache_write: 87641
      cost: 1.3648
---
# T-4206 Document flai host's start at boot in the operators guide, the install and delete runbooks, and the user guides, and close I-0492

## Work

Write down what the operator now does, once the command (T-4203) and the Host page's switch (T-4205) exist, so it waits for both.

- `docs/operators/index.md`: in "What you still do in a shell", replace the I-0492 gap row. Turning the start at boot on moves to the install step or the Host page, and the row keeps only what stays in a shell with its reason, such as Windows, or WSL without systemd. Describe the start at boot in the `flai host` section, and how the host then starts the recorded dashboard again.
- `docs/operators/runbooks/install.md`: a step after the first `flai dashboard` that runs `flai host autostart enable`, with its check, and a troubleshooting row for a refused linger or a missing systemd user manager.
- `docs/operators/runbooks/delete.md`: `flai host autostart disable` before `flai host stop`.
- `docs/users/flai.md` § flai host: the `autostart` subcommands.
- `docs/users/flaiover.md`, the Host page: the switch.
- Close the issue with `flai issue close I-0492 --reason` naming the ADR, the command, and the Host page's switch.

## Done when

- No document still lists the restart as a gap, and the install runbook turns the start at boot on.
- I-0492 is closed with its reason, and `design/issues/summary.md` no longer lists it.
- `flai check --strict` and the markdown lint pass, with no `docs.unstarted-story` finding.

## Notes
