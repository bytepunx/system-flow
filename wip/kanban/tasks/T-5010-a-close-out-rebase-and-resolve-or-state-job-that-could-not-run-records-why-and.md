---
id: T-5010
type: task
nature: improvement
title: A close-out, rebase and resolve, or state job that could not run records why and the actions its error carries, its thread carries them, and resolve.status serves them
status: backlog
parent: S-1157
owner: alex
created: 2027-01-02T11:15:10Z
updated: 2027-01-02T11:15:10Z
transitions: []
stream: S-1157
tags: [cli, go, tests]
touches: [flai/internal/closeout/closeout.go, flai/internal/closeout/closeout_test.go, flai/internal/serve/verifyjob.go, flai/internal/serve/verifyjob_test.go, flai/internal/serve/resolvejob.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/statejob.go, flai/internal/serve/statejob_test.go, flai/internal/hostapi/resolve_status.go, flai/internal/hostapi/resolve_status_test.go, design/system/flai-cli.md]
---
# T-5010 A close-out, rebase and resolve, or state job that could not run records why and the actions its error carries, its thread carries them, and resolve.status serves them

## Work

It waits for none. The other Go tasks wait for it, since they change the same package.

`containerCloseOut.image` returns the image refusal or the image job's error, and its callers turn it into text. `runJob` in `verifyjob.go` puts it in the log and the journal's detail. `runSuite` in `statejob.go` makes it a step's reason with `%v`. So the error's `Actions()` are lost.

- Add `Error` and `Actions` to `closeout.Job`, JSON `error,omitempty` and `actions,omitempty`: why the job could not run, in the error's words, and the operator's steps that error carries. Both are empty for a job that ran and failed.
- In `runJob`, set both from the body's error, with `carriedActions`, before `settle` runs, so that `settle` reads them.
- In `resolveJob.settle` and `stepText`, when the close-out could not run, give the thread the error's words, since today it names only the log. Put the actions on the thread before **Rebase and resolve**.
- In `runSuite`, keep the actions of an error that kept the suite from running on the state job. Record them on the job with the step's reason as `error`, and give them to `sendBackActions`, before **Rebase and resolve**.
- Both threads say they are for the story's agent, and that the operator does not fix it. When the thread carries an action of the error's, add one sentence that the operator's button, by its label, clears the cause.
- Serve the job's actions in `resolveStatus` through `serveActions`, as `servedRun` does for an agent's run, so that each has its `host_action` and `enabled`.

`verifyjob_container.go` needs no change: it wraps the error with `%w` already.

In `design/system/flai-cli.md`, say what the two fields hold where the close-out job's state and the state job's record are described. Leave the sentence that cites I-0530 to the later tasks.

## Done when

- A test reproduces the issue: a close-out of a story whose agent runs in a container, with the image missing and no image job, ends `failed` with `error` and **Make the image** (`images.ensure`) in `S-nnnn.job.json`. It fails on the code before the change.
- Tests cover the other refusals: the image job turned off for the project, and an image job that failed.
- A test shows a rebase and resolve whose close-out was refused so: its thread has the error's words and carries **Make the image**, then **Rebase and resolve**. Another shows the same for a state job's suite.
- Tests show that a job whose tier failed, one that passed, one that could not run for an error with no action, and one that was interrupted record no actions, and that their threads carry what they did before.
- A test reads a job file without the fields, as an older flai wrote it.
- A test shows `resolve.status` serving the action with `host_action` `agent`, enabled while it is on for the project and not while it is off.
- `flai test` passes on the changed paths, and `flai test --suite integration-changed` on the changed Go files.

## Notes
