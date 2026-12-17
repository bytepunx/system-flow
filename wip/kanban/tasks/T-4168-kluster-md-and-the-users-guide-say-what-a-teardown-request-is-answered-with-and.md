---
id: T-4168
type: task
nature: remediation
title: kluster.md and the users guide say what a teardown request is answered with and that a look queues no checks behind its own deploy
status: backlog
parent: S-0993
owner: alex
created: 2026-12-17T08:31:21Z
updated: 2026-12-17T08:31:21Z
transitions: []
stream: S-0993
tags: [docs, kluster]
touches: [design/system/kluster.md, docs/users/flai.md]
after: [T-4160, T-4163]
---
# T-4168 kluster.md and the users guide say what a teardown request is answered with and that a look queues no checks behind its own deploy

## Work

Write the rules T-4160 and T-4163 built into the living design and the users guide, in the present tense, as `documentation.md` asks. It waits for both because it describes what they built, and their tests may settle details such as whether an agent's request replaces a waiting look job of any kind.

- `design/system/kluster.md` § "Deploys a story's agent asks for (ADR-0292)" › "The requests (S-0660, S-0661)", the **One job per story** bullet: a teardown request is answered with a job of its story only when that job runs or is a waiting teardown; a request from the story's agent for a story in progress takes the place of a waiting job no agent asked for. Bump `updated`.
- `design/system/kluster.md` § "Waiting and failures (S-0660)", **Refused after it was queued**: a look's job refused because its story left the state is logged. Wherever the section on review looks describes the checks after a deploy, say a look queues no checks job while a deploy of the story at the same head runs or waits.
- `docs/users/flai.md`, the "A story's agent deploys its story before review" section: the "The answer at once" and "One job per story" bullets say the same for a teardown.

Decide whether the change to ADR-0292 §1's "one job per story" needs an ADR of its own. If it does, write it with `flai adr new` and link it from these sections; flai task done widens the touches.

## Done when

- Both documents say what a teardown request is answered with, and that a look queues no checks job while the story's deploy at that head runs or waits.
- `flai test design/system/kluster.md docs/users/flai.md` passes.

## Notes
