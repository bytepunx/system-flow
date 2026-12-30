---
id: T-4788
type: task
nature: remediation
title: The live-change tests start once the dashboard has taken up their flai
status: backlog
parent: S-1112
owner: alex
created: 2026-12-30T15:43:33Z
updated: 2026-12-30T15:43:33Z
transitions: []
stream: S-1112
tags: [dashboard, tests]
touches: [flaiover/src/lib/server/project-events.test.ts]
---
# T-4788 The live-change tests start once the dashboard has taken up their flai

## Work

`connect` in `project-events.test.ts` is written as the one in `projects.test.ts` is: it resolves 30 ms after it sends its proof, so on a loaded host a test can go on before the registry has taken the connection up.

- Make `connect` resolve only once the project's hub says it is connected, with `connectedWithin` from `./agent`, and reject with an error naming the project when that time passes first. Keep the time below vitest's 5 s limit.
- Leave `settle` and the tests' own checks as they are.
- Check that asking the registry for the hub before it is connected changes none of these tests, since some follow a project that has not connected yet.

It waits for no task: it changes another file than the `projects.test.ts` task, and the two share no code.

## Done when

- `connect` waits for the connection to be taken up, not for a fixed delay.
- With `AgentHub.prototype.adopt` delayed well past 30 ms, a test shows the project connected when `connect` resolves. It fails with the 30 ms wait.
- A flai the registry never takes up makes `connect` reject, naming the project, and a test covers it.
- `flai test` passes on the file.

## Notes
