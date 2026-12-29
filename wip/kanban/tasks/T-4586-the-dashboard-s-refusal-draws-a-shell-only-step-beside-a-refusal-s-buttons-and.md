---
id: T-4586
type: task
nature: remediation
title: The dashboard's Refusal draws a shell-only step beside a refusal's buttons, and only for a refusal that names the guide
status: done
parent: S-1071
owner: alex
created: 2026-12-28T23:39:22Z
updated: 2026-12-29T10:31:38Z
transitions:
  - to: ready
    at: 2026-12-29T10:17:10Z
    by: agent-S-1071
  - to: in-progress
    at: 2026-12-29T10:17:10Z
    by: agent-S-1071
  - to: done
    at: 2026-12-29T10:31:38Z
    by: agent-S-1071
stream: S-1071
tags: [dashboard]
touches: [flaiover/src/lib/refusal.ts, flaiover/src/lib/refusal.test.ts, flaiover/src/lib/components/Refusal.svelte, flaiover/src/lib/components/Refusal.svelte.test.ts, design/components/flaiover/src/lib/components/Refusal.examples.json]
usage:
  source: log
  seconds: 868
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-6
      input: 139
      output: 2344
      cache_read: 481176
      cache_write: 30543
      cost: 0.388
---
# T-4586 The dashboard's Refusal draws a shell-only step beside a refusal's buttons, and only for a refusal that names the guide

## Work

`Refusal.svelte` reads `reason` and `guide` already, but it was written for a host action that is off. Three things keep it from showing the refusals this story changes:

- `refusalCase` answers `actions` as soon as there is one, so the reason and **Why** are dropped. `startAllowed`'s refusal carries both: **Deny the protected paths** as a button, and `auto-approve`'s reason. Draw the shell-only step under the buttons.
- With no host action named, the component says "It is turned on only in a shell on the host", which is wrong of a key. For a refusal with a guide and no `action`, say that the step stays in a shell on the host. Keep today's words for a host action.
- `refusalCase` answers `shell-only` for a `reason` alone. A refusal of flai's own, such as an acceptance's, has a `reason` too, its own words, which would then read as the guide's. Answer `shell-only` for a `guide`, or for a host action in `shellOnly`. flai has sent the two together since S-1035, so no refusal loses its line.

`AcceptFindings.svelte` and `Review.svelte` read `refusalCase` too: check that both still draw what they drew for a refusal with actions, and leave the files alone unless a test shows otherwise.

It reads only the keys `reason` and `guide`, which flai sends today for a host action that is off, so it waits for no other task.

## Done when

- `refusal.test.ts` covers a refusal with actions and a guide, one with a guide and no action, and one with a `reason` alone, which is `plain`.
- `Refusal.svelte.test.ts` finds the button, the reason, and **Why** together for the first. For the second it finds the reason and **Why**, and no words about a host action being turned on. The existing tests of a host action turned on only in a shell pass unchanged.
- `Refusal.examples.json` has an example of each of the first two.
- `flai test` passes on the changed paths.

## Notes

Drafted by planner-S-1071.
