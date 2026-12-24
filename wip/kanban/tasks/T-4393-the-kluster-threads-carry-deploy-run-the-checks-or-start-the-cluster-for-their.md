---
id: T-4393
type: task
nature: improvement
title: The kluster threads carry Deploy, Run the checks, or Start the cluster for their story
status: backlog
parent: S-1033
owner: alex
created: 2026-12-23T03:52:53Z
updated: 2026-12-23T03:52:53Z
transitions: []
stream: S-1033
tags: [cli]
touches: [flai/internal/serve/kluster.go, flai/internal/serve/kluster_test.go]
after: [T-4392]
---
# T-4393 The kluster threads carry Deploy, Run the checks, or Start the cluster for their story

## Work

Criteria 1 and 5. It waits for T-4392, whose constructors it uses.

- `healFor` (about line 1314), `deployFirst` (1330), `heldText` (1558), `klusterFailureText` (1934), `teardownFailureText` (1950), and `promoteFailureText` (1963) in `flai/internal/serve/kluster.go`: attach the action each text asks for, through `klusterPass.report` and `klusterPass.clear` (about lines 1867–1885), which open or reply with `threads.NewByFlai` and `OpenByFlai`.
- Rewrite the operator's words without the command; keep the command where the story's agent acts on it.

## Done when

- Tests in `kluster_test.go` find the right action on each thread.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
