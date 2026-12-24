---
id: T-4388
type: task
nature: feature
title: ActionButton draws one action through its running state to its outcome, and Actions draws a list behind the host action gate with Turn on
status: done
parent: S-1032
owner: alex
created: 2026-12-23T03:51:50Z
updated: 2026-12-24T06:51:17Z
transitions:
  - to: ready
    at: 2026-12-24T06:46:09Z
    by: agent-S-1032
  - to: in-progress
    at: 2026-12-24T06:46:09Z
    by: agent-S-1032
  - to: done
    at: 2026-12-24T06:51:17Z
    by: agent-S-1032
stream: S-1032
tags: [dashboard]
touches: [flaiover/src/lib/components/ActionButton.svelte, flaiover/src/lib/components/ActionButton.svelte.test.ts, flaiover/src/lib/components/Actions.svelte, flaiover/src/lib/components/Actions.svelte.test.ts, design/components/flaiover/src/lib/components/ActionButton.examples.json, design/components/flaiover/src/lib/components/Actions.examples.json]
after: [T-4386, T-4387]
usage:
  source: log
  seconds: 308
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 202
      output: 22266
      cache_read: 3874999
      cache_write: 108880
      cost: 1.8752
---
# T-4388 ActionButton draws one action through its running state to its outcome, and Actions draws a list behind the host action gate with Turn on

## Work

Criteria 3 and 4. It waits for T-4386, whose route the button posts to, and T-4387, whose followers it shows.

- `ActionButton.svelte`: the label; after the click (and the action's `confirm` question, when it has one), a running state with the follower's link; then the outcome, passed or failed with the reason and the refusal's own actions. A click while it runs starts nothing.
- `Actions.svelte`: a list of actions. It draws a button only while the action's `enabled` is true (the host API serves `host_action` and `enabled` with each action, ADR-0402 § 1). Otherwise it names the host action that is off, with **Turn on** through `settings.action` (an action of kind `answer`) while `settings` is on for the project, as `lib/storyagents.ts` (`settingsAction()`) reads it, and, while it is not, says `settings` is turned on in a shell with `flai serve enable settings` and links the reason (`docs/operators/index.md#what-you-still-do-in-a-shell`, ADR-0039). ADR-0402 § 4's shell-only host actions, `settings`, `auto-approve`, `auto-upgrade`, and `auto-publish`, never get **Turn on**.
- Write an examples file for each component, as `design/components/README.md` says.

## Done when

- Component tests cover idle, running, passed, failed, a second click, an action whose host action is off with `settings` on and with it off, and a shell-only host action.
- `flai check --strict` reports no `components.examples` finding for the two files.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043. agent-S-1032 corrected the shell-only list to ADR-0402 § 4's four and used the served `enabled`.
