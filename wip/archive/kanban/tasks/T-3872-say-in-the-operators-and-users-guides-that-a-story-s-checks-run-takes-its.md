---
id: T-3872
type: task
nature: improvement
title: Say in the operators' and users' guides that a story's checks run takes its checks, timeout, and cluster from its branch
status: done
parent: S-0901
owner: alex
created: 2026-12-09T05:07:18Z
updated: 2026-12-09T15:33:19Z
transitions:
  - to: ready
    at: 2026-12-09T10:06:59Z
    by: system-flow
  - to: in-progress
    at: 2026-12-09T10:17:38Z
    by: agent-S-0901
  - to: done
    at: 2026-12-09T15:33:19Z
    by: agent-S-0901
stream: S-0901
tags: [docs, checks, kluster]
touches: [docs/users/flai.md, docs/operators/settings.md, docs/operators/index.md]
after: [T-3860]
usage:
  source: log
  seconds: 1656
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 44
      output: 5201
      cache_read: 2066160
      cache_write: 105369
      cost: 0.9952
---
# T-3872 Say in the operators' and users' guides that a story's checks run takes its checks, timeout, and cluster from its branch

## Work

The guides say a story's checks are main's: `docs/users/flai.md` near line 2057 ("`kluster.agent_namespaces`, `checks`, and `checks_timeout_minutes` are read from main's manifest"), and `docs/operators/settings.md` (the `checks` and `checks_timeout_minutes` rows, near lines 76 and 124) and `docs/operators/index.md` (near line 475) describe the resolution without the branch.

Write what the ADR of T-3860 decides, which this task waits for so the guides follow the decision as recorded: a story's checks run takes its commands and timeout from the host's override, else from `system-flow.yaml` at the commit it checks; a manifest there that does not parse refuses the run; its namespace variables come from the block it was deployed with; `kluster.agent_namespaces`, a promotion, and `flai serve checks show` stay main's. Link the new ADR.

## Done when

- None of the three files says a story's `checks` or `checks_timeout_minutes` are read from main's manifest.
- Each says what wins, the host's override or the branch's manifest at the commit, and links the new ADR.
- `scripts/lint-md.sh` passes on the changed files.

## Notes
