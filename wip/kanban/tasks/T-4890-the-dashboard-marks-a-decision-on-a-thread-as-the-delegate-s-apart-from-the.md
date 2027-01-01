---
id: T-4890
type: task
nature: feature
title: The dashboard marks a decision on a thread as the delegate's, apart from the operator's own entries and from a recommendation
status: backlog
parent: S-1136
owner: alex
created: 2027-01-01T02:03:40Z
updated: 2027-01-01T02:03:40Z
transitions: []
stream: S-1136
tags: [dashboard]
touches: [flaiover/src/lib/components/Threads.svelte, flaiover/src/lib/components/Threads.svelte.test.ts, design/components/flaiover/src/lib/components/Threads.examples.json, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-4886]
---
# T-4890 The dashboard marks a decision on a thread as the delegate's, apart from the operator's own entries and from a recommendation

## Work

Show the operator, wherever a thread is drawn, that a decision was the delegate's. It waits for T-4886, from which each entry carries the decision as data.

flai reads the mark off the heading, as it does a recommendation's, so the page would draw a decision as a plain entry by `delegate`. Give it a badge beside the author, `decision`, as a recommendation has one, and keep it on the agents' side of the thread. The entry's own text holds the class, the choice, and the reason, and is drawn as it is.

Once a thread is decided it offers no **Confirm** button, since no recommendation is pending.

Add an example of a decided thread to the component's examples. Describe the badge in the dashboard's design, where the threads' view is, and in the guide to the dashboard.

The page of the decision ledger, with its line, its card, and its overrule, is a story of its own. Add none of it here.

## Done when

- Tests find the badge on a decision and on no other entry, an entry by `delegate` without the mark included, and no **Confirm** button on a decided thread.
- A test draws a decision with no source and one with a source, whose link is as on any entry.
- A page served by a flai older than this story, whose entries carry no decision, draws as before.
- `flai check` passes the component's examples.
- `flai test` passes on the paths.

## Notes
