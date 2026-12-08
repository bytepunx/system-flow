---
id: T-3771
type: task
nature: remediation
title: Record the sync refusal in an ADR, the CLI design, and the user guide
status: done
parent: S-0889
owner: alex
created: 2026-12-08T08:58:33Z
updated: 2026-12-08T10:48:45Z
transitions:
  - to: ready
    at: 2026-12-08T10:47:45Z
    by: agent-S-0889
  - to: in-progress
    at: 2026-12-08T10:47:46Z
    by: agent-S-0889
  - to: done
    at: 2026-12-08T10:48:45Z
    by: agent-S-0889
stream: S-0889
tags: [close-out, docs]
touches: [design/adrs/README.md, design/system/flai-cli.md, docs/users/flai.md, design/system/workflow.md]
after: [T-3769]
usage:
  source: log
  seconds: 59
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 13
      output: 4155
      cache_read: 972983
      cache_write: 39810
      cost: 0.5192
---
# T-3771 Record the sync refusal in an ADR, the CLI design, and the user guide

## Work

Record what T-3769 built. It waits for T-3769 so that the words match the refusal as built.

- Write an ADR with `flai adr new`: `flai stream sync` and `flai task done`'s sync refuse while a close-out, resolve, or state job of the story runs, and that job's own children are exempt through the job variable. Cite I-0424, the thread T-3767 opened, and the state job's refusal of a close-out it mirrors. flai writes the ADR file and regenerates `design/adrs/README.md`; `flai task done` adds the new file to the touches.
- `design/system/flai-cli.md` § The close-out job: the job variable its children get, and the refusal it causes in a sync.
- `docs/users/flai.md` § Story branches and § The close-out job: the refusal, its words, and what to do (wait for the story's `verified` event, then sync).
- Describe the behaviour in the present tense. Write no "until S-nnnn" line, as `documentation.md` says.

## Done when

- An accepted ADR records the refusal and the exemption, and `design/adrs/README.md` lists it.
- `design/system/flai-cli.md` and `docs/users/flai.md` describe the refusal in the sections above.
- The markdown lint passes on the changed files.

## Notes
