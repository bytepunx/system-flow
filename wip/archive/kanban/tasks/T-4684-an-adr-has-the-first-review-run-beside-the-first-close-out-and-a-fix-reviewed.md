---
id: T-4684
type: task
nature: improvement
title: "An ADR has the first review run beside the first close-out and a fix reviewed on its own, refining ADR-0405 §1 and §5"
status: done
parent: S-1090
owner: alex
created: 2026-12-30T07:49:30Z
updated: 2026-12-30T08:44:39Z
transitions:
  - to: ready
    at: 2026-12-30T08:41:13Z
    by: agent-S-1090
  - to: in-progress
    at: 2026-12-30T08:41:14Z
    by: agent-S-1090
  - to: done
    at: 2026-12-30T08:44:38Z
    by: agent-S-1090
stream: S-1090
tags: [conventions]
touches: [design/adrs/README.md, design/adrs/0416-a-story-s-agent-has-its-verifier-review-the-diff-while-the-first-close-out-runs.md]
usage:
  source: log
  seconds: 204
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 318
      output: 18850
      cache_read: 1592367
      cache_write: 133739
      cost: 1.6264
  strategic:
    - kind: orchestrator
      seconds: 11
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 6
          output: 37
          cache_read: 197097
          cache_write: 34796
          cost: 0.2888
---
# T-4684 An ADR has the first review run beside the first close-out and a fix reviewed on its own, refining ADR-0405 §1 and §5

## Work

First: nothing comes before it, and every other task says what it decides.

Do not start it until the operator has answered TH-1757, which asks when the first review runs and how wide the review after a fix is. ADR-0405 is their decision of 2026-12-29. Write what they chose.

Read ADR-0405, ADR-0404 §4 and §6, ADR-0110, ADR-0092, ADR-0315, and ADR-0229, whole. Then write the ADR with `flai adr new`, as refining ADR-0405, so that ADR-0405 itself is not edited. Its own file has no name yet, so no touch names it.

It decides, as the operator answered:

1. **The order.** The agent commits everything, asks flai serve for the close-out, which answers the job's id at once, and then hands one fresh verifier the diff at the commit it asked at, with each criterion. It launches the verifier in the foreground. Once the review is back, it holds `wait_for_events` for the `verified` event.
2. **How it waits for both.** `flai guard` refuses the wait only while a sub-agent runs, and none runs once the foreground launch has returned. An event that came meanwhile is reported at the next look. So neither the guard nor a tool changes.
3. **A fixed commit.** The close-out may rebase the branch and commit while the verifier reads. The agent gives the verifier the commit, and the verifier reads `git diff main...<commit>`, and a file as `git show <commit>:<path>` when the worktree's head is no longer that commit.
4. **No edit while the close-out runs.** The close-out commits an edit made while its tiers ran and records its pass over it (I-0519), and a tier reads the files as it runs (D-0820). The agent edits nothing in the worktree until the `verified` event, even when the review came back first. Then it fixes what both found in one commit.
5. **The review of a fix.** What it is handed, what it answers, and when the whole diff is reviewed again.
6. **When a review covers the head.** The branch's own change at the head is the one the reviews read, save for the files flai writes itself in the close-out. Say how the agent tells after the close-out has synced, such as with `git range-diff main <reviewed commit> HEAD`, and that a change made in resolving a conflict is reviewed as a fix is.
7. **A close-out that stops with nothing to fix in the branch,** such as on a test that fails at random: the close-out is asked for again, and no review is.
8. **Where flai serve does not run** and the agent runs the close-out in a turn: both go in one message where the harness runs them at once, else one after the other.
9. **What stands of ADR-0405.** §2, §3, §4, §6, and §7, the last with the new order: an agent with no sub-agents, or with its verifier off, reviews the diff itself while the close-out runs.

Give the figures of the story's Goal in the Context, and ADR-0405's own reasons for its order beside them. Give the rejected options in the Alternatives, a wider and a narrower second review among them.

Set its topics with `flai adr topics`: acceptance, workflow, testing, conventions, delegation.

## Done when

- The ADR is accepted, refines ADR-0405, names TH-1757, which decided it, and settles each of the nine points above.
- It says what it changes of ADR-0405 §1 and §5 and what stands.
- The index row is written by flai, and `flai check --strict` is clean for the story.

## Notes
