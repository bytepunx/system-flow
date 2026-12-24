---
id: T-4387
type: task
nature: feature
title: lib/actions.ts follows each action by the status the ADR names, through the WebSocket where an event exists and by polling otherwise
status: backlog
parent: S-1032
owner: alex
created: 2026-12-23T03:51:40Z
updated: 2026-12-23T03:51:40Z
transitions: []
stream: S-1032
tags: [dashboard]
touches: [flaiover/src/lib/actions.ts, flaiover/src/lib/actions.test.ts]
---
# T-4387 lib/actions.ts follows each action by the status the ADR names, through the WebSocket where an event exists and by polling otherwise

## Work

Criterion 2. It waits for nothing in this story.

- The client type of an action, matching S-1031's Go type.
- A follower per kind the ADR names: `resolve.status` (as `Review.svelte` polls it, about lines 698–788), the ADR-0357 `kluster` and `checks` events (`lib/events.ts` `listen`/`follow`; `lib/indicators.ts`), the image job (as `routes/ops/images/+page.svelte` polls it), the agent dots, the upgrade watch (`lib/hostflai.svelte.ts`), the merge queue, the validating lane (`lib/review.ts`), and the run record. Each yields running, passed, or failed with its reason, and a link to the page where the run shows.
- A `run(action)` that posts to `/api/actions` and starts the follower.

## Done when

- Tests in `actions.test.ts` cover each follower kind's states and the link it gives, with `lib/events` and `lib/api` mocked.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
