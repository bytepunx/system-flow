---
id: I-0404
title: flai board's text shows each column's place and limit but not its kind, which only --json and board.get give
class: impression
status: closed
count: 1
cost: 5m
first_reported: 2026-11-17T11:35:28Z
last_reported: 2026-11-17T11:35:28Z
updated: 2026-12-09T20:26:31Z
---

# I-0404 flai board's text shows each column's place and limit but not its kind, which only --json and board.get give

## Description
flai board's text shows each column's place and limit but not its kind, which only --json and board.get give

## Instances

### 2026-11-17T11:35:28Z
Story: S-0756.
S-0756's end-to-end test checks that the board shows an added state, testing, with its kind and WIP limit. flai board --json and board.get carry kind active; the plain flai board prints 'testing (0/2)' in its place with no kind, as it does for every column. Not particular to an added state, but an operator reading the text cannot tell an active column from a waiting one.

## Remediation

Story S-0907 remediates this issue, created from it at 2026-12-09T00:06:17Z.
Closed 2026-12-09T20:26:31Z: S-0907: flai board's text now heads each column with its state, its kind from the workflow in brackets, and its WIP count, such as `testing [active] (0/2)` and `done [accepted]`, so the text tells an active column from a waiting one as --json and board.get do; TestBoardTextNamesEachColumnsKind and S-0756's end-to-end check hold it.
