---
id: S-0883
type: story
nature: research
title: An ADR decides where a project's checks and timeout are named, where its runs are kept, and what becomes of a host-wide list on upgrade
status: in-progress
parent: E-0037
owner: alex
created: 2026-12-08T03:13:17Z
updated: 2026-12-08T03:47:52Z
transitions:
  - to: ready
    at: 2026-12-08T03:43:07Z
    by: alex
  - to: in-progress
    at: 2026-12-08T03:43:13Z
    by: agent-S-0883
blocked:
  - from: 2026-12-08T03:47:52Z
    reason: awaiting the operator on TH-1375
tags: [flai]
topics: [checks, configuration]
touches: [design/adrs, design/adrs/README.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 281
  priced_by: harness
  turns:
    - day: 2026-12-08
      ceremony: 2
      work: 14
  models:
    - model: claude-haiku-5-5
      input: 46
      output: 15428
      cache_read: 1424861
      cache_write: 98446
      cost: 0.0343
    - model: claude-opus-5-5
      input: 36
      output: 16668
      cache_read: 2835049
      cache_write: 251995
      cost: 2.9165
  strategic:
    - kind: orchestrator
      seconds: 52
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 24
          output: 156
          cache_read: 709492
          cache_write: 127898
          cost: 0.2767
forecast:
  duration: 49m
  delivery: 2026-12-08T07:33:00Z
  basis: "flai forecast's 49m (median 482 s per unit over 4 done small-band research stories on claude-opus-5-5, size 6), kept: one ADR and one thread; the operator's answer is waiting time, not agent time"
  by: planner-E-0037
  at: 2026-12-08T03:17:25Z
finalized:
  by: alex
  at: 2026-12-08T03:42:37Z
---
# S-0883 An ADR decides where a project's checks and timeout are named, where its runs are kept, and what becomes of a host-wide list on upgrade

## Goal

An accepted ADR says, for E-0037, how a project's checks belong to that project:

- where its checks are named: the manifest's `checks:` alone, or that and a host-local override keyed by the project's root, as `host_actions` and `agent.projects` are keyed;
- where its timeout is named, beside its commands;
- where a run's state, cancel file, and log are kept: under the project's `.flai-cache`, keyed by project and story, as the close-out's and the merge queue's state are;
- what becomes of a host configuration that still holds the host-wide `checks.commands` and `checks.timeout_minutes` on upgrade: moved to the projects the operator names, or kept as a warned fallback until moved, so that no project silently loses or gains checks.

It refines [ADR-0029](../../../design/adrs/0029-the-dashboard-reaches-a-project-only-through-flai-on-the-host.md)'s host action for checks and S-0082's design. The stories of E-0037 that change the commands, the timeout, and the upgrade build on it.

## Acceptance criteria

- [ ] An ADR under `design/adrs/`, accepted, names where a project's checks and timeout are named and which wins when more than one place names them
- [ ] The ADR names where a checks run's state, cancel file, and log are kept, and how a story ID shared by two projects is told apart
- [ ] The ADR names what an upgrade does with a host configuration that holds the host-wide list and timeout, what the operator is told, and by what (`flai check`, `flai serve`, or both)
- [ ] The ADR lists the alternatives considered, among them a manifest-only list and a host-local per-project override, with the reason each was taken or left
- [ ] The operator's choices on the override and on the upgrade are recorded on a thread on this story, and the ADR cites it

## Tasks
- T-3741 Write the ADR as proposed, with its options and a recommendation, and ask the operator on a thread
- T-3743 Accept the ADR with the operator's choices, citing their thread

## Notes

The ADR decides; it builds nothing. The operator's choice of keeping a host-local override matters because the dashboard's settings page and `flai serve checks` write the host configuration, while the manifest is committed: ask before accepting.

Today, from the code: `config.ChecksConfig` (`flai/internal/config/config.go`) holds `commands` and `timeout_minutes` host-wide; `serve.ResolveChecks` (`flai/internal/serve/checks_config.go`) takes the host's list over the manifest's, never both; the run state is `~/.flai/serve/checks/<story>.json`, `<story>.cancel`, and `<story>-<time>.log` (`flai/internal/serve/checks.go`); `config.Parse` refuses unknown keys, so the old keys must stay readable for as long as the ADR keeps them; and the only retired-key precedent is `manifest/manifest_roles.go`'s `retiredPermissions` (S-0868).

### Planning

Tasks, in two layers:

1. T-3741 writes the ADR as proposed and asks the operator on a thread.
2. T-3743 accepts it with the operator's choices; it waits for T-3741's ADR and the answer.

Touches, and where each came from:

| Touch | Source |
|-------|--------|
| `design/adrs` | design: `flai adr new` writes the ADR at a number and slug no task can name before it runs. Kept as a folder touch for that reason; `flai task done` narrows it to the file written |
| `design/adrs/README.md` | design: `flai adr new` regenerates the index (ADR-0228) |

`flai touches suggest` lists only the documents that change with the ADR index in general (`design/system/flai-cli.md` 22%, `docs/users/flai.md` 20%). This story writes the ADR alone and leaves those to the stories that build, so none is added.

No `after`: this story reads nothing another open story writes.

Figures:

- Forecast 49m, `flai forecast`'s figure, kept: one ADR and one thread. The operator's answer is waiting time, not agent time.
- Cost of delay value: waits for the operator's input on E-0037, asked on TH-1367.
