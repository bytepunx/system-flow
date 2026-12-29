---
id: I-0543
title: "flaiover's writes test of the built flai fails at random with \"the run could not be recorded before acting\""
class: defect
status: closed
count: 7
cost: 19m
first_reported: 2026-12-25T01:53:52Z
last_reported: 2026-12-29T17:53:31Z
updated: 2026-12-29T23:12:41Z
---

# I-0543 flaiover's writes test of the built flai fails at random with "the run could not be recorded before acting"

## Description
flaiover's writes test of the built flai fails at random with "the run could not be recorded before acting"

## Instances

### 2026-12-25T01:53:52Z
Story: S-1045.
S-1045's T-4446 ran flai test on its hostapi paths. The flaiover-flai tier failed in flaiover/src/lib/server/writes.test.ts:65, "refuses an invalid move with the rule text as a 400". item.move answered "the run could not be recorded before acting, so it was not done" (writes_methods.go:233) in place of the rule's 400. The same tier's command passed, 120 of 120, when run again at once with no change. So the run record write that S-1031 added fails at random in the temp project. It may be a race between the tests' parallel writes.

### 2026-12-25T02:30:59Z
Story: S-1045.
Root cause found by S-1045, which also covers I-0544. flaiover's tests run `bin/flai hostapi` writes on /tmp fixtures with the caller's environment, through testing.ts's flaiAsk, which spreads process.env. Under a close-out flai serve runs, and under the MCP test tool, FLAI_CONFIG is unset, so the tree's flai resolves ~/.flai/config.json. Each write then journals its run in the live ~/.flai/serve/requests.json through serve.Dir.Requests. That is guarded by an in-process mutex only, and serve.Dir.write renames one fixed `requests.json.tmp`. Concurrent test processes therefore race: a write fails to record, which is this issue's message, or a rename lands in another process's half-written tmp. At 2026-12-25T02:08:54Z this left the live journal with trailing bytes. It held 28 `run|/tmp/flaiover-…` keys beside the spotter project's real runs. Since then every host API write that reads the journal is refused ("is not the records flai serve wrote; remove it"), the operator's dashboard buttons included, and every close-out stops at flaiover with 500s. Remediation: give the tests a config and serve directory of their own (FLAI_CONFIG in flaiAsk or flaiover-test.sh), and make the journal safe across processes (a file lock and a per-writer tmp name). The operator was asked on TH-1643 to remove or repair the file.

### 2026-12-29T10:58:32Z
Story: S-1071.
S-1071's close-out (job S-1071-20261229T104941Z, at b63d342) stopped at the flaiover tier with 8 tests in 3 files answering 500 in place of 200 or 422, routes/api/items/[id]/move/designer.test.ts among them. The operator's ~/.flai/serve/requests.json was last written at 2026-12-29T10:54:36Z and has 7 bytes after a valid 34-record object. All 34 keys name /tmp test fixtures, and none names a real run. While it stays so, flai refuses each write it records first, the dashboard's buttons included. The same tiers passed with FLAI_CONFIG naming a config file of the worktree's own, so the first remediation this issue names, a config of the tests' own, is enough to keep them out of the operator's file. TH-1643 repaired the same file four days earlier.

### 2026-12-29T13:38:06Z
Story: S-1075.
S-1075's close-out (job S-1075-20261229T133115Z, commit 76fb1d2) stopped at the flaiover tier with 25 failures in 3 files, 500 in place of 200 in items/[id]/move/designer.test.ts:50. The operator's ~/.flai/serve/requests.json was torn again: valid JSON to character 11603, then 7 stray bytes, last written 2026-12-29T10:54Z. The same test passed through flai test in the story's worktree minutes later, which does not journal into that file. S-1071 is held by the same file (TH-1708). Every close-out flai serve runs stops here until the operator repairs it.

### 2026-12-29T17:35:46Z
Story: S-1071.
S-1071's second close-out (job S-1071-20261229T172647Z, at c6bf85184) stopped at the flaiover tier: 14 tests failed in 2 files, the one the log shows with a 500 in place of a 422. The live serve/requests.json parsed when the close-out started at 17:26Z. It was last written at 17:34:43Z and has had 80 stray bytes after its JSON since. S-1075's close-out ran its flaiover tier at the same time, 17:27:45Z to 17:34:40Z, and passed. So two close-outs at once wrote to the one file. It then held 72 records: 60 of /tmp/flaiover- folders and 12 of the operator's real runs in this project.

### 2026-12-29T17:42:12Z
Story: S-1070.
S-1070's close-out (job S-1070-20261229T173209Z, head 5467849) stopped at the flaiover tier: 25 tests in 3 files failed, the shown one designer.test.ts:50 with 500 in place of 200. ~/.flai/serve/requests.json had been torn at 2026-12-29T17:34:43Z, while the close-outs of S-1070, S-1071, and S-1075 ran: 72 records, then 80 stray bytes. The same head's vitest tier passed minutes later through flai test in the worktree. Asked of the operator on S-1071's TH-1716.

### 2026-12-29T17:53:31Z
Story: S-1075.
S-1075's close-out (job S-1075-20261229T172632Z) passed every tier in its first round, at 28a31a77b. Main had moved in issue and work-item text, so it ran a second round, at b5d5b68, which stopped at the flaiover tier with 25 failures in 3 files. ~/.flai/serve/requests.json had been torn again at 17:34:43Z, while the close-outs of S-1075 and S-1071 both ran the dashboard's tests: valid JSON to character 25168, then 81 stray characters. S-1070, S-1071, and S-1075 all wait for the operator to remove the file.

## Remediation

Story S-1080 remediates this issue, created from it at 2026-12-29T17:26:44Z.
Closed 2026-12-29T23:12:41Z: S-1079 fixed the cause twice over: each flaiover test file that runs the built flai has a configuration and serve folder of its own (flaiover/src/lib/server/testing.ts), and flai's processes take turns at serve/requests.json by a lock file, each write through a temporary file of its own (flai/internal/serve). S-1080 added the test of the symptom, 'gives each of many writes made at once its own answer, and keeps its record' in flaiover/src/lib/server/writes.test.ts: 128 refused moves, 16 at once, each get the rule's 400 and keep their run record. On the flai from before S-1079 it failed in 20 of 20 runs, 17 with this issue's message and 3 with records lost; on the current one it passed ten of ten
