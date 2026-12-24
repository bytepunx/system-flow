---
id: T-4390
type: task
nature: feature
title: The review page and the inbox draw a send-back's actions, and Rebase and resolve follows the job to its end there
status: done
parent: S-1032
owner: alex
created: 2026-12-23T03:52:04Z
updated: 2026-12-24T07:06:31Z
transitions:
  - to: ready
    at: 2026-12-24T06:51:46Z
    by: agent-S-1032
  - to: in-progress
    at: 2026-12-24T06:51:46Z
    by: agent-S-1032
  - to: done
    at: 2026-12-24T07:06:31Z
    by: agent-S-1032
stream: S-1032
tags: [dashboard]
touches: [flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/components/InboxView.svelte, flaiover/src/lib/components/Inbox.svelte.test.ts, flaiover/src/lib/server/inbox.ts, flaiover/src/lib/server/inbox.test.ts, design/components/flaiover/src/lib/components/InboxView.examples.json]
after: [T-4388]
usage:
  source: log
  seconds: 885
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 590
      output: 65031
      cache_read: 11317449
      cache_write: 317998
      cost: 5.4769
---
# T-4390 The review page and the inbox draw a send-back's actions, and Rebase and resolve follows the job to its end there

## Work

Criterion 5, review page and inbox. It waits for T-4388, whose `Actions.svelte` it uses.

- `lib/server/inbox.ts`: an inbox entry for a thread carries the newest entry's actions.
- `InboxView.svelte`: draw them with `Actions.svelte` beside the entry.
- `Review.svelte`: where the page shows the story's send-back or its blockers (the resolve button and job panel, about lines 1114–1212), draw the send-back thread's actions with `Actions.svelte`, and let **Rebase and resolve** follow the job through `resolve.status`. Keep the page's existing resolve panel working; replace its own button with the action where they duplicate.
- Update `InboxView.examples.json` if its props change.

## Done when

- Tests in `Review.svelte.test.ts`, `Inbox.svelte.test.ts`, and `inbox.test.ts` show **Rebase and resolve** for a sent-back story, and the button following `resolve.status` to passed and to failed.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
