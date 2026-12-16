---
id: TH-1499
title: "Plan for S-0978: four tasks in three layers, filing through flai issue --upstream"
anchor:
  path: wip/kanban/stories/S-0978-the-assistant-files-an-issue-in-system-flow-when-it-has-to-send-the-operator-to.md
  item: S-0978
status: open
participants: [planner-S-0978]
created: 2026-12-16T16:16:44Z
updated: 2026-12-16T16:16:44Z
---

# TH-1499 Plan for S-0978: four tasks in three layers, filing through flai issue --upstream

On wip/kanban/stories/S-0978-the-assistant-files-an-issue-in-system-flow-when-it-has-to-send-the-operator-to.md.

## Entries

### 2026-12-16T16:16:44Z planner-S-0978
S-0978 has four tasks in three layers, a forecast of 1h15m, and a cost of delay of 50 USD a week. Three of the choices the story left open are planned on my recommendation below. Confirm them or answer otherwise. A different answer changes T-4143, and the wording of T-4144 and T-4146.

## Tasks and layers

| Layer | Task | What it does |
|-------|------|--------------|
| 1 | T-4143 | `flai issue new`, `bump`, and `list` gain `--upstream`, which acts on the system-flow project served on this host. A new issue with the title of an open one bumps it, and the issue names the project it came from. |
| 2 | T-4144 | `flai guard` passes the assistant `flai issue ... --upstream` and refuses its other flai writes aimed at another project's checkout. Waits for T-4143, whose flag it names. |
| 2 | T-4145 | The three role files gain the step that files the gap, and a test keeps all three copies equal. Waits for T-4143, whose commands the step names. |
| 3 | T-4146 | An ADR refining ADR-0380, and sections in `design/system/strategic-agents.md`, `design/system/continuous-improvement.md`, `design/system/flai-cli.md`, `docs/users/flai.md`, and `template/CHANGELOG.md`. Waits for T-4144 and T-4145. |

T-4144 and T-4145 share no path, so they run together.

## Choices to confirm

1. **How the assistant reaches system-flow.** Recommended: the CLI flag `--upstream`, which the assistant runs from its shell. Alternatives: the MCP tools' `project` argument, which the assistant's turn cannot use, since its server serves its own project alone; and the host API's `issue.new`, which the assistant may not call (ADR-0380 §4).
2. **How flai finds the system-flow project.** Recommended: the project `flai serve` serves whose manifest `repo` names `github.com/bytepunx/system-flow`. Alternatives: the manifest `name` `system-flow`, which any project may take; or a host setting naming the project, which you would set once per host. The template's `repo` is no help: here it is `./template`.
3. **Committing the issue.** Recommended: leave it uncommitted in system-flow's main checkout, as `issue_new` does today. The next acceptance or story start there commits it (ADR-0248, ADR-0352), and the assistant gains no git write in another repository, as criterion 6 asks. Alternative: commit it at once with `--autocommit`, a commit on system-flow's main made from another project's turn.

## Assumptions

- The guard has a gap today: it judges a flai command by its name and reads `cd` only for closed folders. So `cd <other project> && flai item new` passes for the assistant. T-4144 closes it, which criterion 6 needs.
- `flai/internal/roles/baseline_test.go` compares the baseline with the template's copy only. T-4145 adds `design/workflows/roles/assistant.md`.
- The step names friction as S-0977's ADR does. That is why `after` keeps S-0977.

## Proposed change to the story

Drop S-0976 from `after`. Its Notes give the reason as S-0976 changing the same role file. ADR-0230 leaves that to a trial merge, and S-0978 reads no output of S-0976. Each story adds its own step or entry to the role file. I have kept S-0976 in `after` until you answer, since the story was written at your request.
