---
id: T-4877
type: task
nature: feature
title: The delegate's page on the dashboard says what starts it and changes its agent, its wait, and its schedule
status: in-progress
parent: S-1134
owner: alex
created: 2027-01-01T01:49:30Z
updated: 2027-01-01T02:44:22Z
transitions:
  - to: ready
    at: 2027-01-01T02:44:21Z
    by: system-flow
  - to: in-progress
    at: 2027-01-01T02:44:22Z
    by: system-flow
stream: S-1134
tags: [dashboard]
touches: [flaiover/src/lib/roles.ts, flaiover/src/lib/roles.test.ts, flaiover/src/lib/settings.test.ts, flaiover/src/lib/agents.test.ts, flaiover/src/lib/components/RolePage.svelte.test.ts, flaiover/src/lib/components/StrategicSettings.svelte.test.ts, docs/users/flaiover.md]
after: [T-4874]
---
# T-4877 The delegate's page on the dashboard says what starts it and changes its agent, its wait, and its schedule

## Work

The role page at `/workflow/delegate`, its settings tab, and its line on the Agents page draw what flai answers, so the delegate appears there once flai reports it. It waits for T-4874, from which flai reports the role and its settings.

Change what the page would say wrongly. `triggerLine` in `roles.ts` tells the operator what the host action does while it is on: for the delegate, that `flai serve` starts it on threads that wait for them, and when its schedule comes round. Offer no Run button, since its file is not asked for by hand.

Hold the rest with tests: the settings tab shows `roles.delegate.agent`, `after`, and `schedule`, each with its meaning and its default, and saves a changed one as `settings.manifest` takes it.

Say in the dashboard's guide where the delegate's page is, how the operator turns it on, and how they give it a model of its own.

## Done when

- Tests find the delegate's page with its trigger line and no Run button, and its settings tab with the three settings, a harness and model changed and saved.
- Failure cases are covered: flai refuses a value and the field keeps what was typed with the reason under it; the `settings` host action is off and the inputs are disabled; the `delegate` host action is off and the page says so; and an older flai that reports no delegate shows no page for it.
- `flai test` passes on the paths.

## Notes
