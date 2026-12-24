---
id: D-0789
title: "S-1031 pointed only resolvejob.go's and accept_merger.go's merger send-back at the merge page; flai/internal/storygit/merger.go's merger text still tells the operator to run flai upgrade block --story"
kind: decision
sources: [S-1031]
topics: [dashboard, workflow, flai, planning]
paths: [flai/internal/storygit/merger.go, flai/internal/serve/resolvejob.go, flai/cmd/accept_merger.go, design/system/flai-cli.md]
date: 2026-12-24
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0789 S-1031 pointed only resolvejob.go's and accept_merger.go's merger send-back at the merge page; flai/internal/storygit/merger.go's merger text still tells the operator to run flai upgrade block --story

S-1031 (E-0043, [ADR-0402](../adrs/0402-a-step-the-operator-is-told-to-take-is-an-action-the-dashboard-draws-as-a.md)) moved the operator's words in the merger's send-back off a command. Two texts changed: `mergerText` in `flai/internal/serve/resolvejob.go` and `sentBackMergerText` in `flai/cmd/accept_merger.go`. They now point the operator at the story's merge page, `/merge/S-nnnn`, for a block the merger leaves open (`design/system/flai-cli.md`, "The first writer"). From S-1031's narrative (`wip/archive/agents/S-1031.md`, Decisions):

> The merger send-back (mergerText in resolvejob.go and sentBackMergerText in cmd/accept_merger.go) now points the operator at the merge page /merge/S-nnnn, not at flai upgrade block --story. Criterion 5 says the operator's words give no command. storygit's own merger text is left to a later E-0043 story.

`flai/internal/storygit/merger.go` was left as it was. Its two texts still say the operator settles a block the merger leaves open with `flai upgrade block --story S-nnnn`. None of the open E-0043 stories' touches named that file when S-1031 was accepted. So the story that clears the operator's commands out of the rebase merge's texts, or adds a gap to E-0043's inventory, names `flai/internal/storygit/merger.go`. It points the operator at the merge page there too, as S-1031 did.
