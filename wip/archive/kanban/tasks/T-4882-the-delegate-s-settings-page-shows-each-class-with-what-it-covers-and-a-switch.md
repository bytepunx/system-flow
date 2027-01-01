---
id: T-4882
type: task
nature: feature
title: The delegate's settings page shows each class with what it covers and a switch, and says when the host action is off
status: done
parent: S-1135
owner: alex
created: 2027-01-01T01:54:46Z
updated: 2027-01-01T09:20:10Z
transitions:
  - to: ready
    at: 2027-01-01T08:50:06Z
    by: agent-S-1135
  - to: in-progress
    at: 2027-01-01T08:50:06Z
    by: agent-S-1135
  - to: done
    at: 2027-01-01T09:20:09Z
    by: agent-S-1135
stream: S-1135
tags: [dashboard, cli]
touches: [flaiover/src/lib/components/StrategicSettings.svelte, flaiover/src/lib/components/StrategicSettings.svelte.test.ts, flaiover/src/lib/components/RolePage.svelte.test.ts, "flaiover/src/routes/workflow/[role]/+page.svelte", flai/internal/hostapi/settings_roles_test.go, design/system/flaiover-dashboard.md, docs/users/flaiover.md, flai/internal/hostapi/settings_test.go, design/components/flaiover/src/lib/components/StrategicSettings.examples.json]
after: [T-4879]
usage:
  source: log
  seconds: 1803
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 3342
      output: 28945
      cache_read: 2279673
      cache_write: 226764
      cost: 2.5071
---
# T-4882 The delegate's settings page shows each class with what it covers and a switch, and says when the host action is off

## Work

Put the nine switches on the Settings tab of the delegate's page, `/workflow/delegate`. It waits for T-4879, from which `settings.get` lists the classes with their words.

The settings panel draws what flai lists, so the switches come from there. What is missing:

- **A heading in words** over the nine, in place of the bare `permissions`: that these are the kinds of decision the delegate makes for the operator, that each is on until they turn it off, and that the threads of one that is off stay with them. Other roles keep their heading.
- **Each class reads as a person would say it**, such as "Protected paths", with its key beside it and what it covers under it.
- **An unset class shows as on**, and turning one off and on again leaves the manifest as it was.
- **The host action.** While `delegate` is off for the project, the tab says so above the switches, with the notice the other pages use and its Turn on button, and says that the delegate decides nothing until then. The switches still work, so that the operator can choose before they turn it on.

Hold with a test in `hostapi` that `settings.get` lists the nine for the delegate, and for no other role.

Say in the dashboard's design and in its guide what the tab shows. Drop `roles.ts` and `RolePage.svelte` from the touches if they need no change.

## Done when

- Tests find the nine switches on, each with its words, turn one off and save it, and turn it on again, with the request each sends.
- Failure cases are covered: flai refuses the save and the switch keeps what was chosen with the reason under it; the `settings` host action is off and the switches are disabled, with the reason said; the `delegate` host action is off and the tab says so, and the notice goes once it is on; and an older flai that lists no classes shows no heading for them.
- A test shows that another role's settings tab is as before.
- `flai test` passes on the paths.

## Notes
