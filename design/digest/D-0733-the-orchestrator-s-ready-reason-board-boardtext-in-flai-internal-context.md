---
id: D-0733
title: The orchestrator's ready-reason board, boardText in flai/internal/context/reasons_figures.go, heads each column with its state and WIP count but not its kind, unlike flai board's text since S-0907
kind: decision
sources: [S-0907, I-0404]
topics: [flai, cli, go, orchestration]
paths: [flai/internal/context/reasons_figures.go, flai/cmd/board.go]
date: 2026-12-09
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0733 The orchestrator's ready-reason board, boardText in flai/internal/context/reasons_figures.go, heads each column with its state and WIP count but not its kind, unlike flai board's text since S-0907

S-0907 (I-0404) made `flai board`'s text head each column with its state, its kind in brackets, and its WIP count, such as `testing [active] (0/2)` and `done [accepted]` ([flai-cli.md](../system/flai-cli.md), `flai board` row).

It left the orchestrator's own board text alone. The `ready` reason's pack prints the board through `boardText` in `flai/internal/context/reasons_figures.go`, which still heads a column `<state> (<count>/<limit>)` with no kind. S-0907's narrative records why:

```text
Left the orchestrator's `boardText` in `flai/internal/context/reasons_figures.go` as it is, as the planner did: I-0404 names the plain `flai board`, and the reason pack's board already differs from it (backlog as a count, other spacing).
```

So the two board texts are separate on purpose. A change to `flai board`'s text does not carry to the reason pack. The line in `flai-cli.md` that the `ready` reason loads "the board as `flai board` prints it" holds only loosely: the backlog is a count, the spacing differs, and the kind is left out. A story that wants the orchestrator to see each column's kind changes `boardText` itself.

Sources: S-0907 (`wip/archive/agents/S-0907.md` § Decisions), I-0404.
