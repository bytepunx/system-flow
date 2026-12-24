---
id: T-4376
type: task
nature: improvement
title: The design, the convention, the template, and the operators guide say what flai does to each open story when a story lands
status: done
parent: S-1029
owner: alex
created: 2026-12-23T03:39:12Z
updated: 2026-12-23T06:36:53Z
transitions:
  - to: ready
    at: 2026-12-23T05:51:56Z
    by: agent-S-1029
  - to: in-progress
    at: 2026-12-23T05:51:56Z
    by: agent-S-1029
  - to: done
    at: 2026-12-23T06:36:53Z
    by: agent-S-1029
stream: S-1029
tags: [cli, template]
touches: [design/system/workflow.md, design/system/flai-cli.md, design/conventions/work-management.md, template/root/design/conventions/work-management.md, template/CHANGELOG.md, docs/operators/runbooks/change-the-board.md, docs/operators/index.md, docs/users/flai.md, docs/users/flaiover.md, docs/users/flai-reference.md, flai/cmd/accept.go]
after: [T-4370, T-4372, T-4374]
usage:
  source: log
  seconds: 2697
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 554
      output: 61773
      cache_read: 13216449
      cache_write: 478950
      cost: 6.4551
---
# T-4376 The design, the convention, the template, and the operators guide say what flai does to each open story when a story lands

## Work

Criterion 7, the documents. It waits for T-4370, T-4372, and T-4374, so that it describes what was built. Through T-4374 it also waits for T-4371 and T-4373. It runs beside T-4375, with which it shares no path.

- `design/system/workflow.md`: in "The validating lane (E-0041)", replace the line that says stories waiting in review are never rebased. In "How flai serve runs the lane", change the failure table's conflict rows and the paragraph on the merger. In "A rebase that stops on conflicts goes to the merger (S-1027)", say that a story in review stays there. Link the new ADR.
- `design/system/flai-cli.md`: change "Rebase and resolve on its own (S-0867)" under "The close-out job", "The validating lane pass", and "A story's rebase merge in the sync, the jobs, and the acceptance (S-1027)" to match the functions as built. Add the in-progress sync pass from T-4372.
- `design/conventions/work-management.md` and `template/root/design/conventions/work-management.md`: rewrite the rules on the `overlapped` notice for a story in progress and in review. Add a line to `template/CHANGELOG.md` under `## Unreleased`.
- `docs/operators/runbooks/change-the-board.md` ("Run stories onto main through the validating lane"), the rebase-merge section of `docs/operators/index.md`, and `docs/users/flai.md` where it says what flai serve does to a story in review: say what happens when a story lands.
- Write each behaviour once, in the present tense, with no forward references (documentation.md).

## Done when

- Every document above says what flai does to each open story when a story lands, as the ADR and the code have it. None still says a story in review is never rebased, or is sent back for a conflict alone.
- `flai test` on the changed paths, the markdown lint included, passes, and `flai check --strict` passes.

## Notes

Drafted by planner-S-1029.
