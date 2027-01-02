---
id: T-4858
type: task
nature: experiment
title: The hypothesis, the windows, and the figures before the splits are committed before any week after them is read
status: backlog
parent: S-1129
owner: alex
created: 2026-12-31T15:17:31Z
updated: 2027-01-02T09:31:57Z
transitions: []
stream: S-1129
tags: [cli]
touches: [design/experiments/S-1129-compare-tests-run-close-out-time-holds-and-send-backs-in-the-weeks-before-and-after-flai-s-code-was-divided-and-recommend-what-to-divide-next.md]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 26
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 1
          output: 30
          cache_read: 166163
          cache_write: 3627
          cost: 0.2173
---
# T-4858 The hypothesis, the windows, and the figures before the splits are committed before any week after them is read

## Work

The part of criteria 1 to 3 that needs no week after the splits. It waits for nothing, so do it as soon as the story starts, before the story is blocked for the date.

Copy `design/experiments/template.md` to the results document and write:

- **Hypothesis and success measure.** Take the target of each split from the table in `code-domains.md`, and set one threshold for each of the epic's measures. Commit them before you read any figure of a week after the last split.
- **Windows.** Name the whole ISO weeks before the first split and the two after the last, by the dates those stories landed.
- **One rule for both sides.** The tests a close-out runs changed on 2026-12-30, and change again if S-1123, which selects by what imports a package, is built. So compare what the landed stories select by a replay with `scripts/test-cost.sh --stories`, under the same rules before and after: the changed packages alone, and those with their importers. Compare measured durations only between close-outs that ran under one rule, and name the days each rule held. Where no days on the two sides ran the same tests, give each side's medians with the tests they ran, and draw no conclusion from the difference.
- **The figures before.** Start from the baseline in `code-domains.md` and add the weeks up to the first split. Replay those stories on the tree as it was just before the first split, in a clone in a scratch folder, since their packages have since been divided. Read the close-outs from the reports in `.flai-cache/verify`, and the holds and the send-backs from `flai stats --json --since <n>d`.
- **What else changed.** List each change of the in-progress limit, with its time in UTC from the history of `wip/kanban/board.md`, and each change to what a close-out or the lane runs.

Then, if two whole weeks have not passed since the last split landed, block the story with `flai block --until` for the Monday after them, as `work-management.md` says.

## Done when

- The hypothesis, the success measure, and the windows are committed, and no figure of a week after the last split is in the document.
- Each figure before the splits has its command, its window, and the number of stories behind it. One that rests on under ten stories says so.
- A source that is missing or cannot be read is named, with the figure left out and not written as 0. So is a landed story whose package the replay cannot find.
- The days each rule and each in-progress limit held are listed.
- `flai check --strict` and the markdown lint pass.

## Notes

What planner-S-1129 read on 2026-12-31, to check:

- **The `go-test` tier has no figure for the weeks before 2026-12-30.** Each close-out recorded in December of a story that changes Go code skipped it until then, since the integration tier covered it. ADR-0411 landed at 2026-12-30T05:44Z. In the 34 hours after it, 70 runs of 23 stories had a median of 219 s for the tier and 298 s for the whole `flai verify`.
- **The in-progress limit**, in UTC, as the weeks are counted. Git shows the operator's local time, which is a day behind for the last one:

| From | Limit | Commit |
|------|-------|--------|
| 2026-12-09T17:05Z | 3 to 2 | `5a2f6fea4` |
| 2026-12-24T16:24Z | 2 to 4 | `ec43c4da6` |
| 2026-12-30T15:23Z | 4 to 2 | `42a1752b3` |
| 2026-12-31T05:38Z | 2 to 1 | `4fecd032c` |

- **The validating lane** came on 2026-12-19, and the whole suites moved into it on 2026-12-29 and 30. A story could not be sent back from the lane on a suite before that.
- **The weeks so far**, from `flai stats --json`:

| Week | Landed | Hours held on overlap | Sent back on a conflict | Sent back on a suite |
|------|--------|-----------------------|-------------------------|----------------------|
| 2026-W50 | 81 | 77 | 2 | 0 |
| 2026-W51 | 53 | 25 | 0 | 0 |
| 2026-W52 | 25 | 80 | 9 | 1 |
| 2026-W53, to 31 December | 60 | 162 | 2 | 8 |

- **The hours held are an upper bound.** The replay in `flai stats` uses today's touches and passes over the trial merge that may have let the story start.
- **A container has no serve journal**, so `closeouts` is absent from `flai stats` there. It would not do anyway, since its median counts every story, not those that change Go code. The reports `.flai-cache/verify/S-nnnn/<commit>.json` give the paths, the tiers, and their times. Leave out a tier whose state is `reused` or `skipped`.

Added by planner-E-0048 on 2027-01-02:

- **The first story of the epic to shorten tests is S-1240,** which divides nothing. Count the weeks before from its landing and not from the first split, and keep its saving apart from theirs.
- **The splits to judge are five:** S-1119, S-1121, S-1241, S-1122, and S-1128.
- **Set no threshold for the hours held and the conflicts that expects a gain.** S-1117 found that of 412 times a landed story changed a path another open story claims, 248 name no Go file. Report the figures all the same.
