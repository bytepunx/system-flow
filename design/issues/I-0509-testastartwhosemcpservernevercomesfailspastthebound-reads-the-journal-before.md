---
id: I-0509
title: TestAStartWhoseMCPServerNeverComesFailsPastTheBound reads the journal before startFailed writes it
class: defect
status: closed
count: 1
cost: 30m
first_reported: 2026-12-20T22:00:11Z
last_reported: 2026-12-20T22:00:11Z
updated: 2026-12-20T22:45:21Z
---

# I-0509 TestAStartWhoseMCPServerNeverComesFailsPastTheBound reads the journal before startFailed writes it

## Description
TestAStartWhoseMCPServerNeverComesFailsPastTheBound reads the journal before startFailed writes it

## Instances

### 2026-12-20T22:00:11Z
The test (ubuntu-latest, -race) job of the flai workflow on the push of e58208021 (run 50632000097) failed at mcpwait_test.go:139: "journalled 0 failed starts, want 1: []". macOS passed. The cause: launcher.startFailed (flai/internal/serve/agents_start.go) first records the failed run with l.told(run) and only then journals it with l.record. The test's waitFor ends as soon as the run's Outcome is failed, and it counts the journal entries right away, before the journal entry is written. The fix: have the test waitFor the failed journal entry as well (or the "agent could not be started" log line, which is written after the journal entry), and then count.

## Remediation
Closed 2026-12-20T22:45:21Z: S-1024 (T-4349): TestAStartWhoseMCPServerNeverComesFailsPastTheBound now waits with waitFor for the failed journal entry before it counts the entries, and still asks for exactly one; startFailed is unchanged. Stress run: race-built, GOMAXPROCS=1, -skip '^TestGateway', -count 100, pinned to one CPU beside 40 busy loops: main's test failed 2 of 100 with CI's line (journalled 0 failed starts, want 1), the fixed test 0 of 100. With go test -overlay putting a 300 ms sleep in startFailed between l.told and the journal write, main's test failed 3 of 3 and the fixed test passed 3 of 3.
