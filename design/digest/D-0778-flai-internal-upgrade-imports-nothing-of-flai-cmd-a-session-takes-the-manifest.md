---
id: D-0778
title: "flai/internal/upgrade imports nothing of flai/cmd: a session takes the manifest's template-field write as a function from the command, so writeTemplateFields stays in flai/cmd"
kind: decision
sources: [S-1017]
topics: [template, flai, go, code]
paths: [flai/internal/upgrade/session.go, flai/internal/upgrade/finish.go, flai/cmd/upgrade_session.go, flai/cmd/upgrade.go]
date: 2026-12-20
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0778 flai/internal/upgrade imports nothing of flai/cmd: a session takes the manifest's template-field write as a function from the command, so writeTemplateFields stays in flai/cmd

S-1017 put the template upgrade session in `flai/internal/upgrade` (`session.go`, `approve.go`, `finish.go`) and its commands in `flai/cmd/upgrade_session.go`. Both start and finish write the manifest's `template` fields, which `writeTemplateFields` in `flai/cmd` does. Its narrative's Decisions (`wip/archive/agents/S-1017.md`) record how the package reaches it:

> The internal upgrade package takes the manifest's template-field write as a function from the command, so writeTemplateFields stays in flai/cmd and the package imports nothing of cmd.

A caller of a session outside `flai/cmd`, such as a host method in `flai/internal/hostapi` or `flai/internal/serve`, passes that write in the same way. It does not move `writeTemplateFields` into the package or import `flai/cmd`.

Source: S-1017.
