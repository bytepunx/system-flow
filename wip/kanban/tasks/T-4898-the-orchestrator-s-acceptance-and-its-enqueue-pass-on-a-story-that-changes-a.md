---
id: T-4898
type: task
nature: feature
title: The orchestrator's acceptance, and its enqueue, pass on a story that changes a protected path while the delegate's agreement stands, and the preview says who agreed
status: backlog
parent: S-1137
owner: alex
created: 2027-01-01T02:10:47Z
updated: 2027-01-01T02:10:56Z
transitions: []
stream: S-1137
tags: [cli]
touches: [flai/internal/preview/accept.go, flai/internal/preview/orchestrator.go, flai/internal/preview/accept_test.go, flai/cmd/accept.go, flai/cmd/accept_refusal.go, flai/cmd/accept_protected_test.go, flai/cmd/accept_queue_test.go, flai/cmd/accept_lane_test.go, flai/cmd/queue.go, flai/cmd/queue_test.go, flai/internal/mcpserver/queue.go, flai/internal/mcpserver/queue_test.go, flai/internal/hostapi/reads.go, flai/internal/hostapi/reads_test.go, docs/users/flai-reference.md]
after: [T-4897]
---
# T-4898 The orchestrator's acceptance, and its enqueue, pass on a story that changes a protected path while the delegate's agreement stands, and the preview says who agreed

## Work

Have each place that judges the orchestrator's acceptance ask whether an agreement stands. It waits for T-4897, whose commands its tests agree with, and which regenerates the same command reference.

- **The blocker.** `protected_paths` is not raised while the agreement stands. While none does, its words say why: nobody was asked, the delegate has not decided, or the agreement fell and over which file. With the delegate's host action and the class both on, they tell the orchestrator to ask on a thread. With either off they are today's words, and only the operator accepts.
- **The workflow file.** Its blocker stays as it is, whatever anyone agreed to (ADR-0301 §7). So does every other blocker, an open thread among them: the orchestrator resolves its request before it accepts.
- **At every gate.** The agreement is read again each time the story is judged: at the dry run, at `flai accept`, at the enqueue, and at the landing from the queue or the validating lane. A landing judges the commit that lands, which may be a rebased copy. One whose agreement fell there is refused for the story's own reason, as any such landing is.
- **The host's action.** The callers of the preview read whether the delegate's host action is on, as they read `kluster`'s, and pass it in: `flai accept`, `flai queue add`, `queue_add`, and the host API's `accept.preview`. One that cannot read it counts it as off and logs why.
- **Everyone else.** The operator accepts as before, with an agreement or without. An agent accepting under its own name stays refused, and so does the delegate.

**The preview** gains `agreement`: who agreed, when, on which thread, the commit read, and the files. While it stands, `operator_only` is left out, unless the workflow file is changed. Without one, and with the delegate and the class on, `operator_only` says that the orchestrator may accept once the delegate agreed. `flai accept --dry-run` prints the agreement.

**The record.** What the orchestrator's acceptance writes in the story's Notes names the agreement and its thread, for the operator to find later.

`accept_refusal.go` may need no change. Drop it with `flai touches` if so. Say the new rule in the help of `flai accept` and `flai queue add`, and regenerate the reference.

## Done when

- Tests accept such a story as the orchestrator after an agreement, enqueue one and land it from a batch, and land one from the validating lane.
- Tests refuse each of these, merging nothing: no agreement, an agreement that fell, the class turned off after the enqueue, the host action off, a story that changes the workflow file too, an acceptance by the delegate, and one by a story's agent.
- A test lands a story whose rebase left the protected files alone, and refuses one where main changed the same file.
- Failure cases are covered: a configuration, a thread, or a git that cannot be read. Each leaves the blocker in place and says why.
- Tests compare the words with the delegate off with those before this story, letter for letter.
- The host API's preview carries `agreement`, and the Notes of an accepted story name the thread.
- `flai test` passes on the paths.

## Notes
