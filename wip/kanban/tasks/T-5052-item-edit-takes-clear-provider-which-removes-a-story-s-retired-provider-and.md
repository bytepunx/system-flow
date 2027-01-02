---
id: T-5052
type: task
nature: improvement
title: item.edit takes clear_provider, which removes a story's retired provider and nothing else
status: backlog
parent: S-1169
owner: alex
created: 2027-01-02T12:05:29Z
updated: 2027-01-02T12:05:29Z
transitions: []
stream: S-1169
tags: [cli]
touches: [flai/internal/hostapi/writes_items.go, flai/internal/hostapi/writes_test.go, design/system/flai-cli.md]
---
# T-5052 item.edit takes clear_provider, which removes a story's retired provider and nothing else

## Work

It waits for no task: the refusal's button, which the next task writes, calls what this one adds.

Give the host API's `item.edit` (`flai/internal/hostapi/writes_items.go`) a boolean, `clear_provider`. When it is true, the command built carries `--provider=`, which `flai edit` already takes as the removal of the story agent's provider. The rest of the agent stays as it is, where `item.edit`'s `agent` replaces the agent whole.

- **No hash when it is sent alone.** An action's params are written when a start is refused, and the operator may press its button hours later, after flai has changed the story's file. A hash kept in them would then make the button a conflict. Removing a key nothing reads overwrites nobody's words, so `{id, clear_provider: true}` needs none. With any other change beside it, `hash` is required as now, and a hash that is given is always checked.
- **Only a story.** An ID that is not a story's is refused with invalid params.
- **Not beside `agent`.** The two contradict each other, so a call that gives both is refused with invalid params.
- `clear_provider: false`, or a call without it, changes nothing of what `item.edit` does today. The check that refuses a call with nothing to change counts the arguments built, and the missing `--hash` must not upset it.

Keep the refusal of a provider that `agent` names: a provider is removed here and never set.

Say all of it in the `item.edit` item of `design/system/flai-cli.md`, in a sentence or a list item of its own.

## Done when

- [ ] `item.edit` with `{id, clear_provider: true}` builds `flai edit <id>` with `--provider=`, the owner as `--by`, `--autocommit`, and the trailer, and no `--hash`; with a hash it passes the hash on.
- [ ] A test in `flai/internal/hostapi/writes_test.go` runs it on a story whose agent names a provider: the key is gone, and the harness, model, config, and roles are unchanged. On a story whose agent names none, the call succeeds and changes nothing.
- [ ] Tests cover the refusals: an epic's or a task's ID, `clear_provider` beside `agent`, another change with no hash, a stale hash as a conflict, and `clear_provider: false` alone as nothing to change.
- [ ] `design/system/flai-cli.md` describes the key and when the hash may be left out.

## Notes
