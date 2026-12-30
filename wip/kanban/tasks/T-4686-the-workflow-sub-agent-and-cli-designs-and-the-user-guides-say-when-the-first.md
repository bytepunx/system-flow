---
id: T-4686
type: task
nature: improvement
title: The workflow, sub-agent, and CLI designs and the user guides say when the first review runs and what a fix's review reads
status: done
parent: S-1090
owner: alex
created: 2026-12-30T07:50:01Z
updated: 2026-12-30T08:56:57Z
transitions:
  - to: ready
    at: 2026-12-30T08:44:48Z
    by: agent-S-1090
  - to: in-progress
    at: 2026-12-30T08:44:48Z
    by: agent-S-1090
  - to: done
    at: 2026-12-30T08:56:56Z
    by: agent-S-1090
stream: S-1090
tags: [cli]
touches: [design/system/workflow.md, design/system/agent-context.md, design/system/flai-cli.md, design/system/workflow-agents.md, docs/users/flai.md, docs/users/flaiover.md, design/system/conventions.md, docs/operators/index.md]
after: [T-4684]
usage:
  source: log
  seconds: 728
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 325
      output: 15909
      cache_read: 1090576
      cache_write: 126861
      cost: 1.4055
---
# T-4686 The workflow, sub-agent, and CLI designs and the user guides say when the first review runs and what a fix's review reads

## Work

It waits for T-4684, whose ADR these documents describe and link. It shares no path with the conventions' task and can run beside it.

Each document has one or two places that state the order today. Change each in its own sentence or list item, and link the new ADR beside ADR-0405.

- `design/system/workflow.md`, § Definition of done (story): the item "Before the move to review, once the close-out has passed". In § Branches and collisions, the sentence that cites ADR-0110 and ADR-0405 on the verifier's review. § A tick's evidence stays as it is unless the ADR says otherwise.
- `design/system/agent-context.md`, § Sub-agents: the paragraph "As built since S-0270", where ADR-0405 has the review "at the head the close-out passed at". In § Waiting for a sub-agent, say in one item how the agent waits for a review and a close-out at once: the foreground launch returns first, and then `wait_for_events` reports `verified`, even when the close-out ended meanwhile.
- `design/system/flai-cli.md`, § Commands, the `flai serve agent` row: it still says the agent reviews the diff itself and hands it to a verifier only when it is too large to read, which ADR-0405 ended. Say what the prompt says now. The row is one long line, so change only that sentence.
- `design/system/workflow-agents.md`, § Today: in the table of § The explorer and the verifier, what the verifier does, which says it reads the last `flai verify` result.
- `docs/users/flai.md`, § Sub-agents: the sentences from "Before every move to review" to the fix and the new review.
- `docs/users/flaiover.md`, § Verifier: say in one sentence that a story's agent starts it while the close-out runs, and again for a fix.

Read each place whole with `flai doc show <path> --heading "<heading>"` before changing it. Search all of `design/system` and `docs` once more for "close-out has passed", "fresh verifier", and "too large" near the review.

## Done when

- Each of the six documents says the order and the review of a fix as the ADR has them, and links the ADR where it links ADR-0405.
- No line in `design/system` or `docs` still has the verifier start only once the close-out has passed, or only for a large diff, except in a dated finding kept as history.
- `flai test` on the changed paths passes.

## Notes
