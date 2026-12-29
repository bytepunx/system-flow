---
id: T-4585
type: task
nature: remediation
title: A Go error carries a shell-only step's reason and guide section, which the fatal event names and the host API's refusal returns
status: done
parent: S-1071
owner: alex
created: 2026-12-28T23:39:16Z
updated: 2026-12-29T10:33:53Z
transitions:
  - to: ready
    at: 2026-12-29T10:17:09Z
    by: agent-S-1071
  - to: in-progress
    at: 2026-12-29T10:17:09Z
    by: agent-S-1071
  - to: done
    at: 2026-12-29T10:33:53Z
    by: agent-S-1071
stream: S-1071
tags: [cli]
touches: [flai/internal/actions/refusal.go, flai/internal/actions/refusal_test.go, flai/cmd/refusal_test.go, flai/cmd/root.go, flai/internal/hostapi/writes_outcome.go, flai/internal/hostapi/writes_outcome_test.go, flaiover/src/lib/components/WorktreeUncommitted.svelte, flaiover/src/lib/components/WorktreeUncommitted.svelte.test.ts, flaiover/src/lib/refusal.test.ts, flaiover/src/lib/refusal.ts]
usage:
  source: log
  seconds: 1004
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 138
      output: 3644
      cache_read: 828878
      cache_write: 32808
      cost: 0.5017
    - model: claude-sonnet-5-6
      input: 180
      output: 93790
      cache_read: 9145889
      cache_write: 905999
      cost: 4.1178
---
# T-4585 A Go error carries a shell-only step's reason and guide section, which the fatal event names and the host API's refusal returns

## Work

Today an error carries only actions. `fail` in `flai/cmd/root.go` names only `actions` on the fatal event, and `outcome` in `flai/internal/hostapi/writes_outcome.go` copies only those.

- In `flai/internal/actions/refusal.go`, next to `WithActions`, add a constructor that wraps an error with a step kept to a shell: a reason and the guide's section. The words and the error chain stay as they are. A nil error stays nil. An error may carry actions and a shell step at once, in either order of wrapping.
- Put the guide's section and the two reasons this story needs in that package, since `flai/internal/serve` writes the refusals and `hostapi` checks the words. Both are the operators guide's words, word for word, from "What you still do in a shell": `auto-approve`'s, "With it on, an agent can change its own settings and hooks unattended", and the key row's, "flai keeps the name of the variable and never the key". `shellGuide` and `shellReasons` in `writes_outcome.go` then read them from there, so that each text is written once.
- In `flai/cmd/refusal.go`, add the reader of the first shell step in an error's chain, beside `errorActions`. `fail` adds it to the fatal event as `reason` and `guide`.
- In `outcome`, copy the fatal event's `reason` and `guide` into the refusal's data, on both paths: an exit code that carries a payload, and any other. Take them only when both are there.
- A payload may hold a `reason` of its own, flai's words for the refusal, as `{"refused": {"reason": ...}}` does. Never overwrite it, and add no `guide` beside it, since the dashboard would read those words as the guide's.

It waits for no other task.

## Done when

- A test of the constructor covers the words, the chain, a nil error, and an error with both actions and a shell step.
- A test of the fatal event finds `reason` and `guide`, with and without `actions`. An error with no shell step names neither.
- A test of `outcome` finds both in the data on each path. It covers a fatal event with only one of the two, and a payload whose own `reason` is kept.
- The test that holds `shellReasons` to the guide also holds the key row's reason to it, and still holds the host actions to `shellOnly`.
- `flai test` passes on the changed paths.

## Notes

Drafted by planner-S-1071.
