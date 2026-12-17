---
id: S-0986
type: story
nature: improvement
title: Nothing starts flai host and the dashboard again after the machine restarts, so the operator opens a shell
status: done
owner: alex
created: 2026-12-17T08:26:28Z
updated: 2026-12-17T13:21:04Z
transitions:
  - to: ready
    at: 2026-12-17T08:38:05Z
    by: assistant-c-20261217T082810Z-f9ac7c
  - to: in-progress
    at: 2026-12-17T12:09:07Z
    by: agent-S-0986
  - to: review
    at: 2026-12-17T13:19:12Z
    by: agent-S-0986
  - to: done
    at: 2026-12-17T13:21:04Z
    by: orchestrator
tags: [flai, flaiover, host, docs]
topics: [host, dashboard, operations]
touches: [design/adrs/0390-flai-host-autostart-installs-a-per-user-service-that-starts-flai-host-when-the.md, design/adrs/README.md, design/issues/I-0492-nothing-starts-flai-host-and-the-dashboard-again-after-the-machine-restarts-so.md, design/issues/summary.md, design/system/flai-cli.md, design/system/flaiover-dashboard.md, docs/operators/index.md, docs/operators/runbooks/delete.md, docs/operators/runbooks/install.md, docs/operators/settings.md, docs/users/flai.md, docs/users/flaiover.md, docs/users/flai-reference.md, flai/cmd/host_autostart.go, flai/cmd/host_autostart_test.go, flai/cmd/host.go, flai/cmd/host_test.go, flai/internal/autostart/autostart.go, flai/internal/autostart/autostart_test.go, flai/internal/autostart/launchd.go, flai/internal/autostart/systemd.go, flai/internal/autostart/unsupported.go, flai/internal/hostapi/guardreads_test.go, flai/internal/hostapi/writes_host.go, flai/internal/hostapi/writes_test.go, flaiover/src/lib/components/HostProcesses.svelte, flaiover/src/lib/components/HostProcesses.svelte.test.ts, flaiover/src/lib/server/agent.ts, flaiover/src/routes/api/host/host.test.ts, flaiover/src/routes/api/host/+server.ts]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 4218
  priced_by: harness
  turns:
    - day: 2026-12-17
      ceremony: 2
      work: 67
  subagents:
    - type: general-purpose
      runs: 6
      calls: 141
      cost: 4.9086
      last: 2026-12-17T12:55:57Z
  models:
    - model: claude-opus-5-5
      input: 458
      output: 165936
      cache_read: 28861700
      cache_write: 955345
      cost: 14.8773
  strategic:
    - kind: orchestrator
      seconds: 155
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 28
          output: 283
          cache_read: 1357988
          cache_write: 134935
          cost: 0.5385
        - model: claude-sonnet-5-5
          input: 4
          output: 40
          cache_read: 14379
          cache_write: 31862
          cost: 0.0389
cost_of_delay:
  inputs:
    penalty_per_week: 50
    by: orchestrator
    at: 2026-12-17T08:37:07Z
  value: 50
  by: planner-S-0986
  at: 2026-12-17T08:37:28Z
forecast:
  duration: 1h30m
  delivery: 2026-12-17T14:21:00Z
  basis: "Its own forecast of 1h30m; 2nd in the pull order with an in-progress limit of 2, behind S-0988, S-0992 and S-0993."
  by: flai
  at: 2026-12-17T11:28:55Z
finalized:
  by: system-flow
  at: 2026-12-17T08:37:55Z
---
# S-0986 Nothing starts flai host and the dashboard again after the machine restarts, so the operator opens a shell

## Goal

This story remediates [I-0492](../../../design/issues/I-0492-nothing-starts-flai-host-and-the-dashboard-again-after-the-machine-restarts-so.md), "Nothing starts flai host and the dashboard again after the machine restarts, so the operator opens a shell". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0492 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0492 is closed with `flai issue close I-0492 --reason` saying what fixed it

## Tasks
- T-4198 Decide in an ADR how flai has the machine start flai host, and name the command in flai-cli.md
- T-4200 Add flai/internal/autostart: write, load, remove, and report a per-user flai host service on systemd and launchd
- T-4201 Add the host API method host.autostart behind the host host action
- T-4203 Add flai host autostart enable, disable, and status, report it in flai host status, and keep a second host from looping the unit
- T-4205 Show and switch flai host's start at boot on the dashboard's Host page
- T-4206 Document flai host's start at boot in the operators guide, the install and delete runbooks, and the user guides, and close I-0492

## Notes

### Planning

Proposed fix (the planner's, for the story's agent to confirm in an ADR before building): flai installs a per-user service that starts `flai host` when the machine starts. `flai host autostart enable|disable|status` writes and removes a systemd user unit on Linux (`~/.config/systemd/user/flai-host.service`, enabled with `systemctl --user enable --now`, with `loginctl enable-linger` so it starts without a login) and a LaunchAgent on macOS (under `~/Library/LaunchAgents/`, loaded with `launchctl bootstrap`). The unit runs `<flai> host --config <config>` in the foreground. Windows, and Linux without a systemd user manager (WSL without `systemd=true`), are refused with the reason and the step that remains. Nothing more is needed for the dashboard: on start the host's watch finds the recorded container gone and starts it again within about 30 seconds, retrying with back-off while Docker comes up (ADR-0062, `flai/cmd/dashboard_watch.go`). The Host page gets a switch for it through a host API method `host.autostart` behind the `host` host action, and `flai host status` reports whether it is on.

Assumptions:

- `flai host upgrade` restarts the host with `syscall.Exec` in place (`flai/internal/host/proc_unix.go`), so the unit's process keeps its PID and the service manager does not kill the upgraded host.
- A host the unit starts while another host holds the address must not make the unit loop: it exits with a status the unit counts as success.
- Turning autostart on stays an install-time step or the Host page's switch; `flai dashboard` does not install a unit by itself.

Touches, and where each came from. `flai touches suggest S-0986` listed nothing until the story declared touches. Run again on the touches below, its co-change list named only hub files, none above 8% (`design/system/workflow.md`, `template/CHANGELOG.md`, `flai/internal/hostapi/writes.go`), none of which the plan changes, so none was added. All touches come from the design and the code layout:

- design: `design/adrs/README.md` and the folder `design/adrs`, for the ADR the fix needs; `design/system/flai-cli.md` (the Commands table's host rows); `design/system/flaiover-dashboard.md` (the Host page).
- layout: `flai/cmd/host.go` (`newHostCmd`, `runHost`, `describeHost`), `flai/cmd/host_test.go`, the new `flai/cmd/host_autostart.go` and its test, and a new package `flai/internal/autostart/` (`autostart.go`, `systemd.go`, `launchd.go`, `unsupported.go`, `autostart_test.go`).
- layout: `flai/internal/hostapi/writes_host.go` and `writes_test.go` (`host.process` is the model for `host.autostart`); `flaiover/src/routes/api/host/+server.ts`, `host.test.ts`, `flaiover/src/lib/server/agent.ts` (the method allowlist), `flaiover/src/lib/components/HostPanel.svelte` and its test.
- layout: `docs/users/flai-reference.md` and `docs/operators/settings.md`, which `make flai-reference` regenerates for the new command's flags (`TestReferenceIsCurrent`, `TestFlagIndexIsCurrent`).
- design: `docs/operators/index.md` (the I-0492 row of "What you still do in a shell" and the `flai host` section), `docs/operators/runbooks/install.md`, `docs/operators/runbooks/delete.md`, `docs/users/flai.md` (§ flai host), `docs/users/flaiover.md` (the Host page).

Folder touch kept: `design/adrs`. The story writes one ADR with `flai adr new`, whose file name and number flai gives only when it is written, so no task can name it.

No `after`: the story reads no output of another open story.

Forecast: `flai forecast S-0986` gave 2m before the touches were written, from size 2 (2 criteria, 0 touches), and 56m after, from size 29 (2 criteria, 27 touches) at 115 s per unit over 232 large improvement stories. Raised to 1h30m. The five layers run one after another, since each builds on the one before. The new package has a file per platform to build and test. The close-out's paths select the Go tests, `settings-index`, the flaiover tiers, integration, and smoke. Delivery moved later by the same 34 minutes.

Cost of delay: 50 USD a week, as `flai cod S-0986` works it out from the input the orchestrator set on TH-1517, `penalty_per_week: 50`. It stands unadjusted: the input is the whole of it, and the story has no epic to share with.

### Accepted by the orchestrator

- Verified: c6d9a4daf37932c4099b0461ace1bba577795653
- At: 2026-12-17T13:21:04Z

Verdict: meets
- 1: design/adrs/0390-flai-host-autostart-installs-a-per-user-service-that-starts-flai-host-when-the.md, flai/internal/autostart/autostart.go, flai/internal/autostart/systemd.go, flai/internal/autostart/launchd.go, flai/internal/autostart/unsupported.go, flai/internal/autostart/autostart_test.go, flai/cmd/host_autostart.go, flai/cmd/host_autostart_test.go, flai/cmd/host.go, flai/cmd/host_test.go, flai/internal/hostapi/writes_host.go, flai/internal/hostapi/writes_test.go, flaiover/src/routes/api/host/+server.ts, flaiover/src/routes/api/host/host.test.ts, flaiover/src/lib/components/HostProcesses.svelte, flaiover/src/lib/components/HostProcesses.svelte.test.ts
- 2: design/issues/I-0492-nothing-starts-flai-host-and-the-dashboard-again-after-the-machine-restarts-so.md, design/issues/summary.md
