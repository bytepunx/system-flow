---
id: I-0539
title: flaiover's write tests tear the main checkout's .flai-cache/serve/requests.json through its shared temp file
class: defect
status: closed
count: 5
cost: 14m
first_reported: 2026-12-24T18:26:20Z
last_reported: 2026-12-25T07:22:32Z
updated: 2026-12-29T18:23:10Z
---

# I-0539 flaiover's write tests tear the main checkout's .flai-cache/serve/requests.json through its shared temp file

## Description
flaiover's write tests tear the main checkout's .flai-cache/serve/requests.json through its shared temp file

## Instances

### 2026-12-24T18:26:20Z
Story: S-1038.
vitest in S-1038 failed in lib/server/writes.test.ts, routes/api/docs/file/save.test.ts, and routes/api/items/[id]/move/designer.test.ts: '.flai-cache/serve/requests.json is not the records flai serve wrote (invalid character '0' after top-level value)'. The file held 55 valid records and then 83 bytes of a torn tail, 'S-0004 cannot go from in-progress to done' twice, which is a temp project's story from writes.test.ts. So the write tests' flai records their detached writes in the main checkout's serve folder, not in the temp project's. Dir.write (flai/internal/serve/serve.go:154) writes every update to the one fixed path requests.json.tmp and renames it, under requestsMu, which locks only within one process; two flai processes, such as parallel vitest workers, interleave on the temp file. That also blocks every write by flai serve until the file is repaired. Fixes: a unique temp file per write (os.CreateTemp in the folder) plus a cross-process lock, and the tests pointing flai at a serve folder of their own. Worked around by backing the file up to bin/S-1038/ and cutting it to its valid JSON prefix.

### 2026-12-25T00:47:50Z
Story: S-1042.
S-1042's close-out (job S-1042-20261225T003854Z, head b090eba) stopped at the flaiover tier: 17 tests in 3 files failed, among them routes/api/items/[id]/move/designer.test.ts:50 (500 in place of 200). The same paths passed through flai test on their own minutes later, and requests.json read as valid JSON afterwards. Other stories' close-outs were running at the same time (import took 781s). These are the same three write-test files I-0539 names.

### 2026-12-25T00:55:40Z
Story: S-1042.
Reproduced: S-1042's second close-out stopped the same way (25 failed). flai test run on writes.test.ts, save.test.ts, and designer.test.ts together then tore the main checkout's requests.json itself: 7 bytes ('\n  }\n}\n') after a valid 20-record object, with every flai write in the run refused with 'the run could not be recorded before acting'. The file was valid again after each close-out, presumably because flai serve rewrites it from memory, so the tear shows only inside the run. Backed up to the worktree's bin/S-1042/ and cut to its valid prefix.

### 2026-12-25T03:29:41Z
Story: S-1046.
vitest in S-1046 failed twice on flaiover's write tests while other stories' tests and flai serve ran on the host. In T-4449: designer.test.ts 'move endpoint attribution names the manifest owner when the request names nobody', expected 200, got 500. In T-4452: writes.test.ts 'refuses an invalid move with the rule text as a 400', which got 'the run could not be recorded before acting, so it was not done'. Each passed when its test file was rerun alone. S-1045's TH-1643 reports the same run-record file corrupt on this host.

### 2026-12-25T07:22:32Z
Story: S-1042.
S-1042's close-out at ece46e3 (job S-1042-20261225T071709Z) stopped at the flaiover tier on a single test, routes/api/docs/file/save.test.ts:106 (500 in place of 422), one of the three write-test files. requests.json read as valid afterwards. The close-out at ad747eb an hour earlier passed the same tests.

## Remediation

Story S-1079 remediates this issue, created from it at 2026-12-29T17:26:42Z.
Closed 2026-12-29T18:23:10Z: Fixed by S-1079 with two changes. Each flaiover test file that runs the built flai now has a configuration and serve folder of its own (flaiover/src/lib/server/testing.ts), so the tests no longer write the main checkout's or the operator's serve/requests.json. And flai processes take turns at serve/requests.json by a lock file held from read to write, each write through a temporary file of its own (flai/internal/serve/requests.go and serve.go), so two processes no longer interleave. A file damaged before the fix is still refused until it is removed.
