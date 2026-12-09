---
id: T-3809
type: task
nature: remediation
title: Count only the namespaces that count when flai serve refuses a deploy or passes over a story for kluster.agent_namespaces, with a test of I-0453's instance
status: done
parent: S-0896
owner: alex
created: 2026-12-09T00:33:02Z
updated: 2026-12-09T05:41:02Z
transitions:
  - to: ready
    at: 2026-12-09T05:19:59Z
    by: system-flow
  - to: in-progress
    at: 2026-12-09T05:20:00Z
    by: system-flow
  - to: done
    at: 2026-12-09T05:41:02Z
    by: agent-S-0896
stream: S-0896
tags: [kluster, serve, go]
touches: [flai/internal/serve/kluster_requests.go, flai/internal/serve/kluster_requests_test.go, flai/internal/serve/kluster.go]
after: [T-3806]
usage:
  source: log
  seconds: 1262
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 241
      output: 8933
      cache_read: 1950625
      cache_write: 101812
      cost: 1.1761
---
# T-3809 Count only the namespaces that count when flai serve refuses a deploy or passes over a story for kluster.agent_namespaces, with a test of I-0453's instance

## Work

In `flai/internal/serve/kluster_requests.go`, make `namespaceHolders` use T-3806's predicate, so a story in progress whose namespace it kept from review is not a holder. The deploy refusal over the limit then names only the holders that count. In `flai/internal/serve/kluster.go`, `namespaceUnavailable` follows the same count, so a state job's cluster step and the look no longer skip a story for kept namespaces.

Reproduce I-0453 in a test. Set `kluster.agent_namespaces` to 2. Two stories went from review back to in-progress, each holding the namespace its review deploy made. A third story in progress has none. Its deploy request is queued, not refused, and `namespaceUnavailable` is empty for it. Show too that a third story is still refused while two stories pulled into in-progress hold namespaces.

Waits for T-3806, whose predicate and record field it calls. It runs beside T-3810: they share no path.

## Done when

- The I-0453 test passes, and fails without the change.
- The refusal test with two counted holders still passes.
- `flai test` on the changed paths passes.

## Notes
