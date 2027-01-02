---
id: T-5080
type: task
nature: remediation
title: The chat's notice of a failed turn is held to its log link by a test and described in the guides, and I-0537 is closed
status: backlog
parent: S-1176
owner: alex
created: 2027-01-02T12:45:09Z
updated: 2027-01-02T12:45:09Z
transitions: []
stream: S-1176
tags: [flaiover, tests, issues]
touches: [flaiover/src/lib/components/AssistantChat.svelte.test.ts, design/components/flaiover/src/lib/components/AssistantChat.examples.json, design/system/flaiover-dashboard.md, docs/users/flaiover.md, design/issues/I-0537-the-assistant-chat-s-failed-turn-notice-names-the-turn-s-log-as-a-host-path-the.md, design/issues/summary.md]
after: [T-5079]
---
# T-5080 The chat's notice of a failed turn is held to its log link by a test and described in the guides, and I-0537 is closed

## Work

It waits for T-5079, with which it shares the two documents and whose page must be in before the issue is closed.

The notice's words stay as they are. `flai assistant show` prints them in a shell too, and the conversations kept from before hold them. The chat's markdown draws the path as a link to the log page, but no test of the chat says so.

- Test in `AssistantChat.svelte.test.ts` that flai's notice, worded as `reply` in `flai/internal/assistant/assistant.go` words it, links its log to the log page with the project the tab views.
- Name the log in the failed turn of `AssistantChat.examples.json` as flai names one, `<key>-assistant-<conversation>-<start>.log`. The example's name today is of no form flai writes.
- In `design/system/flaiover-dashboard.md`, say in an item of its own under "The Assistant page" that the notice's log path links the log page, which shows the turn as entries. In `docs/users/flaiover.md`, say it in **The chat** under "Assistant".

Then close the issue with `flai issue close I-0537 --reason "<what fixed it>"`. The reason says that the chat linked the path already, that `log.read` refused it, and names the tests that hold the fix.

## Done when

- The chat's test finds the link, its path, and its project in the notice of a stopped turn and of a failed one. A notice that names no log, as of a turn that could not be started, has no link.
- `flai check --strict` passes on the component's examples.
- I-0537 reads `status: closed` with the reason, and `design/issues/summary.md` no longer lists it.
- `flai test` passes on the changed paths.

## Notes
