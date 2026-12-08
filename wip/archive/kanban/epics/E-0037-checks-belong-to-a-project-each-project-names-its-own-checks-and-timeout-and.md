---
id: E-0037
type: epic
nature: improvement
title: "Checks belong to a project: each project names its own checks and timeout and keeps its own runs, and nothing set for one project reaches another's stories"
status: done
owner: alex
created: 2026-12-08T03:04:20Z
updated: 2026-12-08T08:02:52Z
transitions:
  - to: ready
    at: 2026-12-08T03:43:07Z
    by: alex
  - to: in-progress
    at: 2026-12-08T03:43:13Z
    by: agent-S-0883
  - to: review
    at: 2026-12-08T08:01:24Z
    by: agent-S-0886
  - to: done
    at: 2026-12-08T08:02:52Z
    by: orchestrator
tags: [cli, dashboard]
topics: [checks, kluster, configuration]
usage:
  source: sum
  seconds: 13563
  estimated: true
  priced_by: estimate
  turns:
    - day: 2026-12-08
      ceremony: 13
      test_runs: 1
      work: 209
  models:
    - model: claude-haiku-5-5
      input: 46
      output: 15428
      cache_read: 1424861
      cache_write: 98446
      cost: 0.0343
    - model: claude-opus-5-5
      input: 1432
      output: 340976
      cache_read: 94950087
      cache_write: 4043293
      cost: 49.7617
  strategic:
    - kind: planner
      seconds: 2320
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 74
          output: 55584
          cache_read: 3365673
          cache_write: 159749
          cost: 0.3028
        - model: claude-opus-5-5
          input: 246
          output: 67693
          cache_read: 33015548
          cache_write: 327425
          cost: 10.5774
    - kind: orchestrator
      seconds: 504
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 160
          output: 1340
          cache_read: 4997649
          cache_write: 925522
          cost: 1.9589
        - model: claude-sonnet-5-5
          input: 26
          output: 255
          cache_read: 215919
          cache_write: 153313
          cost: 0.3076
---
# E-0037 Checks belong to a project: each project names its own checks and timeout and keeps its own runs, and nothing set for one project reaches another's stories

## Outcome

A project's checks are that project's. The commands a story is checked with, how long a run may take, and the runs themselves, their status, cancel file, and log, are kept per project, so two projects served by one `flai serve` never run, read, or overwrite each other's. The `checks` host action is per project already (`host_actions.checks` lists project roots); everything else about checks is still host-wide, from S-0082 and [ADR-0029](../../../design/adrs/0029-the-dashboard-reaches-a-project-only-through-flai-on-the-host.md).

What is host-wide today, and where it goes:

| Today | Where | After |
|-------|-------|-------|
| The named commands, `checks.commands` in the host configuration, set with `flai serve checks set` | `flai/internal/config/config.go` `ChecksConfig`, `flai/cmd/serve_checks.go` | Named per project. The manifest's `checks:` is the project's list; a host-local override, if the ADR keeps one, is keyed by the project, as `host_actions` are |
| The host's list wins over every manifest's `checks:` (`serve.ResolveChecks`) | `flai/internal/serve/checks_config.go` | A project's override reaches that project only; a project with none runs its manifest's `checks:` |
| The timeout, `checks.timeout_minutes` | host configuration | Per project, beside its commands |
| The run state and logs, `serve/checks/<story>.json`, `<story>.cancel`, and `<story>-<time>.log` beside the host configuration | `flai/internal/serve/checks.go` (`Dir.checksState`, `checksCancel`) | Under the project, keyed by project and story, as the close-out's and the merge queue's state already are under its `.flai-cache` |
| `flai serve checks set\|timeout\|clear\|show`, the dashboard's checks settings, `checks.status`, `checks.tail`, and the kluster pass's `checksConfigOf` read the one host list | `flai/cmd`, `flai/internal/serve`, `flaiover/src` | Each reads and writes the project it acts for |

Why it matters now:

- The host's list today names authstar's `integration/scripts/scenario-golden-path.sh`. Since a host list wins over every manifest, every project with the `checks` action on (system-flow, blog, might-of-math, broadkeep, and the rest) is checked with authstar's script, which none of them has.
- Run state is keyed by story ID alone. `S-0007` in two projects shares one `S-0007.json` and one cancel file, so one project's run reads as the other's, a cancel in one stops the other, and the dashboard shows the wrong log.

Done when two projects on one host, each with a story `S-0007` and different checks and timeouts, each run their own checks within their own timeout, show their own status and log on the dashboard and through `flai checks status`, cancel only their own run, and changing one project's checks changes nothing in the other; and a host whose configuration still holds the old host-wide list is told what became of it on upgrade, with no project silently losing or gaining checks.

## Stories
- S-0883 An ADR decides where a project's checks and timeout are named, where its runs are kept, and what becomes of a host-wide list on upgrade
- S-0884 A checks run's state, cancel file, and log are kept under its project, so a story ID two projects share no longer shares a run
- S-0885 A project's checks and timeout resolve per project, so flai checks run, the review pass, the kluster pass, and flai serve checks act on that project's own
- S-0886 A host-wide checks list is moved to the projects the operator names, and flai check and flai serve say while a host still holds one
- S-0887 The dashboard's checks settings and a story's checks panel show and change the project's own checks, timeout, and run

## Notes

To be drafted by the planner. The slicing proposed:

- An ADR decides where a project's checks are named (the manifest's `checks:` alone, or that and a host-local per-project override), where the timeout and the run state live, and what becomes of an existing host-wide list on upgrade (moved to the projects the operator names, or kept as a warned fallback until moved); it refines ADR-0029 and S-0082's design
- A checks run's state, cancel file, and logs are kept per project, so a story ID shared by two projects no longer shares a run (remediation; can go first)
- The commands and the timeout resolve per project: `ResolveChecks`, `flai checks run`, the review pass, and the kluster pass's `checksConfigOf` read the project's own, and `flai serve checks` takes the project it acts on
- The existing host-wide list is migrated as the ADR decides, and `flai check` or `flai serve` says when a host still holds one
- The host API's checks methods, the dashboard's checks settings page, and a story's checks panel read and write the project's own checks
- `design/system/flai-cli.md`, `design/system/kluster.md`, `docs/operators/settings.md`, `docs/users/flai.md`, and the template follow in each story that changes what they describe
- 2026-12-08T03:43:07Z: moved to ready: follows S-0883, which moved to ready
- 2026-12-08T03:43:13Z: moved to in-progress: follows S-0883, which moved to in-progress
- 2026-12-08T08:01:24Z: moved to review: follows S-0886, which moved to review
- 2026-12-08T08:02:52Z: moved to done: follows S-0886, which moved to done
