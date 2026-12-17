---
id: T-4177
type: task
nature: improvement
title: Decide in an ADR that the auto-upgrade asks the host only for a published release and resolves its upgrade thread once the release is installed
status: done
parent: S-0990
owner: alex
created: 2026-12-17T08:32:08Z
updated: 2026-12-17T13:20:39Z
transitions:
  - to: ready
    at: 2026-12-17T13:20:17Z
    by: agent-S-0990
  - to: in-progress
    at: 2026-12-17T13:20:17Z
    by: agent-S-0990
  - to: done
    at: 2026-12-17T13:20:39Z
    by: agent-S-0990
stream: S-0990
tags: [flai, serve, docs]
touches: [design/adrs/README.md]
usage:
  source: log
  seconds: 22
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 8
      output: 2418
      cache_read: 493763
      cache_write: 27707
      cost: 0.3221
---
# T-4177 Decide in an ADR that the auto-upgrade asks the host only for a published release and resolves its upgrade thread once the release is installed

## Work

Write the decision the story's `### Planning` proposes as a new ADR with `flai adr new`, which names the file and regenerates `design/adrs/README.md`. It refines ADR-0158 point 6 and ADR-0161; set `refines` to both.

- Context: I-0471's two instances and Finding 3 of `design/analysis/2026-12-14-all.md`. 44 of the week's 100 asks were refused as not published, and `upgradeRetry` left the host a release behind for 15 minutes after each. TH-1272 and TH-1442 stayed open after their releases were installed.
- Decision, point one: before it asks the host for a release, `flai serve` asks whether it is published, as ADR-0161 does before the thread. While it is not, it logs at info, asks nothing, records no attempt, and starts no drain, and the next minute's look asks again. A release found published is remembered. When the lookup fails, it asks the host as before. The 15 minutes stay only for a published release the host refused.
- Decision, point two: on its first look at each served project after it starts, `flai serve` resolves each open thread it opened on the project's `system-flow.yaml` asking for a release at or below the flai it runs, as `flai serve`, with a reason naming the installed version.
- Consequences: the host catches up about a minute after publication; TH-1272 and TH-1442 are resolved on the first start of the new flai.

Accept it: the plan's thread on S-0990 proposed it before the operator finalized the story. This task comes first because the code, the guides, and the action's description each follow the ADR's words.

## Done when

- The new ADR is accepted, refines ADR-0158 and ADR-0161, and is listed in `design/adrs/README.md`.
- `flai check --strict` reports nothing on it.

## Notes
