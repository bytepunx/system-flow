---
id: D-0779
title: When a project replaced a template line, flai upgrade's classifier shows the project's lines as a project-dropped block with base (none) and the replaced template line as plain template, not one conflict block
kind: decision
sources: [S-1018]
topics: [template, flai, go]
paths: [flai/internal/upgrade/provenance.go, flai/internal/upgrade/resolve.go, design/system/template.md]
date: 2026-12-20
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0779 When a project replaced a template line, flai upgrade's classifier shows the project's lines as a project-dropped block with base (none) and the replaced template line as plain template, not one conflict block

S-1018's hand run of a template upgrade session (criterion 6, 2026-12-20) found that where a project had replaced a line of the template, `Classify` over the three copies `flai upgrade start` kept does not class the change as one conflict block. It names the project's lines `project-dropped` with base `(none)`, and the template's replaced line plain `template`. The narrative leaves it to S-1016's classifier:

> when a project replaced a template line, the classifier names the project's lines project-dropped with base (none) and the replaced template line plain template, not one conflict block (S-1016's classifier). The merger reads the three copies, so its merge is right either way.

So the merger's merge is unaffected, since it reads the base, template, and project copies itself. What the operator sees is affected: `flai upgrade status <path>`, and the dashboard's block colours and block actions (S-1020, S-1021, S-1022), show a deep pink block with no base where a single orange conflict was expected. A story that colours, restores, or approves blocks meets this case. `design/system/template.md` § The upgrade session does not describe it. Source: `wip/archive/agents/S-1018.md` § Decisions.
