---
id: D-0531
title: "S-0602 criterion 3: stats.get's reads spend 260 ms less CPU but only 46 ms less wall time, since S-0607 runs them at once: Recommended: answer \"met\""
kind: answer
sources: [TH-0913, S-0602]
topics: [server-side, back-end, flai, cli, go, code, all]
paths: [flai/internal/threads/threads.go, flai/internal/messages/messages.go, flai/internal/digest/digest.go, flai/internal/issues/issues.go, flai/internal/threads/threads_test.go, flai/internal/messages/messages_test.go, flai/internal/workitem/share.go, flai/internal/workitem/share_test.go, flai/internal/digest/digest_test.go, flai/internal/issues/issues_test.go, flai/internal/workitem/activity.go, flai/internal/workitem/activity_test.go, design/system/server-performance.md, design/system/flai-cli.md, flai/internal/workitem/keptfiles.go, flai/internal/workitem/keptfiles_test.go]
date: 2026-11-09
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0531 S-0602 criterion 3: stats.get's reads spend 260 ms less CPU but only 46 ms less wall time, since S-0607 runs them at once: Recommended: answer "met"
