---
id: T-4679
type: task
nature: remediation
title: Record the template's change in its changelog and close I-0513
status: done
parent: S-1088
owner: alex
created: 2026-12-30T06:24:25Z
updated: 2026-12-30T07:29:12Z
transitions:
  - to: ready
    at: 2026-12-30T07:29:00Z
    by: agent-S-1088
  - to: in-progress
    at: 2026-12-30T07:29:00Z
    by: agent-S-1088
  - to: done
    at: 2026-12-30T07:29:12Z
    by: agent-S-1088
stream: S-1088
tags: [conventions, template]
touches: [template/CHANGELOG.md, design/issues/I-0513-claude-md-lists-the-states-without-validating-and-the-strategic-agents.md, design/issues/summary.md]
after: [T-4677, T-4678]
usage:
  source: log
  seconds: 12
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 119
      output: 1457
      cache_read: 344040
      cache_write: 14515
      cost: 0.2145
---
# T-4679 Record the template's change in its changelog and close I-0513

## Work

Waits for T-4677 and T-4678, since the changelog and the closing reason describe what they changed.

- Under `## Unreleased` in `template/CHANGELOG.md`, say what changed in the template's `CLAUDE.md` and in its `design/conventions/strategic-agents.md` and `README.md`, in the form of the entries below it.
- Search `CLAUDE.md`, `design/conventions/`, `docs/`, and `template/root/` once more for a list of the states without `validate`, and for a list of the strategic roles that ends at the curator. Leave a sentence that is about those four alone, such as the containers they run in, and name in the narrative each one you left and why.
- Run `scripts/template-test.sh`, which renders the template and checks the result, since the changed `CLAUDE.md.tmpl` has a placeholder.
- Close the issue with `flai issue close I-0513 --reason "<what fixed it>"`, naming the sentences changed and the two tests.

## Done when

- `template/CHANGELOG.md` has the story's entry under `## Unreleased`.
- `scripts/template-test.sh` passes.
- I-0513 is `closed` with the reason, and `design/issues/summary.md` no longer lists it.
- `flai check --strict` is clean for the story.

## Notes
