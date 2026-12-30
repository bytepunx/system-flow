---
id: I-0600
title: The /api/projects side-by-side test (S-0186) fails a close-out when the host is loaded, seeing no concurrent calls
class: efficiency
status: open
count: 1
cost: 20m
first_reported: 2026-12-30T11:38:58Z
last_reported: 2026-12-30T11:38:58Z
updated: 2026-12-30T15:05:32Z
---

# I-0600 The /api/projects side-by-side test (S-0186) fails a close-out when the host is loaded, seeing no concurrent calls

## Description
The /api/projects side-by-side test (S-0186) fails a close-out when the host is loaded, seeing no concurrent calls

## Instances

### 2026-12-30T11:38:58Z
Story: S-1053.
S-1053's close-out at bf7daa1 stopped at the flaiover tier. The one failure was src/routes/api/projects/projects.test.ts, "serves calls made at once side by side, not one after another (S-0186)": expected mostAtOnce 0 to be greater than or equal to 9 at line 216. S-1053 changes no file that test reads. It ran while other stories' agents and close-outs loaded the host, and the next close-out ran the whole tier again.

## Remediation

Story S-1112 remediates this issue, created from it at 2026-12-30T15:05:32Z.
