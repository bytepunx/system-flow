---
id: T-4508
type: task
nature: remediation
title: flai-cli.md's section on actions describes only what main builds and words the rest as what ADR-0402 decides
status: done
parent: S-1060
owner: alex
created: 2026-12-24T04:31:39Z
updated: 2026-12-25T06:30:16Z
transitions:
  - to: ready
    at: 2026-12-25T06:26:26Z
    by: agent-S-1060
  - to: in-progress
    at: 2026-12-25T06:26:27Z
    by: agent-S-1060
  - to: done
    at: 2026-12-25T06:30:16Z
    by: agent-S-1060
stream: S-1060
tags: [cli]
touches: [design/system/flai-cli.md]
usage:
  source: log
  seconds: 229
  estimated: true
  priced_by: harness
  models:
    - model: claude-haiku-5-5
      input: 52
      output: 36837
      cache_read: 2269741
      cache_write: 144069
      cost: 0.1868
    - model: claude-opus-5-5
      input: 9
      output: 1304
      cache_read: 399847
      cache_write: 13694
      cost: 0.2156
  strategic:
    - kind: orchestrator
      seconds: 8
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 2
          output: 24
          cache_read: 111738
          cache_write: 3404
          cost: 0.0436
---
# T-4508 flai-cli.md's section on actions describes only what main builds and words the rest as what ADR-0402 decides

## Work

Read `design/system/flai-cli.md` § Internal structure › Actions a message carries (ADR-0402). Check each thing it names against main's code:

- the package `flai/internal/actions` and an action's fields;
- the test that checks each action's method against the host API's write table;
- the `host_action` and `enabled` the host API adds when it serves an action;
- `run.status {request_id}`;
- the `run` notification.

S-1031 was in progress when this was planned. It builds some of these, and its T-4385 rewrites this subsection. If S-1031 has landed, keep what it describes as built, under the names its code uses.

Reword each claim main does not build as what ADR-0402 decides, in the voice of `design/system/flaiover-dashboard.md` § Actions a message carries (E-0043) ("ADR-0402 decides…"). You may also link to that section rather than repeat it. Write no "until S-nnnn", no "a later story", and no list of which E-0043 stories have landed (`design/conventions/documentation.md`, project additions). Bump `updated`.

Change only this subsection. S-1033 and S-1034 change other sections of this file.

Waits for nothing: it is the story's main change.

## Done when

- Each sentence of the subsection either describes code on main, which you can name by file or symbol, or is worded as ADR-0402's decision.
- The subsection has no forward reference to a story.
- `updated` is today's date.
- `flai check --strict` and the markdown lint pass on `design/system/flai-cli.md`.

## Notes
