---
id: T-4863
type: task
nature: remediation
title: The design and the operators guide say how a send back is quoted and what happens with no thread, and I-0614 is closed
status: backlog
parent: S-1130
owner: alex
created: 2026-12-31T23:49:20Z
updated: 2026-12-31T23:49:20Z
transitions: []
stream: S-1130
tags: [flai, docs]
touches: [design/system/flai-cli.md, docs/operators/index.md, design/issues/I-0614-a-rebase-and-resolve-job-that-sends-a-story-back-opens-no-thread-when-the-close.md, design/issues/summary.md]
after: [T-4862]
---
# T-4863 The design and the operators guide say how a send back is quoted and what happens with no thread, and I-0614 is closed

## Work

- In `design/system/flai-cli.md`, correct "Rebase and resolve (S-0804)", the state job's send-back, and "The first writer". Say that the findings are quoted in one block through `mdlint.Fenced`, and that `sendback.Thread` quotes the whole text when the lint refuses it. Say that a send back with no thread starts the agent from the job's record.
- In `docs/operators/index.md`, add a list item where the guide says what a send back does. It names the thread the operator gets on `system-flow.yaml`, the journal entry, that the agent starts anyway, and what is left for the operator to do.
- Close I-0614 with `flai issue close I-0614 --reason`, naming the tests that reproduce it.

It waits for T-4862, since it describes what that task built and links its ADR.

## Done when

- Each passage says what the code does, links the ADR T-4862 wrote, and names no story still to come.
- I-0614 is closed with a reason saying what fixed it, and `design/issues/summary.md` no longer lists it.
- `scripts/flai.sh check --strict` and the markdown lint pass on the changed files.

## Notes
