---
id: T-4898
type: task
nature: feature
title: The orchestrator's acceptance, and its enqueue, pass on a story that changes a protected path while the delegate's agreement stands, and the preview says who agreed
status: done
parent: S-1137
owner: alex
created: 2027-01-01T02:10:47Z
updated: 2027-01-01T17:42:23Z
transitions:
  - to: ready
    at: 2027-01-01T17:31:58Z
    by: agent-S-1137
  - to: in-progress
    at: 2027-01-01T17:31:58Z
    by: agent-S-1137
  - to: done
    at: 2027-01-01T17:42:23Z
    by: agent-S-1137
stream: S-1137
tags: [cli]
touches: [flai/internal/preview/accept.go, flai/internal/preview/orchestrator.go, flai/internal/preview/accept_test.go, flai/cmd/accept.go, flai/cmd/accept_delegate_settings_test.go, flai/cmd/queue.go, flai/internal/mcpserver/queue.go, flai/internal/mcpserver/queue_test.go, flai/internal/hostapi/reads.go, flai/internal/hostapi/reads_test.go, docs/users/flai-reference.md, flai/cmd/accept_agreement_test.go, flai/internal/agreement/agreement.go, flai/internal/decide/request.go, flai/internal/preview/operator_only.go, flai/internal/preview/operator_only_test.go, flai/internal/threads/decide_forms.go]
after: [T-4897, T-4949]
usage:
  source: log
  seconds: 625
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 18
      output: 15803
      cache_read: 3654165
      cache_write: 150815
      cost: 2.0967
---
# T-4898 The orchestrator's acceptance, and its enqueue, pass on a story that changes a protected path while the delegate's agreement stands, and the preview says who agreed

## Work

Have each place that judges the orchestrator's acceptance ask whether an agreement stands, and keep a story that changes the delegate's settings for the operator alone. It waits for T-4897, whose commands its tests agree with, and which regenerates the same command reference, and for T-4949, which finds the settings a branch changes.

- **The blocker.** `protected_paths` is not raised while the agreement stands. While none does, its words say why: nobody was asked, the delegate has not decided, or the agreement fell and over which file. With the delegate's host action and the class both on, they tell the orchestrator to ask on a thread. With either off they are today's words, and only the operator accepts. They are today's words too on a branch for which flai would refuse the request, so that the orchestrator is not told to ask in vain.
- **The workflow file.** Its blocker stays as it is, whatever anyone agreed to (ADR-0301 §7). So does every other blocker, an open thread among them: the orchestrator resolves its request before it accepts.
- **The delegate's settings.** A new blocker, `delegate_settings`, is raised for a story whose branch changes anything under `roles.delegate` in `system-flow.yaml`, and names the keys. Only the operator accepts such a story (ADR-0433 §7, decided on TH-1835).
  - It holds with an agreement or without, with the delegate and its class on or off, and whether or not the branch changes a protected path.
  - Everyone else is refused: the orchestrator at its acceptance, its enqueue, and the landing, and an agent that accepts under its own name.
  - The operator's own approval lands from the queue or the lane, as it does for a protected path. So the queue's rules on what it may batch do not change.
  - When the settings cannot be read, it stands for everyone but the operator and says why.
- **At every gate.** The agreement is read again each time the story is judged: at the dry run, at `flai accept`, at the enqueue, and at the landing from the queue or the validating lane. So are the delegate's settings. A landing judges the commit that lands, which may be a rebased copy. One whose agreement fell there is refused for the story's own reason, as any such landing is.
- **The host's action.** The callers of the preview read whether the delegate's host action is on, as they read `kluster`'s, and pass it in: `flai accept`, `flai queue add`, `queue_add`, and the host API's `accept.preview`. One that cannot read it counts it as off and logs why.
- **Everyone else.** The operator accepts as before, with an agreement or without. An agent accepting under its own name stays refused, and so does the delegate.

**The preview** gains two fields, and `flai accept --dry-run` prints both:

- `agreement`: who agreed, when, on which thread, the commit read, and the files.
- `delegate_settings`: the keys the branch changes. `operator_only` then names them.

While an agreement stands, `operator_only` is left out, unless the branch changes the workflow file or the delegate's settings. Without one, and with the delegate and the class on, `operator_only` says that the orchestrator may accept once the delegate agreed.

**The record.** What the orchestrator's acceptance writes in the story's Notes names the agreement and its thread, for the operator to find later.

`accept_refusal.go` may need no change. Drop it with `flai touches` if so. Say both rules in the help of `flai accept` and `flai queue add`, and regenerate the reference.

## Done when

- Tests accept such a story as the orchestrator after an agreement, enqueue one and land it from a batch, and land one from the validating lane.
- Tests refuse each of these, merging nothing: no agreement, an agreement that fell, the class turned off after the enqueue, the host action off, a story that changes the workflow file too, an acceptance by the delegate, and one by a story's agent.
- A test lands a story whose rebase left the protected files alone, and refuses one where main changed the same file.
- Tests refuse the orchestrator a story that changes a key under `roles.delegate`, and one that removes a key there, naming the key and merging nothing:
  - at the acceptance, at the enqueue, and at the landing from the queue and from the lane;
  - with the delegate on and with it off;
  - beside an agreement to a protected path that the same branch changes.
- A test refuses the first of them to an agent that accepts under its own name. Tests accept it as the operator, by hand, from the queue, and from the lane.
- A test has the orchestrator accept and enqueue a story that changes only other settings of `system-flow.yaml`, as before.
- Failure cases are covered: a configuration, a thread, a manifest on the branch, or a git that cannot be read. Each leaves the blocker in place and says why.
- Tests compare the words on a protected path with the delegate off with those before this story, letter for letter.
- The host API's preview carries `agreement` and `delegate_settings`, and the Notes of an accepted story name the thread.
- `flai test` passes on the paths.

## Notes
