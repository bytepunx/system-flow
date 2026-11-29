---
id: D-0698
title: A Go test whose fixture records an issue writes it with issues.New and the summary with issues.WriteSummary, dated now, since task done's check stops on a hand-written design/issues/summary.md
kind: cause
sources: [S-0863]
topics: [testing, go, flai, issues]
paths: [flai/internal/taskdone/taskdone_test.go, flai/internal/issues/issues.go, design/issues/summary.md]
date: 2026-11-29
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0698 A Go test whose fixture records an issue writes it with issues.New and the summary with issues.WriteSummary, dated now, since task done's check stops on a hand-written design/issues/summary.md

S-0863's first close-out stopped at the integration tier. Its new real-git test, `TestRunTellsNoOneOfAnIssueFile` in `flai/internal/taskdone/taskdone_test.go`, wrote the fixture's `design/issues/summary.md` by hand, and the check that `flai task done` runs, which compares the summary with the issue files ([ADR-0228](../adrs/0228-flai-generates-the-adr-index-from-the-adr-files-and-checks-the-issues-summary.md)), stopped the run.

S-0863's narrative records the fix:

```text
The first close-out stopped at integration: TestRunTellsNoOneOfAnIssueFile wrote summary.md by hand, so task done's check stopped it. It now writes the issue with issues.New and the summary with WriteSummary, dated now.
```

The test's comment gives the reason for the date: the issue and its summary are written "as flai issue new --commit writes them, dated now, so that the check does not find it open too long with no story". So a fixture that needs an issue file builds it through `issues.New` and `issues.WriteSummary` in `flai/internal/issues/issues.go`, with the time now, never by writing markdown by hand. Such a test needs real git, so it skips under `flai test`'s `-short` and runs by name through `scripts/integration.sh -run` (D-0529).

Sources: S-0863 (`wip/archive/agents/S-0863.md` § Decisions).
