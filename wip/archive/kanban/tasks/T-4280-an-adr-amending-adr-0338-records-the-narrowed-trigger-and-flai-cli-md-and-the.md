---
id: T-4280
type: task
nature: remediation
title: An ADR amending ADR-0338 records the narrowed trigger, and flai-cli.md and the users guide say what triggers the request
status: done
parent: S-1010
owner: alex
created: 2026-12-18T00:08:01Z
updated: 2026-12-18T01:16:38Z
transitions:
  - to: ready
    at: 2026-12-18T01:15:29Z
    by: agent-S-1010
  - to: in-progress
    at: 2026-12-18T01:15:30Z
    by: agent-S-1010
  - to: done
    at: 2026-12-18T01:16:38Z
    by: agent-S-1010
stream: S-1010
tags: [cli]
touches: [design/adrs/README.md, design/system/flai-cli.md, docs/users/flai.md, design/adrs/0395-flai-serve-asks-on-its-own-for-a-story-s-rebase-and-resolve-only-when-main.md, flai/internal/serve/autoresolve.go]
after: [T-4279]
usage:
  source: log
  seconds: 68
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 53
      output: 16505
      cache_read: 4488734
      cache_write: 212561
      cost: 2.5566
---
# T-4280 An ADR amending ADR-0338 records the narrowed trigger, and flai-cli.md and the users guide say what triggers the request

## Work

Record the narrowed trigger as built (criterion 4).

- Write an ADR with `flai adr new` that refines ADR-0338 §1. The request is written only when the acceptance's `verify_behind_main` would send back a tier at main's head, by ADR-0342 §4's leave-outs and ADR-0303's overlap rule, or when main changed a path the story's branch changes. The journal's `asked` line names those paths. Cite S-1010's evidence: S-0940 was asked for six times on 2026-12-11, over digest entries among other paths. Accept it with `flai adr accept`, which writes `design/adrs/README.md` again.
- In `design/system/flai-cli.md` § Commands › The close-out job, rewrite only the **The request.** item under "Rebase and resolve on its own (S-0867)". S-1011 and S-1012 change other parts of this file.
- In `docs/users/flai.md` § Accept and release, rewrite only the sentence of the paragraph on what `flai serve` asks for on its own that says which stories it looks for, linking the new ADR.

It waits for T-4279 because it describes the trigger as that task built it.

## Done when

- The new ADR is accepted, refines ADR-0338, and is listed in `design/adrs/README.md`.
- `design/system/flai-cli.md` and `docs/users/flai.md` say what triggers the request, and neither says "outside `wip/`" for it any more.
- `flai test` on the changed markdown files passes.

## Notes
