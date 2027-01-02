---
id: S-1241
type: story
nature: improvement
title: Publishing a release is a package of its own with its tests, and flai release and flai push only read flags and print
status: backlog
parent: E-0048
owner: alex
created: 2027-01-02T09:27:02Z
updated: 2027-01-02T10:30:02Z
transitions: []
tags: [cli]
topics: [testing, architecture, release]
touches: [flai/cmd/release.go, flai/cmd/release_publish_suites.go, flai/cmd/push.go, flai/cmd/release_behind_test.go, flai/cmd/release_evaluate_test.go, flai/cmd/release_lock_test.go, flai/cmd/release_moved_test.go, flai/cmd/release_pending_test.go, flai/cmd/release_publish_suites_test.go, flai/cmd/release_push_action_test.go, flai/cmd/release_remote_test.go, flai/cmd/push_test.go, flai/internal/releaserun/releaserun.go, flai/internal/releaserun/releaserun_test.go, flai/internal/releaserun/suites.go, flai/internal/releaserun/suites_test.go, flai/internal/serve/operator_text_test.go, flai/domains.yaml, design/system/code-domains.md, design/system/flai-cli.md, design/system/flaiover-dashboard.md, system-flow.yaml, flai/internal/verify/select_test.go, design/system/workflow.md, design/system/devex.md, flai/internal/mcpserver/orchestrate_test.go, design/conventions/tooling.md]
after: [S-1121, S-1240]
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
      seconds: 190
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 26
          output: 23341
          cache_read: 1738059
          cache_write: 192033
          cost: 2.3508
    - kind: orchestrator
      seconds: 106
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 17
          output: 125
          cache_read: 870295
          cache_write: 163754
          cost: 1.316
cost_of_delay:
  value: 52.5
  by: system-flow
  at: 2027-01-02T09:33:25Z
forecast:
  duration: 2h
  delivery: 2027-01-04T10:03:00Z
  basis: "Its own forecast of 2h; 120th in the pull order with an in-progress limit of 2, behind S-1116, S-1240, S-1114, S-1115, S-0997, S-1148, S-1118, S-1147, S-0241, S-1014, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1119, S-1120, S-1121, S-1122, S-1123, S-1124, S-1125, S-1126, S-1127, S-1128, S-1129, S-1149, S-1150, S-1151, S-1152, S-1153, S-1154, S-1155, S-1156, S-1157, S-1158, S-1159, S-1160, S-1161, S-1162, S-1163, S-1164, S-1165, S-1166, S-1167, S-1168, S-1169, S-1170, S-1171, S-1172, S-1173, S-1174, S-1175, S-1176, S-1177, S-1178, S-1179, S-1180, S-1181, S-1182, S-1183, S-1184, S-1185, S-1186, S-1187, S-1188, S-1189, S-1190, S-1191, S-1192, S-1193, S-1194, S-1195, S-1196, S-1197, S-1198, S-1199, S-1200, S-1201, S-1202, S-1203, S-1204, S-1205, S-1206, S-1207, S-1208, S-1209, S-1210, S-1211, S-1212, S-1213, S-1214, S-1215, S-1216, S-1217, S-1218, S-1219, S-1220, S-1221, S-1222, S-1223, S-1224, S-1225, S-1226, S-1227, S-1228, S-1229, S-1230, S-1231, S-1232, S-1233, S-1234, S-1236, S-1237, S-1238 and S-1239."
  by: flai
  at: 2027-01-02T10:30:02Z
finalized:
  by: orchestrator
  at: 2027-01-02T09:42:15Z
---
# S-1241 Publishing a release is a package of its own with its tests, and flai release and flai push only read flags and print

## Goal

A story that changes how a release is published tests that and not all of `cmd`, and a story that changes another command no longer runs the tests of publishing. Of the 120 stories that changed `cmd` in December, 117 ran those tests and changed nothing they check.

## Acceptance criteria

- [ ] `flai/internal/releaserun`, in the domain `delivery`, holds what publishing does: planning what is pending, evaluating the release policy, applying and tagging, the suites run before a publish, the push, and the answer when the remote has moved. It imports no Cobra and nothing of `cmd`, `hostapi`, or `guard`.
- [ ] `release.go`, `release_publish_suites.go`, and `push.go` of `flai/cmd` read flags, call the package, and print. No rule of publishing is decided there.
- [ ] The tests of that behaviour are in the package and call it directly. What stays in `cmd` checks flags, words printed, exit codes, and `--json`.
- [ ] Behaviour is unchanged. Each test function that moved is listed in the narrative with where it went, and none is dropped without the test that covers the same case. The commands' words, exit codes, and `--json` are the same.
- [ ] Tests that run the command cover the boundary: a publish that lands, one refused because the remote has moved, one refused because a suite failed, and one refused because the `push` host action is off each give the exit code and the words they had.
- [ ] `flai/domains.yaml` holds the package, and the domain check passes with no new exception.
- [ ] `code-domains.md` has this split's row in its table of figures: the time of `cmd`'s short tests before and after, and that of the new package's, against the target named there. If the target is not met, the operator has decided on a thread whether the split is kept.

## Tasks
- T-4965 The logic of publishing a release moves from cmd to a package that the commands call
- T-4966 The tests of publishing move to its package, and cmd keeps those of flags, words, and exit codes
- T-4967 The figures of the publishing split go into code-domains.md

## Notes

- Move, do not rewrite. A fix or a renamed message is another story's.

### Planning

Planned on 2027-01-02 by planner-E-0048, as the delegate decided for the operator on TH-1826. S-1117 found this split. It was not in the first plan. Revisited the same day by planner-S-1241, which read the code at the commit of flai 1.144.3.

- `after` S-1121: this story reads the section S-1121 writes in `code-domains.md` on what an entry point keeps, which logic and which tests. It also uses the test helpers S-1121 puts where a package of `delivery` may import them.
- `after` S-1240: this story reads the target and the time before that S-1240 writes for this row. The 23 s of 2026-12-31 counted a test that waited 10 s, which S-1240 makes quick, so about 17 s are left to ask for.
- **What it saves:** about 21 s a story that changes `cmd`, once that test is quick. 3 of the 120 stories that changed `cmd` in December changed publishing.
- **Where it goes:** `flai/internal/releaserun`, as `code-domains.md` names it. 15 names cross into it and 2 out, the constructors of the two commands.
- Layers: T-4965 moves the logic, T-4966 the tests, and T-4967 measures. One after another, since each reads what the one before wrote.
- Touches, all files:
  - Layout: the three source files and nine test files of `flai/cmd` that `code-domains.md` names, and the first files of the new package.
  - A guard: `operator_text_test.go`, which reads `flai/cmd` by folder.
  - Added later on 2027-01-02: `system-flow.yaml` and `flai/internal/verify/select_test.go`, for T-4965. The `operator-text` tier there has to name the new package, or the guard is skipped for it. This is the gap TH-1803 found in S-1119 and S-1121. `workflow.md` and `devex.md` list the folders of that tier, and T-4967 corrects them.
  - Design: `code-domains.md`, `domains.yaml`, `flai-cli.md`, and `flaiover-dashboard.md`, four rows of which name the moved functions.
  - Added last on 2027-01-02, by planner-S-1241, from a search for the names that move and for the tier's folders:
    - `tooling.md`, a fourth document that lists the folders of the `operator-text` tier, for T-4967.
    - `flai/internal/mcpserver/orchestrate_test.go`, a comment of which names two of the tests as `cmd`'s, for T-4966.
    - Left out: `design/workflows/board.md`, which lists those folders too. A story that changes the workflow file is accepted by the operator alone, and this story needs nothing else there.
    - Left out: `flai/cmd/suites_e2e_test.go`, which uses an exit code of `release_publish_suites.go` that stays in `cmd`.
  - From co-change: left out. The documents `flai touches suggest` lists change with what a command does, and this story changes nothing of that.
- Forecast 2h, against the 1h9m `flai forecast` gives from the touches and the criteria. 41 test functions run the command, and each is read and rewritten or split, as in S-1121, which is about three times the size. One run of the whole module's tests adds 10 to 20 minutes. The two files added last need a line or two each and do not change it.
- Cost of delay 52.50 USD a week, its share by forecast of E-0048's 900. S-1240's Notes say how the 900 are shared. `flai cod` gives 48.65, since it shares by forecast alone among 14 open stories, which include S-1120 and the splits that were dropped.
