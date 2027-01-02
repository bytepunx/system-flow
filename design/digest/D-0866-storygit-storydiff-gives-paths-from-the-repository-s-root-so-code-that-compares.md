---
id: D-0866
title: storygit.StoryDiff gives paths from the repository's root, so code that compares them with a project's path finds the project's folder first with git rev-parse --show-prefix, as storygit.WorkflowFileIn does, else a project in a folder passes the check
kind: cause
sources: [I-0638, S-1137]
topics: [go, flai, git, acceptance, code]
paths: [flai/internal/storygit/workflow_file.go, flai/internal/agreement/changes.go, flai/internal/preview/accept.go, flai/internal/preview/operator_only.go, flai/internal/mergequeue/eligible.go]
date: 2027-01-02
status: active
absorbed_by: ""
asked_again: []
cited: [T-5074]
---

# D-0866 storygit.StoryDiff gives paths from the repository's root, so code that compares them with a project's path finds the project's folder first with git rev-parse --show-prefix, as storygit.WorkflowFileIn does, else a project in a folder passes the check

Only the operator accepts a story that changes the board's workflow file ([ADR-0301](../adrs/0301-the-board-is-a-workflow-file-design-workflows-board-md-whose-front-matter-names.md) §7). In a project that is a folder of its repository, the acceptance preview and the merge queue did not see such a change, so the blocker `workflow_file` was not raised. A review of S-1137 found it. From I-0638:

> `storygit.StoryDiff` gives paths from the repository's root, and `preview.AcceptWith`, `preview.ChangesWorkflowFile`, and `changesWorkflowFile` in `flai/internal/mergequeue/eligible.go` compare them with `workflow.Rel`, which is from the project's folder. So `sub/design/workflows/board.md` is not seen

S-1137 fixed it with `storygit.WorkflowFileIn`, in `flai/internal/storygit/workflow_file.go`. The acceptance, its landing, the delegate's agreement, and the merge queue's eligibility all ask it. It joins the folder git names to the project's path, so a file of the same name elsewhere, such as the template's, is not taken for the project's. When git cannot name the folder, a file of that name counts as the project's, so that the story is still held.

This repository is its own root, so its own use never shows the fault. A test of a check on a story's changed paths therefore also runs it on a project in a folder, as `workflow_file_test.go` does. D-0745 records the same kind of fault with symbolic links.

Sources: I-0638, S-1137.
