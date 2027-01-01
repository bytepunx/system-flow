---
id: I-0638
title: In a project that is a folder of its repository, the acceptance and the merge queue do not see a change of the workflow file
class: defect
status: closed
count: 1
first_reported: 2027-01-01T18:16:39Z
last_reported: 2027-01-01T18:16:39Z
updated: 2027-01-01T18:22:41Z
---

# I-0638 In a project that is a folder of its repository, the acceptance and the merge queue do not see a change of the workflow file

## Description
In a project that is a folder of its repository, the acceptance and the merge queue do not see a change of the workflow file

## Instances

### 2027-01-01T18:16:39Z
Story: S-1137.
Found by the review of S-1137. `storygit.StoryDiff` gives paths from the repository's root, and `preview.AcceptWith`, `preview.ChangesWorkflowFile`, and `changesWorkflowFile` in `flai/internal/mergequeue/eligible.go` compare them with `workflow.Rel`, which is from the project's folder. So `sub/design/workflows/board.md` is not seen, and the blocker `workflow_file` is not raised (ADR-0301 §7). S-1137 holds such a story only where an agreement of the delegate's is read. `git rev-parse --show-prefix` gives the folder, as `flai/internal/agreement/changes.go` uses it.

## Remediation
Closed 2027-01-01T18:22:41Z: Fixed in S-1137: storygit.WorkflowFileIn finds the project's own workflow file by git's prefix, and the acceptance, its landing, the agreement, and the merge queue's eligibility all ask it.
