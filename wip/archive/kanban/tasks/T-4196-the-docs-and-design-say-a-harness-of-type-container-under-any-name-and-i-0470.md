---
id: T-4196
type: task
nature: remediation
title: The docs and design say a harness of type container under any name, and I-0470 is closed
status: done
parent: S-0995
owner: alex
created: 2026-12-17T08:34:29Z
updated: 2026-12-17T15:45:56Z
transitions:
  - to: ready
    at: 2026-12-17T15:45:31Z
    by: agent-S-0995
  - to: in-progress
    at: 2026-12-17T15:45:34Z
    by: agent-S-0995
  - to: done
    at: 2026-12-17T15:45:56Z
    by: agent-S-0995
stream: S-0995
tags: [docs, issues]
touches: [docs/users/flai.md, docs/operators/runbooks/agent-container.md, design/system/flai-cli.md, design/issues/I-0470-a-named-harness-of-type-container-is-not-seen-as-container-by-the-checks-the.md, design/issues/summary.md]
after: [T-4194]
usage:
  source: log
  seconds: 22
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 14
      output: 4045
      cache_read: 1154234
      cache_write: 44411
      cost: 0.5823
---
# T-4196 The docs and design say a harness of type container under any name, and I-0470 is closed

## Work

Third layer: it waits for T-4195, the last task that changes behaviour, so that the docs and the issue's reason describe what the story built.

Rewrite the lines that say an agent "runs on `container`" or "on `harness: container`" where they mean its harness's type, each in the present tense:

- `docs/users/flai.md`, under "A container story's close-out and checks": a story whose agent runs on a harness of type container, whatever its name, as ADR-0372 names harnesses.
- `docs/operators/runbooks/agent-container.md`, under "The close-out's and the checks' containers": the same.
- `design/system/flai-cli.md`, under "The container harness (S-0508)": in "One command in a story's container" and the `agentimage` paragraph, that the checks, the close-out, and `Needed` resolve the agent's harness name to its type and take the named harness's images, as the start does.

Then close the issue: `flai issue close I-0470 --reason "<what fixed it>"`, naming the resolution of the harness name in `serve`'s checks and close-out (T-4192) and in `agentimage.Needed` and its callers (T-4194, T-4195).

## Done when

- The three documents describe a harness of type container under any name, and `flai check --strict` and the markdown lint pass on them.
- `flai issue list` shows I-0470 closed, with the reason, and `design/issues/summary.md` no longer lists it.
- Criterion 2 of S-0995 is ticked.

## Notes
