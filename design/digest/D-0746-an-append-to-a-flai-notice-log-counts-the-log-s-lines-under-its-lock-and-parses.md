---
id: D-0746
title: An append to a flai notice log counts the log's lines under its lock and parses them only when a cut is due, since parsing up to 1000 lines on every append made concurrent writers under -race outwait the 5 s lock and drop their notices
kind: decision
sources: [S-0928, T-3944]
topics: [flai, cli, go, code, testing]
paths: [flai/internal/itemedit/notice.go, flai/internal/itemedit/notice_test.go]
date: 2026-12-11
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0746 An append to a flai notice log counts the log's lines under its lock and parses them only when a cut is due, since parsing up to 1000 lines on every append made concurrent writers under -race outwait the 5 s lock and drop their notices

Each notice log, `.flai-cache/edits.jsonl` and `.flai-cache/overlaps.jsonl`, has a lock a writer waits 5 s for (`lockWait`), held across its read, its cut, and its append (ADR-0364 §3). `appendKept` in `flai/internal/itemedit/notice.go` read and parsed the whole log on every append. In CI under `-race`, some of the 16 writers of `TestConcurrentRecordsAcrossACutLoseNoneOfTheNewest` waited out the lock and their notices were dropped.

S-0928 made the hold shorter. Its criterion rules out a longer `lockWait` or a test that writes less. From its Decisions (`wip/archive/agents/S-0928.md`):

```text
A notice log's lines are counted under its lock, and parsed only when there are twice `keep` of them (T-3944). Counting bytes needs no bound on a line's size, as an estimate from the file's size would. The cut is now due by lines, not by entries that parse, so lines that are no entry cannot hold the log above its bound or cost a parse on each append.
```

`keep` is 500, so one append in about 500 parses. ADR-0364 records the lock and the atomic cut, not when the log is parsed. A later change to `appendKept` keeps the parse out of the ordinary append.

Source: S-0928 (wip/archive/agents/S-0928.md, Decisions).
