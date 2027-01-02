---
id: T-5015
type: task
nature: remediation
title: A state job's skipped cluster step records the operator's steps its reason names, and resolve.status serves them
status: backlog
parent: S-1158
owner: alex
created: 2027-01-02T11:19:24Z
updated: 2027-01-02T11:19:24Z
transitions: []
stream: S-1158
tags: [cli, go, tests]
touches: [flai/internal/closeout/closeout.go, flai/internal/closeout/closeout_test.go, flai/internal/serve/kluster.go, flai/internal/serve/kluster_test.go, flai/internal/serve/statejob.go, flai/internal/serve/statejob_test.go, flai/internal/hostapi/resolve_status.go, flai/internal/hostapi/resolve_status_test.go, design/system/flai-cli.md]
---
# T-5015 A state job's skipped cluster step records the operator's steps its reason names, and resolve.status serves them

## Work

It waits for none, and can run beside the task on the checks refusal, since the two share no file.

`klusterSkipped` in `flai/internal/serve/kluster.go` gives why the kluster pass runs nothing of a step, and the actions that reason names: **Turn on kluster** or **Turn on checks**. `klusterSkip` drops the actions, and `statejob.go` calls only `klusterSkip`, in `klusterSteps` and in `klusterSaid`. So the step's record holds the words alone.

- Add `Actions` to `closeout.StateStep`, JSON `actions,omitempty`: the operator's steps a skipped step's `Reason` names, empty for any other step.
- In `klusterSteps`, call `klusterSkipped` and keep its actions on the step. A checks step skipped because the deploy is skipped before it carries none, since the deploy step above it has them.
- In `klusterSaid`, which skips a step when a host action goes off while the job waits, pass the actions on through `awaitKluster` to the step.
- Remove `klusterSkip` once nothing calls it, and bring the comments and the test that name it in line.
- In `resolveStatus`, serve each step's actions through `serveActions`, so that each has its `host_action` and `enabled`. The rest of `state_steps` stays as the job records it.

Put nothing on a thread. A skipped step sends nothing back and opens no thread, and a send-back's thread is about the step that failed, whose words do not name the cluster.

In `design/system/flai-cli.md`, say that a step holds `actions` where the state job's record is described, and replace the sentence under **Actions a message carries** that says no caller passes `klusterSkipped`'s actions on.

## Done when

- A test reproduces the issue: a state job that enters a state with a suite and the cluster's steps, with the `kluster` host action off, records **Turn on kluster** on its skipped deploy step in `S-nnnn.state.json`, and none on its checks step. It fails on the code before the change.
- Tests show **Turn on checks** on the checks step while `checks` is off, and on a deploy step that ends skipped because `kluster` went off while the job waited, **Turn on kluster**.
- Tests show no actions for the other reasons: no `kluster:` block, no deploy command, no agent namespace, no checks named, a step skipped because an earlier one failed, and one skipped because the branch moved.
- A job that skips a step still passes, sends nothing back, and opens no thread.
- A test reads a job file whose steps have no `actions`, as an older flai wrote it.
- A test shows `resolve.status` serving the action with `host_action` `settings`, enabled while `settings` is on for the project and not while it is off, and a step with no actions served without the key.
- `flai test` passes on the changed paths, and `flai test --suite integration-changed` on the changed Go files.

## Notes
