---
id: T-4419
type: task
nature: improvement
title: The design tokens, component examples, and agent routes return the helper's need for a newer flai in place of their own words
status: done
parent: S-1038
owner: alex
created: 2026-12-23T03:57:23Z
updated: 2026-12-24T18:27:07Z
transitions:
  - to: ready
    at: 2026-12-24T18:08:17Z
    by: agent-S-1038
  - to: in-progress
    at: 2026-12-24T18:08:21Z
    by: agent-S-1038
  - to: done
    at: 2026-12-24T18:27:07Z
    by: agent-S-1038
stream: S-1038
tags: [dashboard]
touches: [flaiover/src/routes/api/design/tokens/+server.ts, flaiover/src/routes/api/design/tokens/tokens.test.ts, flaiover/src/routes/api/components/examples/+server.ts, flaiover/src/routes/api/components/examples/examples.test.ts, flaiover/src/routes/api/agent/+server.ts, flaiover/src/routes/api/agent/agent.test.ts, flaiover/src/lib/server/agent.ts, flaiover/src/lib/server/agent.test.ts, flaiover/src/routes/merge/merge.svelte.test.ts]
after: [T-4417]
usage:
  source: log
  seconds: 1126
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 153
      output: 16722
      cache_read: 3442832
      cache_write: 91738
      cost: 1.6223
---
# T-4419 The design tokens, component examples, and agent routes return the helper's need for a newer flai in place of their own words

## Work

Criterion 1, the routes. It waits for T-4417, whose helper it uses.

- `routes/api/design/tokens/+server.ts` (about line 24), `routes/api/components/examples/+server.ts` (81), `routes/api/agent/+server.ts` (9, `flai host upgrade` or `self-upgrade`), and `lib/server/agent.ts` (323, "upgrade flai on the host, then run flai serve stop and flai dashboard"): return the helper's data. Keep `flai dashboard` where flai is not running at all, which stays in a shell.
- Update the tests that pin the old text, `lib/server/agent.test.ts` (about lines 689–692) among them.

## Done when

- Each route's test finds the need as data and no "upgrade flai on the host" text.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
