---
id: D-0269
title: flai's markdown lint does not split a table row on pipes inside a code span, as markdownlint does
kind: cause
sources: [I-0077, S-0289, S-0870]
topics: [flai, cli, go, code, all, docs]
paths: [flai/internal/mdlint/mdlint.go, flai/internal/mdlint/rules.go, flai/internal/mdlint/doc.go, flai/internal/mdlint/mdlint_test.go, flai/internal/mdlint/testdata/cases/tables.md, flai/internal/mdlint/testdata/cases/expected.txt, design/system/flai-cli.md, docs/users/flai.md, design/issues/I-0077-flai-s-markdown-lint-does-not-split-a-table-row-on-pipes-inside-a-code-span-as-markdownlint-does.md, design/issues/summary.md, design/system/flaiover-dashboard.md]
date: 2026-10-09
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0269 flai's markdown lint does not split a table row on pipes inside a code span, as markdownlint does

A pipe inside a code span in a markdown table cell still splits the row: markdownlint-cli2 counts it as a cell boundary (MD056, table column count), so such a pipe is written escaped, `\|`, even inside backticks.

[I-0077](../issues/I-0077-flai-s-markdown-lint-does-not-split-a-table-row-on-pipes-inside-a-code-span-as-markdownlint-does.md) recorded the cause: S-0253 wrote a code span of unescaped pipes in a table row of `design/system/flai-cli.md`; markdownlint in the smoke tier split the row on them, while flai's mdlint passed it. S-0289 closed the issue: flai's mdlint now has MD056 and reports such a row as markdownlint does (`TestTableColumnCountOfI0077`, `flai/internal/mdlint/testdata/cases/tables.md`).

S-0870 met it again in the `/board` row of `design/system/flaiover-dashboard.md`, and its narrative's Decisions (`wip/archive/agents/S-0870.md`) record the fix:

> In the /board table row the counts' format is written `N: r\|p\|d`: an unescaped pipe in a table cell splits the row (MD056).

Sources: I-0077; S-0289; S-0870's narrative, § Decisions.
