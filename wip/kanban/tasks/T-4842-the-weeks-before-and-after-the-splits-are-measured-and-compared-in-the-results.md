---
id: T-4842
type: task
nature: experiment
title: The weeks before and after the splits are measured and compared in the results document
status: backlog
parent: S-1129
owner: agent
created: 2026-12-31T13:04:14Z
updated: 2027-01-02T09:31:58Z
transitions: []
stream: S-1129
tags: [cli]
touches: [design/experiments/S-1129-compare-tests-run-close-out-time-holds-and-send-backs-in-the-weeks-before-and-after-flai-s-code-was-divided-and-recommend-what-to-divide-next.md]
after: [T-4858]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 27
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 2
          output: 30
          cache_read: 166163
          cache_write: 3628
          cost: 0.2173
---
# T-4842 The weeks before and after the splits are measured and compared in the results document

## Work

Criteria 1 to 4. It waits for T-4858, which writes what the weeks after are compared with, and for the date: two whole ISO weeks must have passed since the last split landed. If they have not, block the story until the date they have.

Add the weeks after to the document T-4858 started. Take the weeks after from `flai stats --json` (`claims`, `rework`), the records under `.flai-cache/verify`, and `scripts/test-cost.sh --stories`. Give each command and its window.

Read holds and conflicts per in-progress limit. List what else changed: the suites a close-out runs, the host's load, the number of stories landed, and their size.

## Done when

- Each figure has its command, its window, and the number of stories behind it.
- A week with no data, or a figure under ten stories, is said to be too thin to judge.
- Each split's row in `code-domains.md` is judged against its target, and a row that is missing is named.
- `flai check --strict` and the markdown lint pass.

## Notes

Added by planner-S-1129 on 2026-12-31:

- **The same commands and rules.** T-4858 names the commands and the rule both sides are compared under. Use them for the weeks after too.
- **Read the close-outs from the reports**, not from `closeouts` in `flai stats`. T-4858's Notes say why, and which tiers to leave out.
- **A longer window.** `flai stats` reads 30 days by default. Give `--since` enough days to reach the first week before the splits.
- **Selection by importers, if S-1123 was built, hides a gain.** The close-out then runs the tests of the importers too, up to a time limit, so its `go-test` tier need not get shorter when a package does. The replay under one rule shows the gain. Give both, and draw no conclusion from durations that ran different tests.
- **At an in-progress limit of 1**, a held story also waits for the lane. So its held hours need not have delayed it. Say so where the limit was 1.
- **The slow tests that S-1240 made quick** are no saving of a split: six of `serve`, about 40 s, and those of `cmd`, `components`, and `guard`. Its figures are in `code-domains.md`.
