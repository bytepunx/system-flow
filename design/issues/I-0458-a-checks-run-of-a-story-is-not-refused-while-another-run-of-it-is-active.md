---
id: I-0458
title: A checks run of a story is not refused while another run of it is active between checks, because RunAs looks only at the run's PID, which is 0 then
class: defect
status: open
count: 1
cost: 10m
first_reported: 2026-12-09T19:18:34Z
last_reported: 2026-12-09T19:18:34Z
updated: 2026-12-11T04:44:26Z
---

# I-0458 A checks run of a story is not refused while another run of it is active between checks, because RunAs looks only at the run's PID, which is 0 then

## Description
A checks run of a story is not refused while another run of it is active between checks, because RunAs looks only at the run's PID, which is 0 then

## Instances

### 2026-12-09T19:18:34Z
Story: S-0921.
Found working S-0921. flai/internal/serve/checks.go RunAs refuses a second run only when existing.Running && Alive(existing.PID). PID is 0 between checks and while the run waits for its image, so a second run of the same story starts and both write one state file. S-0921 added checksstate.Run.Owner (the PID of the flai process that runs the run) and Live(), which covers those stretches; RunAs should refuse on existing.Live().

## Remediation

Story S-0935 remediates this issue, created from it at 2026-12-11T04:44:26Z.
