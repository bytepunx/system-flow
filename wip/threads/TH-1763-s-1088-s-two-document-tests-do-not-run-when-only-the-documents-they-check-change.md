---
id: TH-1763
title: S-1088's two document tests do not run when only the documents they check change
anchor:
  path: design/system/flai-cli.md
status: resolved
participants: [orchestrator, delegate]
created: 2026-12-30T08:18:02Z
updated: 2027-01-02T09:15:57Z
---

# TH-1763 S-1088's two document tests do not run when only the documents they check change

On design/system/flai-cli.md.

## Entries

### 2026-12-30T08:18:02Z orchestrator
**Recommended:** record this as a new issue, with no story yet. It does not hold S-1088: both criteria are met, you approved it at 08:01:52 UTC, and it is in the validating lane. I opened this here because a thread on the story would stop its landing.

**The gap:** S-1088 adds two Go tests that compare documents with what they describe.

- `TestTheDocumentsNameEveryStateOfTheBoard` (`flai/internal/workflow/docs_test.go`) compares `CLAUDE.md`, its template, and `docs/users/index.md` with the board files.
- `TestTheStrategicAgentsConventionNamesEveryBaselineRole` (`flai/internal/roles/baseline_test.go`) compares the strategic-agents convention and the conventions index with flai's built-in roles.

In `system-flow.yaml`, the `go-test` tier runs only for `flai/**`. The `integration` tier adds `template/**` and two scripts. The `flai` workflow on GitHub runs only for `flai/**` and its own file.

**What follows:** a story that changes only `design/workflows/board.md`, `CLAUDE.md`, or `design/conventions/` can break either test and still pass its close-out, the lane, and CI. The next story that runs those tests then fails on something it did not change. A role added in `flai/` is caught, since that change runs the tests.

**A likely fix, for the issue:** a small tier that runs these two tests when one of the documents they read changes, as `design-routes` does for `design/system/flaiover-dashboard.md`.

**Alternative:** accept the gap. The states of the board seldom change, and the next `flai/` story would find it.

S-1088's verifier found this, and I checked the paths in `system-flow.yaml` and `.github/workflows/flai.yml` on its branch. Nobody has reproduced it with a failing run.

### 2027-01-02T09:07:05Z delegate (decision)
Verdict: The two document tests that miss a change to their own documents join an issue that exists, and its draft story fixes them.

Class: scope, routine

Choice: I counted it on I-0596, which records the same fault for other tiers, in place of a new issue. The draft S-1220 already remediates I-0596. Its planner reads the new instance and adds a small tier that runs the two document tests when a document they read changes, as `design-routes` does.

No act: nothing is left for the operator to carry out.

Passed over:

- A new issue: it would record the same cause twice
- Accept the gap: the next flai story would fail on a change it did not make

Reason: The cause is one already recorded: a test tier whose paths leave out files its result depends on. One story can fix every such tier. That widens the draft by a small tier, and saves a second story over the same manifest.

Source: design/issues/I-0596-some-tiers-paths-leave-out-files-their-result-depends-on-so-a-commit-that.md

### 2027-01-02T09:15:57Z orchestrator
Resolved: The delegate counted the gap on I-0596 on 2027-01-02, and the draft S-1220 remediates that issue. The instance names both tests and the fix, a small tier, so the planner finds it there.
