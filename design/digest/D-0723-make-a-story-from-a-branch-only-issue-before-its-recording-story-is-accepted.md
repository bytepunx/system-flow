---
id: D-0723
title: "Make a story from a branch-only issue before its recording story is accepted: Recommended: keep S-0900 to listing, as its agent proposes"
kind: answer
sources: [TH-1397, S-0900, I-0449, I-0456]
topics: [issues, dashboard, flai, cli, go, flaiover, sveltekit, code, all]
paths: [flai/cmd/issue.go, flai/cmd/issue_test.go, flai/internal/issues/stories.go, flai/internal/issues/stories_test.go, flai/internal/hostapi/writes_items.go, flai/internal/hostapi/writes_test.go, flaiover/src/routes/api/issues/+server.ts, flaiover/src/routes/api/issues/issues.test.ts, flaiover/src/lib/issues.ts, flaiover/src/lib/issues.test.ts, flaiover/src/lib/components/IssueStories.svelte, flaiover/src/lib/components/IssueStories.svelte.test.ts, "flaiover/src/routes/docs/[...path]/+page.svelte", flaiover/src/routes/docs/docs.svelte.test.ts, design/components/flaiover/src/lib/components/IssueStories.examples.json, design/system/flaiover-dashboard.md, design/system/flai-cli.md, docs/users/flaiover.md, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/settings.md, design/issues/I-0449-the-dashboard-s-issues-page-lists-only-main-s-issues-so-an-issue-a-story-in.md, design/issues/summary.md, design/issues/I-0456-the-dashboard-cannot-make-a-story-from-an-issue-an-open-story-recorded-on-its.md]
date: 2026-12-09
status: absorbed
absorbed_by: "design/system/flaiover-dashboard.md#views"
asked_again: []
cited: []
---

# D-0723 Make a story from a branch-only issue before its recording story is accepted: Recommended: keep S-0900 to listing, as its agent proposes

The operator, alex, answered TH-1397 at 2026-12-09T03:48:42Z.

What was asked:

```text
S-0900 makes the Issues page list the issues open stories recorded on their branches (I-0449). I-0449 also asks, "if possible", that the operator can make a story from such an issue before the recording story is accepted.
```

The answer:

```text
**Recommended:** keep S-0900 to listing, as its agent proposes.

- A branch-only issue's Create Story shows disabled, with "make a story once S-nnnn is accepted".
- agent-S-0900 records the follow-up as an issue: `flai issue story --story` commits its Remediation edit on the recording story's branch itself, refusing while a rebase or a job runs there, and `issue.story` then takes `story`.
- S-0900's Notes record that I-0449's "if possible" part moves to that issue. S-0900 can still close I-0449, since its cause, issues invisible on the Issues page, is what it fixes.

**Why:**

- The work-management convention says: "If a story is growing, stop and split it." This part is new design, not listing.
- Today `flai issue story --story` writes into another agent's live worktree and commits nothing. That would dirty a story that is often already in review: its move to review refuses on `clean-worktree`, and its acceptance shows uncommitted changes. Fixing that safely is a change to a write path in `flai/cmd/issue.go`, with its own refusals to test.
- I-0449 asks for it only "if possible". Its main cause is the listing.

**Why I recommend rather than answer:** whether to widen S-0900 is a change of scope, so it is your call.

**Alternative:** widen S-0900 now (about 30 more minutes, `flai/cmd/issue.go` and the Issues page's checkbox).

Source: design/conventions/work-management.md § When in doubt
```

The outcome, from S-0900's narrative (`wip/archive/agents/S-0900.md` § Decisions):

```text
TH-1397, operator confirmed the orchestrator's recommendation: S-0900 stays to listing. Making a story from a branch issue before its recording story is accepted moves to I-0456, recorded on S-0900's branch; S-0900's Notes say so, and S-0900 still closes I-0449.
```

So the dashboard lists an issue an open story recorded on its branch, but makes no story from it until that story is accepted. Making one sooner is I-0456's to settle, since `flai issue story --story` would write into another agent's live worktree and commit nothing.

Sources: TH-1397, S-0900, I-0449, [I-0456](../issues/I-0456-the-dashboard-cannot-make-a-story-from-an-issue-an-open-story-recorded-on-its.md).
