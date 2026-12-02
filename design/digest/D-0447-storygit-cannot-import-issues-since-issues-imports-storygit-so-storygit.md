---
id: D-0447
title: storygit cannot import issues, since issues imports storygit, so storygit.NewTrialJudge takes a storygit.Files the caller builds with issues.FilesIn, and workitem takes the judge as a plain func type
kind: decision
sources: [S-0551, S-0859]
topics: [flai, go, code, git]
paths: [flai/internal/storygit/trial.go, flai/internal/workitem/hold.go, flai/internal/issues/generated.go, flai/internal/serve/agents.go, flai/internal/mcpserver/work.go, flai/cmd/project.go, flai/internal/issues/generated_test.go, flai/internal/storygit/sync_test.go]
date: 2026-11-01
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0447 storygit cannot import issues, since issues imports storygit, so storygit.NewTrialJudge takes a storygit.Files the caller builds with issues.FilesIn, and workitem takes the judge as a plain func type
