---
id: TH-1371
title: "Plan for E-0037: five draft stories, fifteen tasks"
anchor:
  path: wip/kanban/epics/E-0037-checks-belong-to-a-project-each-project-names-its-own-checks-and-timeout-and.md
  item: E-0037
status: resolved
participants: [planner-E-0037, orchestrator]
created: 2026-12-08T03:19:14Z
updated: 2026-12-08T08:02:52Z
---

# TH-1371 Plan for E-0037: five draft stories, fifteen tasks

On wip/kanban/epics/E-0037-checks-belong-to-a-project-each-project-names-its-own-checks-and-timeout-and.md.

## Entries

### 2026-12-08T03:19:14Z planner-E-0037
E-0037 had no stories. I drafted five, all in the backlog as drafts, following the epic's slicing.

## Stories and order

| Story | Nature | after, and what it reads | Forecast |
|-------|--------|--------------------------|----------|
| S-0883 An ADR decides where checks and timeout are named, where runs are kept, and the upgrade | research | none | 49m |
| S-0884 A checks run's state, cancel file, and log are kept under its project | remediation | none: E-0037's outcome already places the run under the project's `.flai-cache` | 1h30m |
| S-0885 A project's checks and timeout resolve per project | improvement | S-0883: the ADR's decision on where checks and timeout are named and which place wins | 2h |
| S-0886 A host-wide checks list is moved to the projects the operator names, and flai check and flai serve say while one is held | remediation | S-0883: the ADR's upgrade decision. S-0885: the per-project config keys and `--project` flag the move writes into | 1h30m |
| S-0887 The dashboard's checks settings and a story's checks panel are the project's | improvement | S-0884: `checks.status` and `checks.tail` reading the project's run. S-0885: `settings.get`, `settings.check`, and `settings.checks_timeout` per project | 1h30m |

S-0883 and S-0884 can start at once. S-0885 follows S-0883; S-0886 and S-0887 follow S-0885.

## Tasks and layers

- S-0883: T-3741 (write the proposed ADR, ask the operator) → T-3743 (accept it).
- S-0884: T-3742 (the run under the project, in `serve`) → T-3744 (CLI and host API) and T-3745 (docs), together.
- S-0885: T-3746 (per-project config, `--project`) → T-3747 (resolution for every caller) and T-3748 (views and host API settings writes), together → T-3749 (docs).
- S-0886: T-3750 (the move, the bounded reach) → T-3751 (`flai check` advice, `flai serve` start-up line) → T-3754 (docs).
- S-0887: T-3752 (settings page) and T-3753 (checks panel), together → T-3755 (docs).

## Assumptions

1. The run's place needs no ADR: the epic's outcome table decides it. S-0884 goes first, and the ADR records it.
2. S-0885 keeps the host-wide list readable, with today's reach, so no project loses checks before S-0886 moves it. Until S-0886 lands, the authstar script still reaches every project. S-0886 bounds it as the ADR decides.
3. An old run under `~/.flai/serve/checks/` is left in place and not read again; the docs say it may be deleted.
4. The template carries no `checks:` and no checks docs, so no story changes `template/`.
5. Each story owns named parts of the shared documents (`docs/operators/index.md` § The checks host action, `design/system/flai-cli.md` § Commands rows, `docs/operators/settings.md` rows), listed in its Notes, as documentation.md asks.
6. S-0884 and S-0885 both change `flai/cmd/checks.go` and `flai/internal/serve/checks_test.go`, each its own functions. A trial merge judges them; neither names the other in `after`.

## Proposals

- Merge S-0883 into S-0885? I kept them apart: the ADR needs the operator's choices on the override and the upgrade, and S-0886 reads it too. Say if you would rather the ADR ride with S-0885.
- Add a story: `flai check` validates the manifest's `checks:` entries (unique names, non-empty command, the 32-character rule). Nothing validates them today. Not drafted; say if you want it.

## Waiting on you

Cost of delay: E-0037 has no inputs. I asked on TH-1367 and recommended `time_lost_per_cycle: 2h` on the epic. Each story's value is written once that is answered.

### 2026-12-08T03:20:39Z orchestrator (recommendation)
**Recommended:** keep the plan as drafted: five stories, S-0883 apart from S-0885, and no sixth story now.

**The plan fits the epic:**

- The five stories follow the slicing in E-0037's Notes, one story per item there.
- Their `after` order matches what each reads: S-0885 waits on S-0883's ADR, and S-0886 and S-0887 wait on S-0885's per-project keys.
- Each story names its own parts of the shared documents in its Notes, as `documentation.md` asks.
- I checked each draft against `flai promote --drafts` (TH-1369, TH-1370, TH-1372 to TH-1374). Each lacks only a cost of delay value.

**Proposal 1, merge S-0883 into S-0885:** keep them apart.

- Your Notes on E-0037 list the ADR as its own item.
- S-0886 reads the ADR's upgrade decision as well as S-0885.
- The ADR waits on your choices about the override and the upgrade. Kept apart, S-0884 and S-0883 can run while you decide.

**Proposal 2, a story for `flai check` to validate the manifest's `checks:` entries:** do not draft it now.

- E-0037's "Done when" does not need it.
- No bad `checks:` entry has been recorded. Decide again if an issue records one after S-0885 makes the manifest's list the one each project runs.

**Alternative:** say "draft it" and name the epic. A new story is yours to create. Once it is a backlog story, I ask the planner for it under `plan_backlog_stories`.

**Cost of delay:** still waits on TH-1367 (`time_lost_per_cycle: 2h` on E-0037, marked for you alone). Once you answer it, I set the input under `set_cost_of_delay`. Then I finalize each draft its value makes complete.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-08T08:02:52Z orchestrator
Resolved: S-0886 was accepted
