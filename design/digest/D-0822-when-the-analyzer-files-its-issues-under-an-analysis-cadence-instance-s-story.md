---
id: D-0822
title: When the analyzer files its issues under an analysis-cadence instance's story, they are on that story's branch, so the instance's agent commits them there and lists them from its worktree with the report's path, since the formula's step 2 finds none in the main checkout
kind: decision
sources: [S-1068, T-4552, I-0589]
topics: [analysis, planning]
paths: [design/workflows/formulas/analysis-cadence.md, design/issues, design/system/continuous-improvement.md]
date: 2026-12-30
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0822 When the analyzer files its issues under an analysis-cadence instance's story, they are on that story's branch, so the instance's agent commits them there and lists them from its worktree with the report's path, since the formula's step 2 finds none in the main checkout

S-1068, an instance of the `analysis-cadence` formula, ran the analyzer on 2026-12-30. The analyzer gave `story: S-1068` to each of its nine `issue_new` and `issue_bump` calls. flai then wrote the issues in S-1068's worktree, as `design/system/continuous-improvement.md` says of a story's issues. The formula expects them in the main checkout, beside the report, and says the story's branch changes nothing. In S-1025, the instance of 2026-12-21, they were in the main checkout.

From S-1068's narrative (`wip/archive/agents/S-1068.md`, Decisions):

```text
T-4552's command ran in the main checkout as written, exited 0, and
listed no issue. The step met its Done when, so it was closed, and the
same listing was run in the worktree to give the operator the nine
issues. The mismatch is recorded as I-0589.
```

What the instance's agent did, and a later one does while I-0589 is open:

- It committed the issue files on its branch, though the formula says the branch changes nothing. The report's links to the new issues resolve on main once the story lands.
- It ran `scripts/flai.sh issue list --report design/analysis/<date>-all.md --json` in its worktree, with the report's path in place of `latest`, and wrote those issues in the story's Notes. An empty list from step 2 does not mean the report names no issue.
- It made a draft story from each bumped issue that `flai check` warned `issues.no-story` on, three of the nine, since the bump puts an old issue inside the story and the warning stopped T-4551's close. The operator finalizes or cancels the drafts.

Sources: S-1068, T-4552's Notes, [I-0589](../issues/I-0589-the-analysis-cadence-formula-s-step-2-lists-no-issue-when-the-analyzer-files.md).
