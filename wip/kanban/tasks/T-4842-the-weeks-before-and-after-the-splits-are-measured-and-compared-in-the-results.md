---
id: T-4842
type: task
nature: experiment
title: The weeks before and after the splits are measured and compared in the results document
status: backlog
parent: S-1129
owner: agent
created: 2026-12-31T13:04:14Z
updated: 2026-12-31T13:04:14Z
transitions: []
stream: S-1129
tags: [cli]
touches: [design/experiments/S-1129-compare-tests-run-close-out-time-holds-and-send-backs-in-the-weeks-before-and-after-flai-s-code-was-divided-and-recommend-what-to-divide-next.md, design/experiments/README.md]
---
# T-4842 The weeks before and after the splits are measured and compared in the results document

## Work

Criteria 1 to 4. It waits for nothing in this story, but for the date: two whole ISO weeks must have passed since the last split landed. If they have not, block the story until the date they have.

Start from `design/experiments/template.md`. Take the weeks before the first split from the baseline in `code-domains.md`. Take the weeks after from `flai stats --json` (`closeouts`, `claims`, `rework`), the records under `.flai-cache/verify`, and `scripts/test-cost.sh --stories`. Give each command and its window.

Read holds and conflicts per in-progress limit. List what else changed: the suites a close-out runs, the host's load, the number of stories landed, and their size.

## Done when

- Each figure has its command, its window, and the number of stories behind it.
- A week with no data, or a figure under ten stories, is said to be too thin to judge.
- Each split's row in `code-domains.md` is judged against its target, and a row that is missing is named.
- `flai check --strict` and the markdown lint pass.

## Notes
