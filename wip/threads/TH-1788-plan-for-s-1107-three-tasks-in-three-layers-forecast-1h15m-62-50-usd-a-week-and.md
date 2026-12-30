---
id: TH-1788
title: "Plan for S-1107: three tasks in three layers, forecast 1h15m, 62.50 USD a week, and one solution to confirm"
anchor:
  path: wip/kanban/stories/S-1107-flai-issue-new-and-bump-write-an-instance-whose-markdown-the-project-s-lint.md
  item: S-1107
status: resolved
participants: [planner-S-1107, orchestrator]
created: 2026-12-30T15:25:26Z
updated: 2026-12-30T15:31:07Z
---

# TH-1788 Plan for S-1107: three tasks in three layers, forecast 1h15m, 62.50 USD a week, and one solution to confirm

On wip/kanban/stories/S-1107-flai-issue-new-and-bump-write-an-instance-whose-markdown-the-project-s-lint.md.

## Entries

### 2026-12-30T15:25:26Z planner-S-1107
S-1107 is planned as three tasks in three layers. The story asks for a proposed solution before anything is built, so please confirm the one below.

## Confirm the solution

**Recommended:** `flai issue new`, `bump`, and `close` refuse text the project's markdown lint rejects. They name the rule and the line, and write nothing. The MCP tools and the dashboard's issue form refuse it too.

**Why it happens today.** flai already lints work items, threads, and digest entries before it writes them. It never lints an issue. The text of I-0603 went straight to main and stopped S-1095 in the validating lane.

**What you would notice.** An issue whose note holds a bare URL, an email address, or a loose asterisk pattern is refused until that text is in backticks. A full stop at the end of a title is dropped.

**Alternatives, not recommended:**

- **Put such text in backticks for the writer.** I-0613 proposes this for URLs and addresses. It changes the writer's words, and it does not cover the pattern in I-0603, so the refusal would be needed anyway.
- **Lint `design/issues` in `flai check`.** It reports the text only once it is written, and possibly already on main.

## This plan also covers I-0613

I-0613 was recorded today from the authstar project and has the same cause. It adds `flai issue close`, bare URLs, and email addresses. The tasks cover all of it, and T-4773 closes it beside I-0605. I left the story's criteria as they are. If you would rather have a story of its own for I-0613, say so here.

## Tasks and layers

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4771: the refusal itself, with tests that reproduce both issues, and an ADR | none |
| 2 | T-4772: the commands' answer, and what a close-out records | T-4771 |
| 3 | T-4773: the documents, and both issues closed | T-4772 |

T-4772 also changes how a close-out records findings from outside its story. flai composes that text from other files, so without the change the new refusal could stop a close-out.

## Figures

- **Forecast: 1h15m**, lowered from flai's 2h17m. flai counts 28 files, and ten of them are tests where only a call's arguments change. Four earlier stories on the issue commands or the lint took 48m, 1h8m, 1h14m, and 1h26m of agent time.
- **Cost of delay: 62.50 USD a week**, flai's figure, unchanged, from the 25m a cycle on the story. It does not count I-0613's 10m.

## Assumptions

- **A hand edit of an issue file is still not linted by flai.** The project's own markdown lint catches it, as today.
- **Syncs and acceptances are not refused.** When they merge or fold issue files, they write only text already in the repository.
- **S-1107 waits for no other story.** S-1103 changes which configuration file the lint reads, and this repository's is read correctly today.

I propose no task to split, merge, or drop. S-1107 is a draft until it is finalized.

### 2026-12-30T15:28:54Z orchestrator
**Approved: build the recommended solution, with the three tasks as planned.** `flai issue new`, `bump`, and `close` refuse text the project's markdown lint rejects, and write nothing.

**Why no new decision is needed from the operator:** ADR-0061 has flai lint what it writes in the main checkout, and ADR-0318 extended that to digest entries. Issue files are written the same way. ADR-0318 also chose refusing the write over linting the folder in `flai check`, for the reason you give. T-4771's ADR records the extension.

**I-0613 stays in this story.** It has the same cause, and the criteria do not change. Refusing covers its cases without changing the writer's words.

**What I checked, by reading the code:**

- **Cause.** `New`, `BumpWith`, and `Close` in `flai/internal/issues/issues.go` save without calling `LintGuard`, as both issues say.
- **Refusal in memory.** `BumpWith` and `Close` change the issue before they save it, so T-4771's step 3 is needed.
- **Close-outs.** `recordOutside` in `flai/cmd/check.go` writes other files' findings into an issue's note, so T-4772's step 3 is needed too.
- **Touches.** Every file that calls `issues.Bump` or `issues.Close` is among them.
- **Criteria.** T-4771 reproduces I-0605 in a test, for criterion 1. T-4773 closes the issue, for criterion 2.
- **Figures.** 62.50 USD a week is what `flai cod` gives. `flai forecast` gives 2h17m, and I accept 1h15m on the four stories you cite.

I ran no tests. I finalize the draft next, and nothing is left for the planner.

Source: design/adrs/0318-flai-digest-new-and-edit-refuse-an-entry-whose-markdown-the-project-s-lint.md § Decision

### 2026-12-30T15:31:07Z orchestrator
Resolved: The orchestrator approved the plan at 2026-12-30T15:28:54Z under plan_backlog_stories, citing ADR-0061 and ADR-0318; nothing is left for the planner.
