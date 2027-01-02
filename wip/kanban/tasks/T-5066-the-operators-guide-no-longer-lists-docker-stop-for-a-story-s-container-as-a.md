---
id: T-5066
type: task
nature: improvement
title: The operators guide no longer lists docker stop for a story's container as a shell step, and I-0532 is closed
status: backlog
parent: S-1172
owner: alex
created: 2027-01-02T12:26:21Z
updated: 2027-01-02T12:26:21Z
transitions: []
stream: S-1172
tags: [cli, dashboard]
touches: [docs/operators/index.md, docs/users/flai.md, design/system/flaiover-dashboard.md, design/issues/I-0532-a-container-flai-serve-could-not-stop-is-stopped-only-in-a-shell-with-docker.md, design/issues/summary.md]
after: [T-5064, T-5065]
---
# T-5066 The operators guide no longer lists docker stop for a story's container as a shell step, and I-0532 is closed

## Work

It waits for T-5064 and T-5065: the step leaves the list of shell steps only once flai serve takes it and the operator can see that it does. It changes `design/system/flaiover-dashboard.md` after T-5065 too.

- **`docs/operators/index.md`.**
  - Remove the row on stopping a story's container with `docker stop` from "What you still do in a shell".
  - In the item **Stop**, on stopping a story's agent, say what happens when the container does not stop: flai serve tries again every minute until it is gone, the activity page shows it meanwhile, and the journal records both the failure and the end.
  - In **Find or stop it**, under "Strategic agents in a container", say the same of the orchestrator's container.
- **`docs/users/flai.md`.** Say it in the section on the container harness, in a paragraph of its own.
- **`design/system/flaiover-dashboard.md`.** Row B128 of the inventory names this story in place of the gap, and says that flai serve takes the step, with the function's present line.
- **The issue.** Close I-0532 with `flai issue close I-0532 --reason`, saying what fixed it. flai writes `design/issues/summary.md` again.

The `docker stop` in `docs/operators/runbooks/agent-container.md` stays: it ends a container the operator started by hand with `scripts/agent-container.sh`.

## Done when

- [ ] The guide's row is gone, and the two tests that hold the list and the code together pass: the tiers `operator-text` and `no-host-commands`.
- [ ] The two guides and row B128 say what flai does now, and no document still sends the operator to a shell to stop a container flai serve started.
- [ ] I-0532 is closed with a reason that names the retry and the notice, and `flai check --strict` passes.

## Notes
