---
title: Continuous improvement
updated: 2026-12-09
status: active
topics: [cli, conventions]
---

# Continuous improvement

`design/issues/` records the friction, defects, blockers, and inefficiencies that agents and operators hit while working, with a count and an average cost per occurrence, so remediation can be prioritised by evidence. Decided in [ADR-0014](../adrs/0014-design-issues.md); the agent-facing rules are in [conventions/continuous-improvement.md](../conventions/continuous-improvement.md).

## Layout

```text
design/issues/
├── README.md              # what the folder is
├── summary.md             # generated table of open issues
└── I-0001-slug.md          # one file per issue
```

## Issue file

```yaml
---
id: I-0001
title: golangci-lint on the host is v1 but the config is v2
class: efficiency          # defect | blocker | efficiency | impression
status: open               # open | closed
count: 3
cost: 5m                   # average wall-clock per occurrence, Go duration
first_reported: 2026-09-15T17:00:00Z
last_reported: 2026-09-15T20:10:00Z
updated: 2026-09-15T20:10:00Z
usage:                     # optional: what strategic agents spent on it
  strategic:
    - kind: analyzer
      seconds: 61
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 1200
          output: 900
          cache_read: 40000
          cache_write: 3000
          cost: 0.25
---

# I-0001 golangci-lint on the host is v1 but the config is v2

## Description
What goes wrong, for whom, and what it costs.

## Instances
### 2026-09-15T17:00:00Z
Story: S-0008.
Where it happened and what was done about it.

### 2026-09-15T20:10:00Z
Report: design/analysis/2026-09-15-bottlenecks.md.
Occurred again.

## Impact
Evidence for the figures below, in any words.

- revenue_per_week: 1200
- penalty_per_week: 300
- time_lost_per_cycle: 4h

## Remediation
Proposed fix. Closed issues say what closed them.

Found by the analysis in [2026-09-15-bottlenecks.md](../analysis/2026-09-15-bottlenecks.md).

Story S-0009 remediates this issue, created from it at 2026-09-16T09:00:00Z.
```

`## Impact` is optional. `flai issue new` and `flai issue bump` write it from their impact flags (S-0224): `--revenue-per-week` and `--penalty-per-week`, each an amount of zero or more in `planning.currency`, `--time-lost-per-cycle`, a Go duration longer than zero, and `--evidence`, the words behind them. The section holds the evidence, then one `- key: value` line per figure, and is added before `## Remediation`. A bump replaces the figures it gives, keeps the others, and adds evidence the section does not hold already. A figure that does not parse is refused and nothing is written. `flai issue story` reads the section back: a line `revenue_per_week: <amount>`, `penalty_per_week: <amount>`, or `time_lost_per_cycle: <duration>`, as a list item or not, gives a cost of delay input. The first value of each key that parses is used. Every other line is evidence and is not read.

An issue names the analysis reports that found it (S-0224). `--report design/analysis/<file>.md`, on `flai issue new` or `bump`, puts a `Report: <path>.` line in the instance it records and adds `Found by the analysis in [<file>](../analysis/<file>).` to `## Remediation`, once per report, adding the section when the issue has none. The path is from the project root and must be a markdown file under `design/analysis/` other than its `README.md`; any other is refused and nothing is written. The report need not be written yet, since the analyzer files its issues while it writes it.

`usage` is optional and carries `strategic` alone: one entry per strategic role, its `kind` the role's name, in the shape an item's has ([ADR-0083](../adrs/0083-a-planner-activity-s-usage-is-charged-to-the-item-it-planned-and-the-items.md)), and no agents' figures of its own (S-0227, [ADR-0100](../adrs/0100-an-analyzer-activity-s-usage-is-charged-evenly-to-the-issues-it-names-under.md)). flai writes it; an issue without it has no `usage` key. An analyzer activity's usage is split evenly between the issues it names and added under each one's `analyzer` entry: at the end of an analyzer run, the issues, open or closed, that name the report it wrote, by an instance's `Report:` line or a Remediation link; through `activity_log`, the issues the call names. An activity that names no issue is left in the analyzer's project strategic total ([strategic-agents.md](strategic-agents.md#what-the-analyzers-run-costs-s-0227)). Since S-0425 ([ADR-0249](../adrs/0249-strategic-usage-is-per-role-a-role-s-activity-is-charged-by-its-role-file-s.md)) any role whose file names the `issues` rule in `charge` is charged the same way, under its own name.

| Class | Meaning |
|-------|---------|
| `defect` | Something is wrong and produced a wrong result |
| `blocker` | Progress stopped until someone acted |
| `efficiency` | It works but costs time every occurrence |
| `impression` | A suspected problem without a measured instance yet |

## Summary

`summary.md` is a table of open issues: ID, class, title, count, average cost per occurrence, total cost (count times average), last reported. Sorted by total cost descending so the most expensive friction is first. Every `flai issue` command regenerates it, and `flai prime` prints it after the conventions when anything is open. No one edits it by hand. `flai check` compares it with what the issue files render, its `updated:` line left out, and warns with `issues.summary` when they differ or the file is missing; `flai check --fix` rewrites it, as `flai issue summary` does ([ADR-0228](../adrs/0228-flai-generates-the-adr-index-from-the-adr-files-and-checks-the-issues-summary.md) §3).

The file is generated and committed, so two stories that each record or close an issue both change it, and git cannot merge them ([I-0074](../issues/I-0074-two-stories-that-each-record-or-close-an-issue-always-conflict-in-design-issues-summary-md-whose-updated-line-both-rewrite.md)). Sync and acceptance regenerate it rather than merge it ([ADR-0098](../adrs/0098-flai-stream-sync-and-flai-accept-regenerate-design-issues-summary-md-when-a.md)). When the rebase `flai stream sync` or `flai accept` runs stops on `summary.md` alone, flai writes it again from the issue files in the worktree, stages it, and continues; its `updated:` line is then the time of the sync. A later commit that adds an issue file replays cleanly over the file written at the stop, so once such a rebase finishes, flai writes every generated file again from the files at the branch's head and commits those that differ from the head's as `docs: [S-nnnn] write the generated files again at the branch's head`; the merge queue's batch rebase does the same ([ADR-0286](../adrs/0286-a-rebase-that-wrote-a-generated-file-again-at-a-stop-writes-every-generated.md), [I-0266](../issues/I-0266-flai-check-finds-issues-summary-outside-the-story-at-close-out.md)). When other paths conflict too, the rebase stops for the agent as for any conflict, `summary.md` among the paths, and `flai issue summary` in the worktree writes it once the others are resolved. The trial merge between open story branches leaves the file out, so no conflict is told over it.

Two branches can also record the same occurrence twice, since `flai issue new` and `bump` look for an open issue of the title only in the story's own checkout ([I-0112](../issues/I-0112-flai-verify-record-issues-opens-an-issue-on-the-story-branch-that-another-branch-opened-under-the-same-title-meanwhile.md)). The same rebase, in `flai stream sync`, the sync `flai task done` runs, and `flai accept`, resolves both ways it happens ([ADR-0126](../adrs/0126-a-rebase-of-a-story-branch-merges-an-issue-file-both-sides-changed-by-its.md), refining ADR-0085 and ADR-0098):

- **Merge.** When the rebase stops on an issue file both sides changed, as two branches that bump one issue do (I-0092), flai merges it: the base's instances, then each instance either side added, in timestamp order. The counts add up, the average cost covers every occurrence, and `last_reported` and `updated` take the later. When both sides moved `first_reported`, it takes the earlier, since a bump only moves it earlier ([ADR-0336](../adrs/0336-an-issue-merge-takes-the-earlier-first-reported-when-both-sides-moved-it-and.md)). Every other field comes from the side that changed it, and so does the rest of the body, which, when both sides changed it, is merged by sections, main's added lines first ([ADR-0356](../adrs/0356-an-issue-merge-merges-the-body-before-or-after-an-issue-s-instances-by-sections.md)). When both sides changed a field differently, or the same words of the body, flai merges nothing and the stop is left for the agent. What the agent resolves is what the branch keeps: since S-0868 flai does not check a rebased branch for main's lines it removes ([ADR-0339](../adrs/0339-flai-no-longer-records-warns-of-or-blocks-on-a-rebased-story-branch-s-removal.md)). A stop on merged issue files and `summary.md` alone is continued, with `summary.md` written again after the merge. The trial merge leaves those issue files out of a pair's conflicts, as it leaves out `summary.md`.
- **Fold.** Once the rebase is clean, each open issue the branch added whose title an open issue on the main branch also has is folded into that issue. Its instances, count, and cost move in, and the branch's file is deleted. flai writes `summary.md` again and commits the fold on the branch as `docs: [S-nnnn] fold I-x into I-y`. A closed issue is never folded into: an occurrence after the main branch closed it stays an issue of its own.

The sync's report and `flai stream sync --json` name each issue merged and each folded, with the issue it went into.

## Cadence

- Record an occurrence when it happens, not at the end of the story.
- Each instance names the story it was recorded for, in a `Story: S-nnnn.` line under its heading (S-0198). `flai issue new` and `bump` take it from `--story`, else `FLAI_STORY`, else `FLAI_AGENT` of the form `agent-S-nnnn`, else the `story/S-nnnn` branch checked out; outside a story the instance names none. `flai issue list --story S-nnnn` lists a story's issues. Issues live under the checkout's `design/`, so a story's own issues are committed on its branch and are in its worktree, not the main checkout, until it is accepted; `--story` reads them there. So that two stories worked at once do not take the same number, `flai issue new` numbers one past the highest issue on the main branch, in the main checkout, in every story worktree, committed or not, and on every story branch (S-0252).
- Recording from a story is one call (S-0275). In the story's worktree, `flai issue new`, `bump`, or `close` with `--commit`, or the MCP tool `issue_new`, `issue_bump`, or `issue_close` with `commit`, writes the issue, commits the issue's file and `summary.md` and nothing else on `story/S-nnnn` as `docs: [S-nnnn] record|bump|close I-nnnn <title>`, and adds them to the story's touches. The agent runs no `git add`, `git commit`, or `flai touches` after it. Off the story's branch, with no story, or mid-rebase it refuses and writes nothing. `flai adr new --commit` and the MCP tool `adr_new` with `commit` do the same for an ADR. The details are in [flai-cli.md](flai-cli.md#commands).
- The dashboard records through the host channel's `issue.new`, `issue.bump`, and `issue.close` (S-0275). They run the commands in the main checkout with `--autocommit`, which commits the issue's file and `summary.md` there on their own as `docs: record|bump|close I-nnnn <title>`, unless `dashboard.autocommit` is false, and widens no story's touches. An occurrence filed from the dashboard against a story names it in its instance but is committed on the main branch, not the story's.
- `flai issue new --report` records an analysis report's finding without counting it twice (S-0224). When an open issue has exactly the title given, flai bumps it, with the report, the impact, and the note, rather than open a second; when an instance of it already names that report, it leaves the issue as it is. The output says which it did, and `--json` gives it as `outcome`: `opened`, `bumped`, or `already recorded`. Without `--report`, `flai issue new` always opens a new issue. A finding the analyzer judges the same as an open issue under another title it bumps by ID with `flai issue bump <id> --report`. The MCP tools `issue_new` and `issue_bump` do the same as the commands, and write the issue in the recording story's worktree when it has one, else in the project; they regenerate `summary.md` and commit nothing unless given `commit`. How the analyzer uses them is in [strategic-agents.md](strategic-agents.md#how-the-analyzer-files-its-findings-s-0224).
- The analyzer's cadence is a formula (S-0424). The template's `analysis-cadence` formula, `design/workflows/formulas/analysis-cadence.md`, takes `focus`, empty for all three. Its first step runs the analyzer with it; its second runs `flai issue list --report latest --json` in the main checkout, which lists the open issues with an instance naming the newest report under `design/analysis/` (`--all` adds closed ones, and `--report` also takes a report's path). The instance's agent writes those issues in its Notes, and the operator chooses at its acceptance which become stories, as below. `analysis.formula` in `system-flow.yaml` has the analysis schedule make that formula's instance in place of starting the analyzer; `flai formula run analysis-cadence --input focus=<focus> --ready` makes one by hand ([strategic-agents.md](strategic-agents.md#the-analysis-schedule)).
- flai itself records the findings a story's close-out meets outside the story (S-0249, [ADR-0085](../adrs/0085-a-close-out-s-flai-check-reports-findings-outside-the-story-as-notes-and.md)). `scripts/close-out.sh` runs `flai check --strict --story S-nnnn --record-issues`, through `scripts/check.sh`: a finding outside the story is a note that does not stop the close-out, and each rule's are recorded in the open issue titled ``flai check finds `<rule>` outside the story at close-out``, opened with class `efficiency` when none is open and bumped otherwise, with an instance naming the story and the findings. The same story and findings are recorded once, so a rerun does not inflate the count. A `wip.overlap` is never recorded (S-0279, [ADR-0115](../adrs/0115-a-close-out-records-no-wip-overlap-and-notes-only-an-overlap-naming-its-story.md)): the close-out notes only one that names its story, and the pull hold, the `overlapped` change, and the trial merge report it to the agents who can act. Nor is an `item.archive` (S-0280, [ADR-0122](../adrs/0122-a-close-out-records-no-item-archive-and-a-check-scoped-to-a-story-leaves-out.md)): the scoped check leaves out every one outside the story, since a done or cancelled item waits for the operator's `flai archive` in the main checkout, which no story branch clears, and the main checkout's own check still warns on it. Nor is a `board.wip-limit` (S-0348, [ADR-0133](../adrs/0133-a-close-out-records-no-board-wip-limit-and-a-check-scoped-to-a-story-leaves-out.md)): the scoped check leaves out every one outside the story, since the board counts the main checkout's stories, which no story branch changes, and only the operator's acceptances, cancellations, or a raised limit clear it; the main checkout's own check still reports it, and its `--strict` still fails on ready or in-progress over its limit. Nor is an `issues.no-story` (S-0365, [ADR-0136](../adrs/0136-a-close-out-records-no-issues-no-story-and-a-check-scoped-to-a-story-leaves-out.md)): the scoped check leaves out every one outside the story, since it names an open issue the story did not touch, and only the operator's choice of a story for that issue clears it, at acceptance on a story's review page, which lists every open issue no open story links; one on an issue file the story changes stays inside, and the main checkout's own check still warns on every one. Nor is a `threads.archived` (S-0366, [ADR-0137](../adrs/0137-a-close-out-records-no-threads-archived-and-a-check-scoped-to-a-story-leaves.md)): the scoped check leaves out every one outside the story, since it names an open or answered thread on an archived item the story did not touch, and only the operator or the thread's opener clears it, with `flai thread resolve` in the main checkout, where threads are written and no story branch reaches; one on a thread anchored on the story or one of its tasks stays inside, and the main checkout's own check still warns on every one. Nor is a markdown finding on the narrative of another story not yet done or cancelled (S-0318, [ADR-0123](../adrs/0123-a-close-out-records-no-markdown-finding-on-another-open-story-s-narrative-and-a.md)): the scoped check leaves out every one, since that story's agent is still editing the narrative by hand and its own close-out checks it and stops on it. Nor is a `narrative.state` finding on such a narrative, a `## Current state` or `## Next steps` still the template's placeholder because the story has just started (S-0323, [ADR-0125](../adrs/0125-a-close-out-records-no-narrative-state-finding-on-another-open-story-s.md)): only that story's agent writes them, and its close-out's `narrative` step stops on them. Nor is a `narrative.missing` outside the story, another story in progress or in review with no narrative, as when the operator moves a story to in progress with `flai move`, which opens none (S-0555, [ADR-0256](../adrs/0256-a-close-out-records-no-narrative-missing-and-a-check-scoped-to-a-story-leaves.md)): only that story's agent or the operator opens it, with `flai stream open` on that story, and the main checkout's own check still reports it. Nor is an `item.blocked-closed` outside the story, a done or cancelled item, archived ones included, whose blocked interval was left open at its close, as a hand edit of front matter or an older flai can leave it (S-0761, [ADR-0296](../adrs/0296-a-close-out-records-no-item-blocked-closed-and-a-check-scoped-to-a-story-leaves.md)): only `flai unblock` on that item closes it, in the main checkout, where work items are written and no story branch reaches; one on the story's own item or one of its tasks stays inside, and the main checkout's own check still reports it. Nor is a `story.unaccepted` outside the story, a done story never accepted, or one whose `story/S-nnnn` branch still exists unmerged, as an older flai, a hand acceptance, or a test whose git reached a real repository can leave it (S-0781, [ADR-0299](../adrs/0299-a-close-out-records-no-story-unaccepted-and-a-check-scoped-to-a-story-leaves.md)): only `flai accept`, or the operator's merge or deletion of the branch, clears it, in the main checkout, where work items are written and the story's refs live and no story branch reaches; a story at its close-out is in progress, so its own item never carries one, one on an item file the story's branch changes stays inside, and the main checkout's own check still reports it. A markdown finding anywhere else outside the story, on a thread, a task, an archived narrative, or a done or cancelled story's narrative, is still recorded, since no later close-out checks it and it shows a gap in flai's own wip lint. The issue is written in the story's worktree and committed by the close-out, so it reaches the main branch with the story. The operator sees per rule how often, and in which stories, close-outs meet findings that are not theirs; the title is how flai finds the issue again, so renaming or closing it starts a new one.
- A story links an issue when its body names the issue's ID. That link is what ties them: `flai issue list --json` gives each issue's `stories` and `story`, the open story that links it. The line `flai issue story` adds to the issue's Remediation section is for a reader of the issue; flai does not link by it.
- The story's agent makes no story for an issue. The operator chooses at acceptance (decided 2026-10-02, replacing the summary presented at an epic's end; refined on TH-0074): a story's review page lists the open issues it recorded or bumped, checked, then every other open issue no open story links, unchecked. With any checked, Accept reads `Accept and Create Stories`; once the acceptance succeeds, a backlog story is made, and committed, for each checked issue, and none when it fails. The page names each story made and each issue refused.
- `flai issue story I-nnnn [--epic] [--story]`, or the MCP tool `issue_story`, makes that story: the issue's title; nature `remediation` for a `defect` or `blocker`, `improvement` for `efficiency` or `impression`; a goal that links the issue's document and carries its `## Remediation` text as the recommended solution, or asks for one; and a last criterion closing the issue with `flai issue close`. When the issue names analysis reports, in its instances' `Report:` lines or its Remediation's `Found by the analysis in` links, the goal links each from the story's file, "which the analysis in [<file>](…) found", the Notes say that the analyzer found the issue, and the report links are left out of the solution text (S-0224). A closed issue, or one an open story links, is refused. An agent runs it when the operator asks, or for an issue `flai check` warns about.
- That story is a draft (`draft: true`, S-0203, [ADR-0074](../adrs/0074-work-items-carry-planning-data-a-story-s-draft-flag-an-epic-s-or-story-s-cost.md)): an agent's words until the operator finalizes it, so it cannot go to ready before. It carries the cost of delay inputs the issue gives, in `cost_of_delay.inputs` with `by: flai` and `at` the time it was made:
  - `time_lost_per_cycle` is the issue's `cost` × `count` ÷ the cycles of `planning.cycle` (default `168h`) since `first_reported`, to a tenth and at least one, rounded to the minute (to the second under a minute). A `cost` that is not a duration longer than zero, or a `first_reported` that is not a timestamp (counted as one cycle), is said in the Notes.
  - `revenue_per_week`, `penalty_per_week`, and `time_lost_per_cycle` from the issue's `## Impact`, as the analyzer's `flai issue new` and `bump` wrote them, a bump's figure in place of the one it replaced. An Impact time lost takes precedence over the derived one. A value that does not parse is left out.
  - With no inputs, the story has no `cost_of_delay`. Its `## Notes` say how each input was set and what was left out.
- It carries the issue's strategic usage (S-0227): each of the issue's `usage.strategic` entries is charged to the story under its kind, and to every item above it, up to its epic, as a planner's charge is summed, and its Notes say what was carried. The issue keeps its own entries. `flai stats` counts them once: on the issue until a story is made from it, as the line below names it, then on the story ([metrics.md](metrics.md#strategic-usage)). A story that merely links the issue carries nothing.
- The issue's `## Remediation` then gets a last paragraph, `Story S-nnnn remediates this issue, created from it at <ts>.`, and its `updated` is set; the section is added when the issue has none. The story is named by ID, because its file moves to `wip/archive/` on acceptance. With `--autocommit` the issue is committed with the story and its epic, so the dashboard's acceptance flow leaves nothing uncommitted; with `--story` the issue is in that story's worktree and is that story's to commit. MCP `issue_story` commits neither.
- A story made from an issue the main checkout still holds uncommitted gets it on its branch at its start (S-0911, [ADR-0352](../adrs/0352-flai-story-start-and-flai-stream-open-commit-the-main-checkout-s-uncommitted.md), I-0427). When `flai story start`, `flai stream open`, or `flai serve`'s container launch cuts the story's branch new from the main branch, and an issue in the main checkout whose `## Remediation` names the story as made from it is untracked or changed there, flai first commits every uncommitted path of the main checkout's issues folder, the issue files and `summary.md` together and nothing else, on the main branch as `chore: [S-nnnn] commit the issues it remediates before its branch is cut`. The story's agent then closes the issue in its worktree with `flai issue close --commit`, as for any issue, and the remediation line is in the branch's base. A commit that fails is a warning and the branch is cut as before; the agent then closes the issue in the main checkout without `--commit`, and the next acceptance commits it ([ADR-0248](../adrs/0248-every-acceptance-commits-the-main-checkout-s-uncommitted-files-under-wip-design.md)).
- `flai check` warns with `issues.no-story` about an open issue first reported longer ago than `issues.story_after` in `system-flow.yaml` (a Go duration, `168h` when unset, `0` turns it off) that no open story links. Age, rather than the recording story, finds the issues from before instances named their story.
- Remediation is a story with nature `remediation` or `improvement` that closes the issue.

## Metrics

Issue counts and costs are inputs to the process-improvement loop in [workflow.md](workflow.md) alongside the flow metrics: they show where time goes outside the value stream.
