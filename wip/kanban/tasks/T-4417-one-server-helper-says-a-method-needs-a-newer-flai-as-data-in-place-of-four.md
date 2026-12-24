---
id: T-4417
type: task
nature: improvement
title: One server helper says a method needs a newer flai as data, in place of four copies of the upgrade text
status: backlog
parent: S-1038
owner: alex
created: 2026-12-23T03:57:12Z
updated: 2026-12-23T03:57:12Z
transitions: []
stream: S-1038
tags: [dashboard]
touches: [flaiover/src/lib/server/upgrade.ts, flaiover/src/lib/server/upgrade.test.ts, flaiover/src/lib/server/repo.ts, flaiover/src/lib/server/repo.test.ts, flaiover/src/lib/server/images.ts, flaiover/src/lib/server/tests.ts, flaiover/src/lib/server/logs.ts]
---
# T-4417 One server helper says a method needs a newer flai as data, in place of four copies of the upgrade text

## Work

Criterion 1, the helper. It waits for nothing in this story.

- Write `lib/server/upgrade.ts`: given what the page asked for and the method missing, return a refusal whose data says it needs a newer flai, with what and the version where known, and an **Upgrade flai** action in S-1030's shape.
- Use it in `upgraded()` (`lib/server/repo.ts`, about lines 1835–1846), `lib/server/images.ts` (12–23), `lib/server/tests.ts` (13–23), and `lib/server/logs.ts` (21), and remove their copies.

## Done when

- Tests in `upgrade.test.ts` and `repo.test.ts` cover the refusal's data.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
