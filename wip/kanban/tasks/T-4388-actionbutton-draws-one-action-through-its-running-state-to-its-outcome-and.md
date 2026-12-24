---
id: T-4388
type: task
nature: feature
title: ActionButton draws one action through its running state to its outcome, and Actions draws a list behind the host action gate with Turn on
status: backlog
parent: S-1032
owner: alex
created: 2026-12-23T03:51:50Z
updated: 2026-12-23T03:51:50Z
transitions: []
stream: S-1032
tags: [dashboard]
touches: [flaiover/src/lib/components/ActionButton.svelte, flaiover/src/lib/components/ActionButton.svelte.test.ts, flaiover/src/lib/components/Actions.svelte, flaiover/src/lib/components/Actions.svelte.test.ts, design/components/flaiover/src/lib/components/ActionButton.examples.json, design/components/flaiover/src/lib/components/Actions.examples.json]
after: [T-4386, T-4387]
---
# T-4388 ActionButton draws one action through its running state to its outcome, and Actions draws a list behind the host action gate with Turn on

## Work

Criteria 3 and 4. It waits for T-4386, whose route the button posts to, and T-4387, whose followers it shows.

- `ActionButton.svelte`: the label; after the click, a running state with the follower's link; then the outcome, passed or failed with the reason. A click while it runs starts nothing.
- `Actions.svelte`: a list of actions. It reads the project's host actions as `lib/storyagents.ts` (`settingsAction()`) and `lib/settings.ts` (`allowed()`) do. It draws a button only while the host action its method needs is on. Otherwise it names the host action that is off, with **Turn on** through `settings.action` while `settings` is on, and the operators guide's reason while it is not. The three host actions the operators guide keeps in a shell (`settings`, `auto-approve`, `auto-upgrade`) never get **Turn on**.
- Write an examples file for each component, as `design/components/README.md` says.

## Done when

- Component tests cover idle, running, passed, failed, a second click, an action whose host action is off with `settings` on and with it off, and a shell-only host action.
- `flai check --strict` reports no `components.examples` finding for the two files.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
