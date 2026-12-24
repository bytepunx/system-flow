---
id: T-4414
type: task
nature: improvement
title: The review page, the merge queue, the publish banner, and the agent pages draw HostActionNotice in place of flai serve enable
status: backlog
parent: S-1037
owner: alex
created: 2026-12-23T03:56:23Z
updated: 2026-12-23T03:56:23Z
transitions: []
stream: S-1037
tags: [dashboard]
touches: [flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/components/MergeQueue.svelte, flaiover/src/lib/components/MergeQueue.svelte.test.ts, flaiover/src/lib/components/PublishBanner.svelte, flaiover/src/lib/components/PublishBanner.svelte.test.ts, flaiover/src/lib/components/AgentPage.svelte, flaiover/src/lib/components/AgentPage.svelte.test.ts, flaiover/src/lib/components/PlannerPanel.svelte, flaiover/src/lib/components/PlannerPanel.svelte.test.ts, flaiover/src/lib/storyagents.ts, flaiover/src/lib/storyagents.test.ts]
after: [T-4413]
---
# T-4414 The review page, the merge queue, the publish banner, and the agent pages draw HostActionNotice in place of flai serve enable

## Work

Criterion 2, the board's and agents' pages. It waits for T-4413, whose component it draws.

- `Review.svelte` (about lines 1737–1738, the checks host action), `MergeQueue.svelte` (412–413), `PublishBanner.svelte` (155–156): `HostActionNotice.svelte` in place of the command.
- `AgentPage.svelte`'s exported `enableCommand` snippet (about lines 192–194) and `PlannerPanel.svelte`, which imports it: replace the snippet with the component, and remove the snippet.
- `lib/storyagents.ts` (about lines 46 and 91): return the host action, not the command, and let its callers draw the component.
- `Review.svelte`'s `flai release --pending` text (about lines 1595 and 1875) is left to S-1030's place for it.

## Done when

- Each component's test finds **Turn on** and no `flai serve enable` text.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
