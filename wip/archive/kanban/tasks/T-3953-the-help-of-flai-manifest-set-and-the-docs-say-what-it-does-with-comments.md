---
id: T-3953
type: task
nature: remediation
title: The help of flai manifest set and the docs say what it does with comments
status: done
parent: S-0931
owner: alex
created: 2026-12-11T02:51:34Z
updated: 2026-12-11T03:20:33Z
transitions:
  - to: ready
    at: 2026-12-11T03:20:18Z
    by: agent-S-0931
  - to: in-progress
    at: 2026-12-11T03:20:18Z
    by: agent-S-0931
  - to: done
    at: 2026-12-11T03:20:33Z
    by: agent-S-0931
stream: S-0931
tags: [docs]
touches: [flai/cmd/manifest.go, docs/users/flai-reference.md, docs/users/flai.md, design/system/project-manifest.md]
after: [T-3951, T-3952]
usage:
  source: log
  seconds: 15
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 3
      output: 1955
      cache_read: 308265
      cache_write: 15156
      cost: 0.222
---
# T-3953 The help of flai manifest set and the docs say what it does with comments

## Work

It waits for T-3951 and T-3952: it says what they decided, where a comment between tiers goes and whether `kluster.components` keeps its comments, as their Notes record it.

- In `flai/cmd/manifest.go`, say in the `Long` help of `flai manifest set` what it does with comments in a list it writes: each tier's comments stay with that tier, a comment between tiers goes where T-3951 put it, and a removed tier's comments go with it. Say the same of `kluster.components`, or say that it drops them, as T-3952 decided.
- Regenerate `docs/users/flai-reference.md` with `make flai-reference`.
- In `docs/users/flai.md`, change the sentence of the `flai manifest set` section that says the comments are kept to say the same.
- In `design/system/project-manifest.md`, change the "How it writes" item of `flai manifest set` to say the same, and bump its `updated`.

## Done when

- The help, `docs/users/flai-reference.md`, `docs/users/flai.md`, and `design/system/project-manifest.md` say what `flai manifest set` does with comments, those of a removed tier included (criterion 5).
- `flai test` on the four files passes, `TestReferenceIsCurrent` among its tiers.

## Notes
