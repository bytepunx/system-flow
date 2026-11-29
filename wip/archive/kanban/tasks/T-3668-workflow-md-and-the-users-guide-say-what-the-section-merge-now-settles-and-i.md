---
id: T-3668
type: task
nature: remediation
title: workflow.md and the users guide say what the section merge now settles, and I-0425 is closed
status: done
parent: S-0859
owner: alex
created: 2026-11-29T07:42:04Z
updated: 2026-11-29T08:25:27Z
transitions:
  - to: ready
    at: 2026-11-29T08:24:19Z
    by: agent-S-0859
  - to: in-progress
    at: 2026-11-29T08:24:20Z
    by: agent-S-0859
  - to: done
    at: 2026-11-29T08:25:27Z
    by: agent-S-0859
stream: S-0859
tags: [flai, docs, merge]
touches: [design/system/workflow.md, docs/users/flai.md, design/system/flai-cli.md, design/issues/I-0425-the-acceptance-s-rebase-cannot-settle-the-orchestrator-s-role-file-and-the.md]
after: [T-3666, T-3667]
usage:
  source: log
  seconds: 67
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 33
      output: 8204
      cache_read: 2824551
      cache_write: 59367
      cost: 1.1014
---
# T-3668 workflow.md and the users guide say what the section merge now settles, and I-0425 is closed

## Work

Describe the change where readers look for it, then close the issue.

- In `design/system/workflow.md` § Branches and collisions, add one paragraph of its own, after the paragraph on ADR-0276's design and docs folders. Say in the present tense what the section merge now also settles: a front matter block scalar both sides change, and the paths T-3665's ADR adds. Link the ADR and I-0425. Change no other paragraph, so that a sibling story's paragraph there does not conflict with it.
- In `docs/users/flai.md`, in the **Shared documents** bullet, add one sentence saying the same for the user.
- Close the issue: `flai issue close I-0425 --reason "<what fixed it>"`, naming T-3666's and T-3667's changes and their tests.

It waits for T-3666 and T-3667: the paragraph and the close describe what they land.

## Done when

- The paragraph and the sentence state the rule, and `flai test design/system/workflow.md docs/users/flai.md` passes the markdown lint.
- `flai issue list` no longer lists I-0425 as open, and its close reason names the fix.

## Notes
