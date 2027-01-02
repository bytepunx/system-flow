---
id: T-5011
type: task
nature: improvement
title: A checks run whose check could not start records why and the actions its error carries, its thread and its job carry them, and checks.status serves them
status: backlog
parent: S-1157
owner: alex
created: 2027-01-02T11:15:35Z
updated: 2027-01-02T11:15:35Z
transitions: []
stream: S-1157
tags: [cli, go, tests]
touches: [flai/internal/checksstate/checksstate.go, flai/internal/checksstate/checksstate_test.go, flai/internal/serve/checks.go, flai/internal/serve/checks_test.go, flai/internal/serve/kluster.go, flai/internal/serve/kluster_test.go, flai/internal/serve/kluster_requests_test.go, flai/internal/kluster/request.go, flai/internal/hostapi/writes_host.go, flai/internal/hostapi/writes_test.go, flai/cmd/checks.go, flai/cmd/checks_test.go, design/system/flai-cli.md, docs/users/flai.md]
after: [T-5010]
---
# T-5011 A checks run whose check could not start records why and the actions its error carries, its thread and its job carry them, and checks.status serves them

## Work

It waits for T-5010, which changes the same package, `flai/internal/serve`, and the same design document.

`CheckContainer.Err` holds the image refusal or the image job's error, wrapped with `%w`. `Checks.RunAs` gets it back as `startErr`, writes it to the log, and drops it. The run's record then says only that the check did not start.

- Add `Error` and `Actions` to `checksstate.Run`, JSON `error,omitempty` and `actions,omitempty`: why a check could not start, and the operator's steps that error carries. `RunAs` sets both from `startErr`, with `carriedActions`.
- `flai checks status` and `flai checks run` print the error under the check that did not start.
- Serve the run's actions in `checks.status` through `serveActions`, so that each has its `host_action` and `enabled`. Today the method passes on what `flai checks status --json` prints, whose actions have neither.
- In `kluster.go`, a checks run that fails so opens the checks failure thread on a story in review. Give the thread the error's words and its actions, before **Run the checks** and **Deploy**. For a run the story's agent asked for, set `klusterEnd.actions` and its error, so that the job's state carries them. Bring the comment on `AskedJob.Actions` in `flai/internal/kluster/request.go` in line, since it says only a refused job has them.

In `design/system/flai-cli.md`, say what the two fields hold in a sentence of their own beside the sentence on `kluster.AskedJob.Actions`. In `docs/users/flai.md`, say under the table on checks in a container where the operator finds the button.

## Done when

- A test reproduces the issue: a checks run of a story whose agent runs in a container, with the image missing and no image job, ends `failed` with `error` and **Make the image** in the story's state file. It fails on the code before the change.
- Tests cover the other refusals: the image job turned off for the project, and an image job that failed while the run waited for it.
- Tests show the thread of a failed run in review carrying **Make the image** before its two buttons, and the job's state of a run the agent asked for carrying it.
- Tests show that a check that ran and failed, one cancelled, one that timed out, and one that could not start for an error with no action record no actions, and that a later run that passes leaves neither field behind.
- A test reads a state without the fields, as an older flai wrote it.
- A test shows `checks.status` serving the action with `host_action` `agent`, enabled while it is on for the project and not while it is off, and answering as before for a story with no run.
- `flai test` passes on the changed paths, and `flai test --suite integration-changed` on the changed Go files.

## Notes
