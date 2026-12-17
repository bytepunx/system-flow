---
id: T-4204
type: task
nature: remediation
title: Close I-0500 with flai issue close, saying the guard now reads the assistant's permissions from the manifest with flai's baseline role file too
status: backlog
parent: S-0980
owner: alex
created: 2026-12-17T08:35:54Z
updated: 2026-12-17T08:35:54Z
transitions: []
stream: S-0980
tags: [cli]
touches: [design/issues/I-0500-flai-guard-refuses-the-assistant-s-shell-write-as-run-commands-off-while-the.md, design/issues/summary.md]
after: [T-4202]
---
# T-4204 Close I-0500 with flai issue close, saying the guard now reads the assistant's permissions from the manifest with flai's baseline role file too

## Work

Run `flai issue close I-0500 --reason "<reason>"` in the story's worktree. The reason should say three things:

- The cause: `flai guard` read `roles.<name>.permissions` from the manifest only for a project's own role file, and read them as off when the project had no `design/workflows/roles/assistant.md` and the role was held to flai's baseline file.
- The fix: the guard now reads them on both paths, so it agrees with the turn's note, and a refusal names the manifest it read.
- The test that reproduces it, by name.

It waits for T-4202, so that the issue closes once the fix and its documents are done.

## Done when

- I-0500's status is closed with that reason.
- `design/issues/summary.md` no longer lists it.
- `flai check --strict` is clean for the story.

## Notes

Drafted by planner-S-0980. The reason should name the test T-4197 added.
