---
id: T-4678
type: task
nature: remediation
title: The strategic-agents convention, its template, and the documents that describe it name the assistant and the merger, and a test holds them to the role files
status: done
parent: S-1088
owner: alex
created: 2026-12-30T06:24:15Z
updated: 2026-12-30T07:28:41Z
transitions:
  - to: ready
    at: 2026-12-30T07:25:09Z
    by: agent-S-1088
  - to: in-progress
    at: 2026-12-30T07:25:09Z
    by: agent-S-1088
  - to: done
    at: 2026-12-30T07:28:41Z
    by: agent-S-1088
stream: S-1088
tags: [conventions, template]
touches: [design/system/conventions.md, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, design/conventions/README.md, template/root/design/conventions/README.md, docs/operators/index.md, flai/internal/roles/baseline_test.go]
usage:
  source: log
  seconds: 212
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 483
      output: 5912
      cache_read: 1396257
      cache_write: 58907
      cost: 0.8707
---
# T-4678 The strategic-agents convention, its template, and the documents that describe it name the assistant and the merger, and a test holds them to the role files

## Work

Waits for nothing, and shares no file with the task on `CLAUDE.md`, so the two can run together.

- Write the test first, in `flai/internal/roles/baseline_test.go`. For each role of `Baseline` whose file has `works_story: false`, it looks for the role's name in the opening and the `## Rules` section of `strategic-agents.md`, and in that file's row of the conventions `README.md`, in this repository and in `template/root`. Leave out roles that work a story, since E-0040 adds such files and they are not strategic. Run it on the unchanged files to see it fail on `assistant` and `merger`.
- Design first: in `design/system/conventions.md`, the row on `strategic-agents.md` names three roles and the roles table gives `[plan, orchestrate, analyze]`. Name the six, and give the roles the convention's front matter has.
- In `design/conventions/strategic-agents.md`, name the assistant and the merger in the opening and in the first rule. The assistant runs one turn for each message the operator sends, behind `assistant`. The merger settles a template upgrade behind `template-upgrade`, and a story's rebase behind `rebase-merge`. Say that each follows its own role file, and that the rules below bind the planner, the orchestrator, the analyzer, and the curator, whose roles the front matter lists.
- Keep `roles` in the front matter as it is. Neither the assistant nor the merger primes with this file, and rules such as "Never accept a story" are not theirs.
- Add no line. The file is at 120 lines, the limit `conventions.length` warns past (D-0682), so extend the sentences that are there.
- Under `## Logging your activity`, add `wip/agents/merger.md` to the documents listed. Read the assistant's section of `design/system/strategic-agents.md` before you say anything there of the assistant.
- Copy the file to `template/root/design/conventions/`, and change the row in both `README.md` files alike.
- In `docs/operators/index.md` § Defining a role, name all six as the role files the template ships.

## Done when

- The opening, the first rule, and the README row name the six roles in both copies, and the two copies of each file are equal above the marker.
- `design/system/conventions.md` and `docs/operators/index.md` name the six.
- The test passes on the changed files, and failed on the old ones naming the file and the role it missed.
- The test covers the failure cases: a role left out is reported, and a file with no `## Rules` section or no README row fails rather than passes.
- `flai check --strict` gives no `conventions.length`, and `flai test` passes on the changed paths.

## Notes
