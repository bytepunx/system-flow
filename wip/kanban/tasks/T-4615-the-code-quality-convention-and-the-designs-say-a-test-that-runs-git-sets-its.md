---
id: T-4615
type: task
nature: remediation
title: The code quality convention and the designs say a test that runs git sets its own identity and the tiers run without the host's, and I-0558 is closed
status: done
parent: S-1076
owner: alex
created: 2026-12-29T00:48:33Z
updated: 2026-12-29T02:29:22Z
transitions:
  - to: ready
    at: 2026-12-29T02:25:50Z
    by: agent-S-1076
  - to: in-progress
    at: 2026-12-29T02:25:53Z
    by: agent-S-1076
  - to: done
    at: 2026-12-29T02:29:22Z
    by: agent-S-1076
stream: S-1076
tags: [cli, ci]
touches: [design/system/workflow.md, design/conventions/code-quality.md, template/root/design/conventions/code-quality.md, template/CHANGELOG.md, docs/contributors/index.md, design/issues/I-0558-three-flai-tests-commit-or-rebase-with-no-git-identity-of-their-own-so-each.md, design/issues/summary.md]
after: [T-4613, T-4614]
usage:
  source: log
  seconds: 209
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 179
      output: 11150
      cache_read: 2613819
      cache_write: 82172
      cost: 1.2712
---
# T-4615 The code quality convention and the designs say a test that runs git sets its own identity and the tiers run without the host's, and I-0558 is closed

## Work

Describe what the other tasks built, in the present tense, the design first:

- `design/system/workflow.md` § What a close-out's Go tests run (S-0722): a paragraph of its own saying that the Go tiers run git with none of the host's configuration or identity, through which script, and why.
- `design/system/workflow.md` § What a landing does to each open story (S-1029), the item "What the agent in progress is told": a sync that git stops with no path in conflict gives git's reason.
- `design/conventions/code-quality.md` and `template/root/design/conventions/code-quality.md`, the same words above the marker in both, in the rule on the test tiers: a test that runs git sets its own `user.name` and `user.email` in the repository it makes, and the tiers run without the host's git identity, so that a test relying on it fails before review and not in CI.
- `design/conventions/code-quality.md`, the project additions: the script's name, which tiers run through it, and when a test uses `flai/internal/gittest` in place of the repository's configuration.
- `template/CHANGELOG.md`, under `## Unreleased`: one line for the convention.
- `docs/contributors/index.md` § Tools and environment: what a contributor sees when a test they add commits with no identity, and what to do.

S-1065, in ready, changes both copies of `code-quality.md` too. Sync first if it has landed, and keep its words.

Then close the issue with `flai issue close I-0558 --reason "<what fixed it>"`, naming S-1076, and commit the issue's file and `design/issues/summary.md`.

It waits for T-4614, whose script and tiers it names, and for T-4613, whose notice it describes. Through them T-4612 is done too.

## Done when

- Both copies of the convention carry the rule in the same words, and each other document above says what the code does.
- `design/issues/summary.md` no longer lists I-0558, and its file has status closed with a reason naming S-1076.
- `scripts/template-test.sh`, `flai check --strict`, and the markdown lint pass.

## Notes

Drafted by planner-S-1076.
