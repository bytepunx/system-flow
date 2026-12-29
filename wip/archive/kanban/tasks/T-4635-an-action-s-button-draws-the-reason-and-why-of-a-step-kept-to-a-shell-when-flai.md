---
id: T-4635
type: task
nature: remediation
title: An action's button draws the reason and Why of a step kept to a shell when flai refuses it
status: done
parent: S-1071
owner: alex
created: 2026-12-29T21:14:06Z
updated: 2026-12-29T21:18:36Z
transitions:
  - to: ready
    at: 2026-12-29T21:14:17Z
    by: agent-S-1071
  - to: in-progress
    at: 2026-12-29T21:14:22Z
    by: agent-S-1071
  - to: done
    at: 2026-12-29T21:18:36Z
    by: agent-S-1071
stream: S-1071
tags: []
touches: [flaiover/src/lib/actions.ts, flaiover/src/lib/actions.test.ts, flaiover/src/lib/shellstep.ts, flaiover/src/lib/refusal.ts, flaiover/src/lib/refusal.test.ts, flaiover/src/lib/components/ActionButton.svelte, flaiover/src/lib/components/ActionButton.svelte.test.ts, flaiover/src/lib/components/ShellStep.svelte, flaiover/src/lib/components/Refusal.svelte, design/components/flaiover/src/lib/components/ShellStep.examples.json, design/system/flaiover-dashboard.md, docs/users/flaiover.md, design/issues/I-0562-a-refusal-written-in-go-carries-only-actions-so-a-step-kept-in-a-shell-cannot.md]
usage:
  source: log
  seconds: 254
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 171
      output: 4494
      cache_read: 1022272
      cache_write: 40463
      cost: 0.6187
---
# T-4635 An action's button draws the reason and Why of a step kept to a shell when flai refuses it

## Work

From the third review of the diff, at 1effb5c9d: `run` in `flaiover/src/lib/actions.ts` keeps a refused action's words and actions, and drops the `reason` and `guide` flai sends for a step kept to a shell. So **Restart the agent** under a waiting reason, or any other button that starts an agent, says neither why the key stays in a shell nor **Why**.

## Done when

- A refused action's button draws the reason and **Why** under its message, beside any actions, with tests in `actions.test.ts` and `ActionButton.svelte.test.ts`.
- The dashboard's design, the users guide, and I-0562's closing sentence say so.

## Notes

None.
