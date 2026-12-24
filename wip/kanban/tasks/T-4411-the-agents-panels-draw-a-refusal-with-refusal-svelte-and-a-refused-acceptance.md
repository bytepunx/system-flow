---
id: T-4411
type: task
nature: improvement
title: The agents panels draw a refusal with Refusal.svelte, and a refused acceptance shows Accept again, Upgrade flai, or Reload
status: backlog
parent: S-1036
owner: alex
created: 2026-12-23T03:55:42Z
updated: 2026-12-23T03:55:42Z
transitions: []
stream: S-1036
tags: [dashboard]
touches: [flaiover/src/lib/components/AgentsPanel.svelte, flaiover/src/lib/components/AgentsPanel.svelte.test.ts, flaiover/src/lib/components/StoryAgentsPage.svelte, flaiover/src/lib/components/StoryAgentsPage.svelte.test.ts, flaiover/src/lib/components/AcceptFindings.svelte, flaiover/src/lib/components/AcceptFindings.svelte.test.ts, "flaiover/src/routes/api/items/[id]/accept/+server.ts", "flaiover/src/routes/api/items/[id]/accept/accept.test.ts"]
after: [T-4408]
---
# T-4411 The agents panels draw a refusal with Refusal.svelte, and a refused acceptance shows Accept again, Upgrade flai, or Reload

## Work

Criteria 2 and 3. It waits for T-4408, whose component it draws.

- `AgentsPanel.svelte` (about lines 282–283) and `StoryAgentsPage.svelte` (318, 406): `Refusal.svelte` in place of the `enable` text. `StoryAgentsPage.svelte`'s `flai serve agent set` and `flai manifest set` notices (about lines 58–61) are left to S-1030's place for them.
- `routes/api/items/[id]/accept/+server.ts`: pass the refusal's actions on in the NDJSON stream. Replace "reload the board, or run `flai board` there" (about line 53) with a **Reload** action the page draws.
- `AcceptFindings.svelte`: draw a refused acceptance's actions with `Refusal.svelte`.

## Done when

- Tests find **Accept again** for a fixable refusal, **Upgrade flai** for a version refusal, and **Reload** in place of `flai board`.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
