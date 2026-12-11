---
id: T-3969
type: task
nature: remediation
title: Close I-0464, citing fd8d6e9df and the test's new guard
status: done
parent: S-0936
owner: alex
created: 2026-12-11T05:11:38Z
updated: 2026-12-11T07:48:45Z
transitions:
  - to: ready
    at: 2026-12-11T07:48:43Z
    by: agent-S-0936
  - to: in-progress
    at: 2026-12-11T07:48:43Z
    by: agent-S-0936
  - to: done
    at: 2026-12-11T07:48:45Z
    by: agent-S-0936
stream: S-0936
tags: [flai]
touches: [design/issues/I-0464-testlayergivestheargumentsscriptsagentimagegives-looks-for-pnpm-version-in.md, design/issues/summary.md]
after: [T-3968]
usage:
  source: log
  seconds: 0
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 2
      output: 16
      cache_read: 244249
      cache_write: 1434
      cost: 0.0978
---
# T-3969 Close I-0464, citing fd8d6e9df and the test's new guard

## Work

Close I-0464 in the story's worktree:

```sh
flai issue close I-0464 --commit --reason "<reason>"
```

The reason says what fixed the issue. S-0902's commit fd8d6e9df made `TestLayerGivesTheArgumentsScriptsAgentImageGives` read `PNPM_VERSION` from `scripts/tools/pnpm/package.json`, where S-0905 moved the pin. T-3968 confirmed that fix, reproduced the failure at fd8d6e9df's parent, and made the test fail by name if the pin moves again. `--commit` writes the issue's file and `design/issues/summary.md` and commits them on the story's branch.

This task waits for T-3968, because the reason cites what T-3968 confirmed and added.

## Done when

- I-0464's status is `closed`, and its body ends with the reason, which names fd8d6e9df and T-3968.
- `design/issues/summary.md` no longer lists I-0464 as open.
- `flai check --strict` is clean on the story's branch.

## Notes
