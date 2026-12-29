---
id: I-0543
title: "flaiover's writes test of the built flai fails at random with \"the run could not be recorded before acting\""
class: defect
status: open
count: 2
cost: 23m
first_reported: 2026-12-25T01:53:52Z
last_reported: 2026-12-25T02:30:59Z
updated: 2026-12-29T17:26:44Z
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

## Remediation

Story S-1080 remediates this issue, created from it at 2026-12-29T17:26:44Z.
