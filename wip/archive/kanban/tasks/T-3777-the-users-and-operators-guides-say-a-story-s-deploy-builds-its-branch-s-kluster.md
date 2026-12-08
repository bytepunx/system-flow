---
id: T-3777
type: task
nature: remediation
title: The users' and operators' guides say a story's deploy builds its branch's kluster components, and I-0447 is closed
status: done
parent: S-0890
owner: alex
created: 2026-12-08T08:58:53Z
updated: 2026-12-08T09:57:09Z
transitions:
  - to: ready
    at: 2026-12-08T09:44:20Z
    by: agent-S-0890
  - to: in-progress
    at: 2026-12-08T09:44:20Z
    by: agent-S-0890
  - to: done
    at: 2026-12-08T09:57:09Z
    by: agent-S-0890
stream: S-0890
tags: [kluster, docs]
touches: [docs/users/flai.md, docs/operators/settings.md, design/issues/I-0447-flai-kluster-deploy-builds-and-loads-the-main-checkout-s-kluster-components-not.md, design/issues/summary.md]
after: [T-3774]
usage:
  source: log
  seconds: 769
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 249
      output: 4237
      cache_read: 1245283
      cache_write: 35407
      cost: 0.5635
---
# T-3777 The users' and operators' guides say a story's deploy builds its branch's kluster components, and I-0447 is closed

## Work

This task waits for T-3774: the guides describe what the code does once it lands.

- `docs/users/flai.md` § Run a project's kluster: where it says a deploy runs in the worktree at its head, say that a story's deploy builds the `kluster.build` or `kluster.components` of the manifest at its branch's head, and that the rest of the block, and `flai kluster promote`, stay main's. Say what an invalid branch block does.
- `docs/operators/settings.md`: in the `kluster.build` and `kluster.components[].name` rows, say that a story's deploy reads them from the story branch's head and a promote from main's.

Close the issue with `flai issue close I-0447 --reason`, saying what fixed it and naming the decision on T-3770's thread. That writes the issue file and `design/issues/summary.md`.

## Done when

- Both guides say where a story's deploy and a promote read their builds.
- I-0447 is closed with a reason, and `design/issues/summary.md` lists it closed.
- `flai test docs/users/flai.md docs/operators/settings.md` passes.

## Notes
