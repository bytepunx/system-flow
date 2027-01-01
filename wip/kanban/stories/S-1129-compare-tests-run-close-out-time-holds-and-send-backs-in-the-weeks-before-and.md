---
id: S-1129
type: story
nature: experiment
title: Compare tests run, close-out time, holds, and send-backs in the weeks before and after flai's code was divided, and recommend what to divide next
status: backlog
parent: E-0048
owner: agent
created: 2026-12-31T13:04:00Z
updated: 2027-01-01T03:20:53Z
transitions: []
tags: [cli]
topics: [testing, architecture, metrics]
touches: [design/experiments/S-1129-compare-tests-run-close-out-time-holds-and-send-backs-in-the-weeks-before-and-after-flai-s-code-was-divided-and-recommend-what-to-divide-next.md, design/experiments/README.md, design/system/code-domains.md]
after: [S-1120, S-1123, S-1124, S-1125, S-1128]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 422
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 52
          output: 37333
          cache_read: 7381821
          cache_write: 349969
          cost: 5.023
    - kind: orchestrator
      seconds: 224
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 44
          output: 319
          cache_read: 2111093
          cache_write: 320561
          cost: 3.1116
draft: true
forecast:
  duration: 1h30m
  delivery: 2027-01-03T16:51:00Z
  basis: "Its own forecast of 1h30m; 38th in the pull order with an in-progress limit of 2, behind S-1134, S-1014, S-1135, S-1137, S-1136, S-1138, S-1139, S-1140, S-1141, S-1142, S-1143, S-0241, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1111, S-1114, S-1115, S-1116, S-1118, S-1119, S-1120, S-1121, S-1122, S-1123, S-1124, S-1125, S-1126, S-1127 and S-1128."
  by: flai
  at: 2027-01-01T03:20:53Z
---
# S-1129 Compare tests run, close-out time, holds, and send-backs in the weeks before and after flai's code was divided, and recommend what to divide next

## Goal

The operator can see whether dividing flai's code by domain made stories quicker, in figures that compare weeks before the first split with weeks after the last. They have a recommendation on what to divide next, or to stop.

## Acceptance criteria

- [ ] A results document under `design/experiments/` compares at least two whole weeks before the first split with two after the last. It gives, for stories that change Go code, the packages and test time a close-out selected, the close-out's median duration, and that of its `go-test` tier. Where close-outs ran other tests on one side, as they did until 2026-12-30, it compares what the landed stories select under one rule on both sides, and durations only between days that ran the same tests. Where no days on the two sides ran the same tests, it gives each side's medians with the tests they ran, and draws no conclusion from the difference.
- [ ] It compares the hours ready stories were held on overlapping touches, and the stories sent back on a conflict or on a suite, each per story landed, with the in-progress limit of each week beside them.
- [ ] It says what else changed in those weeks and could explain a difference, and which figures are too few to judge.
- [ ] It says for each split whether it moved the target it named, from the table in `code-domains.md`.
- [ ] It recommends, with the figures behind each: which of the remaining parts of `cmd` and `serve` to split next, whether any split should be undone, and whether a separate Go module has a reason.

## Tasks
- T-4842 The weeks before and after the splits are measured and compared in the results document
- T-4843 The results document recommends what to divide next, what to undo, or to stop
- T-4858 The hypothesis, the windows, and the figures before the splits are committed before any week after them is read

## Notes

- The in-progress limit is 1 on 2026-12-31, and was higher in earlier weeks. Holds and conflicts between stories depend on it more than on the packages, so they are read per limit.

### Planning

Planned on 2026-12-31 by planner-E-0048, and revisited the same day by planner-S-1129. TH-1820 summarises the plan, which the orchestrator approved there. The story stays a draft until S-1117 is accepted.

- `after` S-1120, S-1123, S-1124, S-1125, and S-1128: this story reads the row each writes in the table of `code-domains.md`, and counts its two weeks from the last of them to land.
  - S-1120 is new here. Criterion 4 judges each split by its row, and none of the other four waits for S-1120. If it landed later, it would fall in the weeks after.
  - S-1119, S-1121, S-1122, S-1126, and S-1127 land before one of the five.
- What changes `after`, once the operator has decided on the splits with S-1117's figures:
  - If one of the five is cancelled, drop it here, since a cancelled story still holds this one.
  - If S-1128 is moved ahead of S-1127, add S-1127, whose row this story then reads directly.
- Layers, one task each, since all three write the results document: T-4858 commits the hypothesis, the windows, and the figures before; T-4842 adds the weeks after; T-4843 recommends.
- Why T-4858 is new: `design/experiments/template.md` asks for a hypothesis and a success measure, and no task wrote them before the figures are read, as T-4302 did for S-1014. It also does the work that needs no date.
- The wait for the date: the story starts when the last split lands. Its agent works T-4858, then blocks the story with `flai block --until` for the Monday after two whole weeks, which gives up its lane.
- Why criterion 1 has its last two sentences, as approved on TH-1820:
  - Until 2026-12-30 each close-out recorded in December of a story that changes Go code skipped the `go-test` tier, since the integration tier covered it. So the tier has no figure for the weeks before that.
  - By the forecasts the first split lands on 2027-01-02. Two whole weeks under today's close-out then never pass before it. Holding the first split until 2027-01-18 to have them was not taken, since it would delay ten stories.
  - S-1123, if it is built, changes the tests a close-out runs before the two weeks after the last split. No day after would then run the same tests as a day before.
- Touches, all files:
  - Declared by planner-E-0048 and kept: the results document is layout, named as the other experiments' are. `design/experiments/README.md` is design, the index of its folder, and `code-domains.md` is design. T-4843 now has the index, since its row names the recommendation.
  - From co-change: `flai touches suggest` gives only another experiment's results document, which is left out.
  - `scripts/test-cost.sh` is run and not changed.
- Forecast 1h30m, against the 1h5m `flai forecast` gives from the touches and the criteria. Two runs of the whole module's short tests, about 13 minutes each, one on the tree before the splits and one after, add the rest. The wait for the date is not in it.
- Delivery 2027-01-18T01:00:00Z: S-1128, the last split, is forecast for 2027-01-03T17:59:00Z, the two whole weeks are those of 2027-01-04 and 2027-01-11, and about an hour of work is left after them. If S-1128 lands after that Sunday, it moves by a week. The playout's date counts no such wait.
- Cost of delay: no value yet. `flai cod` refuses while E-0048 has no input. TH-1802 recommends `time_lost_per_cycle: 8h` on the epic.
