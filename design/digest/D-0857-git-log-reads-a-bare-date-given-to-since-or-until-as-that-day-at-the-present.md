---
id: D-0857
title: git log reads a bare date given to --since or --until as that day at the present time of day, so a script that counts commits over a window passes a full UTC time, or the same window gives other commits an hour later
kind: cause
sources: [S-1117]
topics: [git, code, testing]
paths: [scripts/test-cost.sh]
date: 2027-01-01
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0857 git log reads a bare date given to --since or --until as that day at the present time of day, so a script that counts commits over a window passes a full UTC time, or the same window gives other commits an hour later

S-1117's `scripts/test-cost.sh --stories 2026-12-04` lists the stories accepted on main since a date. Its first form handed the date to `git log` as it was, and the count changed with the hour it was run.

From its Decisions (`wip/archive/agents/S-1117.md`):

> `scripts/test-cost.sh` reads a bare date as its first second in UTC and refuses one that does not exist, because git log reads it at the present time of day, and a window then gave other stories an hour later.

TH-1826 says 169 stories and `design/system/code-domains.md` says 170, since the thread counted before that fix. git also refuses no bad date: as the script's comment says, it reads a word it does not know as now, and a day that does not exist as another one.

So a script here that gives `git log` a window makes the date a time first, such as `2026-12-04T00:00:00Z`, and checks it itself. The function `moment` in `scripts/test-cost.sh` does both.

Source: S-1117.
