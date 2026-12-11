---
id: T-3979
type: task
nature: remediation
title: Say that flai manifest set keeps the comments inside an agent and a command, and close I-0465
status: done
parent: S-0939
owner: alex
created: 2026-12-11T05:23:09Z
updated: 2026-12-11T08:28:43Z
transitions:
  - to: ready
    at: 2026-12-11T08:28:34Z
    by: system-flow
  - to: in-progress
    at: 2026-12-11T08:28:34Z
    by: system-flow
  - to: done
    at: 2026-12-11T08:28:43Z
    by: agent-S-0939
stream: S-0939
tags: [flai, docs]
touches: [flai/cmd/manifest.go, docs/users/flai-reference.md, docs/users/flai.md, design/system/project-manifest.md, design/issues/I-0465-flai-manifest-set-drops-the-comments-inside-an-agent-block-or-a-command-list-it.md, design/issues/summary.md]
after: [T-3976, T-3977, T-3978]
usage:
  source: log
  seconds: 5
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 2
      output: 9
      cache_read: 337874
      cache_write: 2829
      cost: 0.1356
---
# T-3979 Say that flai manifest set keeps the comments inside an agent and a command, and close I-0465

## Work

Three places say the comments inside an agent block or an argument list that is written again are not kept. Rewrite each to say what T-3976 and T-3977 made true, and close the issue.

- `flai/cmd/manifest.go`, the `set` command's long help: replace the sentence "A comment inside an agent or an argument list that is written again is not kept." with what is kept: an agent's comments stay with each key still in it, and a command keeps its layout and the comments of its arguments still in it. Regenerate `docs/users/flai-reference.md` with `make flai-reference`.
- `docs/users/flai.md`, the `flai manifest set` section: the same change to its last sentence on comments.
- `design/system/project-manifest.md`, **How it writes.**: replace "The comments inside an agent's block or an argument list that is written again are not kept." with the rule for each, and say that `components` written by `flai components config` and `flai subproject set` keeps its fields' comments.
- Close the issue: `flai issue close I-0465 --reason "<what fixed it>"`, naming S-0939 and the three writers, which regenerates `design/issues/summary.md`.

It waits for T-3976, T-3977, and T-3978: it describes what they built.

## Done when

- [ ] No line of the help, `docs/users/flai.md`, or `design/system/project-manifest.md` says a comment inside an agent or an argument list is dropped
- [ ] `docs/users/flai-reference.md` matches the help (`TestReferenceIsCurrent` passes)
- [ ] I-0465 is closed with a reason naming what fixed it
- [ ] `flai test` on the changed paths passes

## Notes
