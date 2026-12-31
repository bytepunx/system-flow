---
id: S-1129
type: story
nature: experiment
title: Compare tests run, close-out time, holds, and send-backs in the weeks before and after flai's code was divided, and recommend what to divide next
status: backlog
parent: E-0048
owner: agent
created: 2026-12-31T13:04:00Z
updated: 2026-12-31T13:20:53Z
transitions: []
tags: [cli]
topics: [testing, architecture, metrics]
touches: [design/experiments/S-1129-compare-tests-run-close-out-time-holds-and-send-backs-in-the-weeks-before-and-after-flai-s-code-was-divided-and-recommend-what-to-divide-next.md, design/experiments/README.md, design/system/code-domains.md]
after: [S-1123, S-1124, S-1125, S-1128]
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
    - kind: orchestrator
      seconds: 36
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 10
          output: 64
          cache_read: 356417
          cache_write: 91673
          cost: 0.5739
draft: true
forecast:
  duration: 1h5m
  delivery: 2027-01-03T22:16:00Z
  basis: "Its own forecast of 1h5m; 34th in the pull order with an in-progress limit of 1, behind S-1102, S-1096, S-1105, S-1108, S-1113, S-1014, S-0241, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1111, S-1114, S-1115, S-1116, S-1117, S-1118, S-1119, S-1120, S-1121, S-1122, S-1123, S-1124, S-1125, S-1126, S-1127 and S-1128."
  by: flai
  at: 2026-12-31T13:20:53Z
---
# S-1129 Compare tests run, close-out time, holds, and send-backs in the weeks before and after flai's code was divided, and recommend what to divide next

## Goal

The operator can see whether dividing flai's code by domain made stories quicker, in figures that compare weeks before the first split with weeks after the last. They have a recommendation on what to divide next, or to stop.

## Acceptance criteria

- [ ] A results document under `design/experiments/` compares at least two whole weeks before the first split with two after the last. It gives, for stories that change Go code, the packages and test time a close-out selected, the close-out's median duration, and that of its `go-test` tier.
- [ ] It compares the hours ready stories were held on overlapping touches, and the stories sent back on a conflict or on a suite, each per story landed, with the in-progress limit of each week beside them.
- [ ] It says what else changed in those weeks and could explain a difference, and which figures are too few to judge.
- [ ] It says for each split whether it moved the target it named, from the table in `code-domains.md`.
- [ ] It recommends, with the figures behind each: which of the remaining parts of `cmd` and `serve` to split next, whether any split should be undone, and whether a separate Go module has a reason.

## Tasks
- T-4842 The weeks before and after the splits are measured and compared in the results document
- T-4843 The results document recommends what to divide next, what to undo, or to stop

## Notes

- The in-progress limit is 1 on 2026-12-31, and was higher in earlier weeks. Holds and conflicts between stories depend on it more than on the packages, so they are read per limit.

### Planning

Planned on 2026-12-31 by planner-E-0048.

- `after` S-1123, S-1124, S-1125, and S-1128: this story reads the row each writes in the table of `code-domains.md`, and compares the weeks once all four have landed. The other splits are before one of these. S-1120 is not, and its row is read when it is there.
- Touches: the results document under `design/experiments/` takes this story's ID and title, as the other experiments' do. The folder's index and `code-domains.md` are design.
- It cannot start until two whole weeks have passed since the last split landed. Its agent blocks it until that date with `flai block --until`, as S-1014 does for the validating lane.
- Forecast 1h5m, against the 1h5m `flai forecast` gives from the touches and the criteria. The median of the experiments stands; the delivery waits for two whole weeks after the last split.
- Delivery 2027-01-18T02:00:00Z is two whole weeks after the last split's delivery, those of 2027-01-04 and 2027-01-11, and one hour of work. The playout's 2027-01-03 counts no such wait.
- Cost of delay: no value yet. `flai cod` refuses while E-0048 has no input. TH-1802 recommends `time_lost_per_cycle: 8h` on the epic.
