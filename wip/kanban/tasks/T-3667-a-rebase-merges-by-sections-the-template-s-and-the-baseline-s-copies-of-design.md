---
id: T-3667
type: task
nature: remediation
title: A rebase merges by sections the template's and the baseline's copies of design markdown, as T-3665's ADR decides
status: done
parent: S-0859
owner: alex
created: 2026-11-29T07:41:57Z
updated: 2026-11-29T08:24:11Z
transitions:
  - to: ready
    at: 2026-11-29T08:09:50Z
    by: agent-S-0859
  - to: in-progress
    at: 2026-11-29T08:09:50Z
    by: agent-S-0859
  - to: done
    at: 2026-11-29T08:24:11Z
    by: agent-S-0859
stream: S-0859
tags: [flai, sync, merge]
touches: [flai/internal/issues/generated.go, flai/internal/issues/generated_test.go]
after: [T-3665]
usage:
  source: log
  seconds: 861
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 41
      output: 10215
      cache_read: 3516857
      cache_write: 73918
      cost: 1.3713
---
# T-3667 A rebase merges by sections the template's and the baseline's copies of design markdown, as T-3665's ADR decides

## Work

Build the eligibility part of T-3665's ADR in `sharedMarkdown`, in `flai/internal/issues/generated.go`.

- Today it takes a `.md` file under the manifest's design or docs folder, or inside `claims.shared`. So a stop on `template/root/design/workflows/roles/orchestrator.md`, `template/root/design/conventions/strategic-agents.md`, or `flai/internal/roles/baseline/orchestrator.md` is left for the agent, even when the design copy settles.
- Widen it by the rule the ADR names, so those three paths are merged by sections in every rebase `issues.FilesIn` serves. The wip folder, the issue files, and the generated files stay out, as ADR-0276 keeps them.
- Add rows to the predicate's table test in `flai/internal/issues/generated_test.go`: the three paths above are in, a file under `wip/` is out, and a markdown file the rule does not take is out.
- Add a sync test in `flai/internal/storygit/sync_test.go`, beside `TestSyncMergesASharedMarkdownFileBySectionsAndStopsOnOneItCannotSettle`: a repository whose main and story branch each add a section to `template/root/design/conventions/x.md` rebases with no stop.
- If the rule reads the file's content, such as its front matter, or a new manifest key, add the touches it needs with `flai touches` and say so in the story's narrative.

It waits for T-3665, whose ADR decides the rule. It shares no file with T-3666, so the two run together.

## Done when

- The new rows and the sync test pass, and the sync test stops on the code before this change.
- `flai test flai/internal/issues/generated.go flai/internal/issues/generated_test.go flai/internal/storygit/sync_test.go` passes.

## Notes
