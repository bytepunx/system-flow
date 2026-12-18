---
id: T-4265
type: task
nature: improvement
title: The golden prompts are recorded again, and their diff shows only the rules the table moved
status: backlog
parent: S-1006
owner: alex
created: 2026-12-17T21:14:42Z
updated: 2026-12-17T21:14:42Z
transitions: []
stream: S-1006
tags: [cli]
touches: [flai/internal/harness/prompt_golden_test.go]
after: [T-4264]
---
# T-4265 The golden prompts are recorded again, and their diff shows only the rules the table moved

## Work

Record the golden prompts of S-0998 again with the test's `-update` flag, and review the diff of the files under `flai/internal/harness/testdata/`: every change is a rule the table moved. Write the review in the task's Notes. Waits for T-4264, whose changes to the baseline the prompts take.

## Done when

- The golden test passes, and the review names no change outside the table.

## Notes
