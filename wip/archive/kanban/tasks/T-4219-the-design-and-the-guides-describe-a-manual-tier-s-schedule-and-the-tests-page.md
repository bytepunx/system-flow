---
id: T-4219
type: task
nature: improvement
title: The design and the guides describe a manual tier's schedule and the Tests page, and drop the hand-written cron and systemd timer
status: done
parent: S-0985
owner: alex
created: 2026-12-17T08:37:39Z
updated: 2026-12-17T14:44:27Z
transitions:
  - to: ready
    at: 2026-12-17T14:25:57Z
    by: agent-S-0985
  - to: in-progress
    at: 2026-12-17T14:25:57Z
    by: agent-S-0985
  - to: done
    at: 2026-12-17T14:44:27Z
    by: agent-S-0985
stream: S-0985
tags: [docs]
touches: [docs/operators/index.md, docs/contributors/index.md, docs/users/flaiover.md, design/system/project-manifest.md, design/system/flaiover-dashboard.md, design/system/flai-cli.md, design/conventions/tooling.md, design/conventions/code-quality.md, design/system/agent-adapters.md, docs/users/flai.md, flaiover/src/lib/server/tests.ts]
after: [T-4216]
usage:
  source: log
  seconds: 1110
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 522
      output: 46088
      cache_read: 8256110
      cache_write: 334462
      cost: 4.4718
---
# T-4219 The design and the guides describe a manual tier's schedule and the Tests page, and drop the hand-written cron and systemd timer

## Work

Describe what T-4211, T-4214, and T-4216 built, and the page T-4218 builds, each where its readers look:

- `docs/operators/index.md`: rewrite § The gateway checks on the host's schedule (S-0548) around the Tests page and the schedule key, keeping the spend, the 402 handling, and where the keys go. Drop the cron line and the systemd units. Remove the I-0493 row from § What you still do in a shell. Name the host action under its own section if the ADR adds one.
- `docs/contributors/index.md` § Gateway checks: say how a run is started and where its record is.
- `docs/users/flaiover.md` § Ops: a Tests subsection.
- `design/system/project-manifest.md`: the schedule key beside `manual`.
- `design/system/flaiover-dashboard.md` § Views: the Tests page in the Ops group, and its writes.
- `design/system/flai-cli.md`: the tier scheduler in `flai serve`.
- `design/conventions/tooling.md` § Project additions: the gateway tier runs by name, on its schedule, or from the Tests page.
- `template/CHANGELOG.md`: one line under `## Unreleased`.

Each step or behaviour in its own sentence, in the present tense, naming no story in backlog or ready. It waits for T-4216, whose method names and record the documents give. It runs beside T-4218, which touches none of these files.

## Done when

- No document gives a cron line or a systemd timer for the gateway checks.
- `docs/operators/index.md` § What you still do in a shell has no row for I-0493.
- Each document above names the schedule key, the host action, and the Tests page as the ADR decides them.
- `flai test` passes on the paths changed, the markdown lint with them.

## Notes
