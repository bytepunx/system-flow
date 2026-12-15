---
id: D-0757
title: "A check scoped to a story takes only a thread anchored on the story or its tasks by item as inside it, so a threads.archived on the story's narrative or on a system-flow.yaml thread whose story field names it counts as outside; left so on purpose"
kind: decision
sources: [S-0965]
topics: [threads, flai, cli, go, code]
paths: [flai/internal/check/scope.go, flai/internal/threads/finished.go, design/adrs/0377-a-thread-flai-moves-to-system-flow-yaml-names-its-story-a-thread-on-a-story-s.md]
date: 2026-12-14
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0757 A check scoped to a story takes only a thread anchored on the story or its tasks by item as inside it, so a threads.archived on the story's narrative or on a system-flow.yaml thread whose story field names it counts as outside; left so on purpose

S-0965 ([ADR-0377](../adrs/0377-a-thread-flai-moves-to-system-flow-yaml-names-its-story-a-thread-on-a-story-s.md)) made a thread on a story's narrative, and a thread flai moves to `system-flow.yaml` with a `story` field, count as on that story for the inbox, the narrative mirror, every resolve, and `flai check`'s `threads.archived`.

It did not change `ScopeToStory` in `flai/internal/check/scope.go`. Its agent recorded in the narrative's Decisions:

> Left scope.go alone: a scoped check takes only Anchor.Item threads as inside the story, so a threads.archived on the story's own narrative or story-field thread counts as outside. Harmless, since such a story is open while it is worked.

So a close-out's `flai check --story S-nnnn` leaves out those two kinds of thread as outside the story ([ADR-0137](../adrs/0137-a-close-out-records-no-threads-archived-and-a-check-scoped-to-a-story-leaves.md)), and the finding cannot arise anyway while the story is open. A later story need not widen the scope's `inside` test for them unless a scoped check runs on a finished story.

Source: S-0965's narrative, `wip/archive/agents/S-0965.md` § Decisions.
