---
id: T-4981
type: task
nature: remediation
title: The assistant's chat draws the step kept to a shell under a turn that failed for it, and I-0581 is closed
status: backlog
parent: S-1149
owner: alex
created: 2027-01-02T10:39:12Z
updated: 2027-01-02T10:39:12Z
transitions: []
stream: S-1149
tags: [flaiover, tests, issues]
touches: [flaiover/src/lib/assistant.ts, flaiover/src/lib/components/AssistantChat.svelte, flaiover/src/lib/components/AssistantChat.svelte.test.ts, design/components/flaiover/src/lib/components/AssistantChat.examples.json, design/system/flaiover-dashboard.md, docs/users/flaiover.md, design/issues/I-0581-an-assistant-s-turn-or-a-start-flai-serve-makes-on-its-own-that-fails-for-a.md, design/issues/summary.md]
after: [T-4979, T-4980]
---
# T-4981 The assistant's chat draws the step kept to a shell under a turn that failed for it, and I-0581 is closed

## Work

It waits for T-4979, whose `shell` on a conversation's message it reads, and for T-4980, with which it shares the two documents and whose change must be in before the issue is closed.

- Add `shell` to `AssistantMessage` in `flaiover/src/lib/assistant.ts`, untrusted, read with `shellStepOf`.
- In `AssistantChat.svelte`, draw it with `ShellStep.svelte` under the words of a message by flai. Draw none on the operator's messages or the assistant's.
- Add an example of a turn that failed for a provider's key to `AssistantChat.examples.json`, whose props it changes.

In `design/system/flaiover-dashboard.md`, say it in an item of its own under "The Assistant page". In `docs/users/flaiover.md`, add it to **The chat** under "Assistant".

Then close the issue with `flai issue close I-0581 --reason "<what fixed it>"`, naming what a run and a message now record and the tests that hold it.

## Done when

- A component test shows, in a conversation whose last turn could not start for an unset key, flai's words, the reason, and **Why** linking the guide's section. It fails on the code before the fix.
- Tests cover the other cases: a failed turn with no `shell`, a `shell` with no guide, and one on a message by the operator or the assistant each draw no step.
- `flai check --strict` passes on the component's examples.
- I-0581 reads `status: closed` with the reason, and `design/issues/summary.md` no longer lists it.
- `flai test` passes on the changed paths.

## Notes
