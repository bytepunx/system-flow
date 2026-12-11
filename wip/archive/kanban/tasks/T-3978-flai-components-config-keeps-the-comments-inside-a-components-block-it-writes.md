---
id: T-3978
type: task
nature: remediation
title: flai components config keeps the comments inside a components block it writes again
status: done
parent: S-0939
owner: alex
created: 2026-12-11T05:22:52Z
updated: 2026-12-11T08:28:27Z
transitions:
  - to: ready
    at: 2026-12-11T08:28:26Z
    by: system-flow
  - to: in-progress
    at: 2026-12-11T08:28:26Z
    by: system-flow
  - to: done
    at: 2026-12-11T08:28:27Z
    by: agent-S-0939
stream: S-0939
tags: [flai]
touches: [flai/internal/manifest/settings.go, flai/internal/manifest/projects.go, flai/internal/manifest/settings_test.go]
after: [T-3977]
usage:
  source: log
  seconds: 1
  estimated: true
  priced_by: estimate
  models: []
---
# T-3978 flai components config keeps the comments inside a components block it writes again

## Work

`componentsBlock` in `flai/internal/manifest/settings.go` writes a sub-project's `components` key whole, keeping only the key line's comment, though `flai components config --help` says the comments are kept (I-0465). `flai subproject set` writes the key through it too.

- Pass `componentsBlock` the old block's lines, not its first line alone, and write `include`, `exclude`, and `setup` through the mapping merge T-3976 adds: a field whose value reads back as it was keeps its lines; a changed one keeps its comments above it; a removed one's comments stay where it was.
- Update its two callers: `componentsLines` in `settings.go`, and `setProjectLines` with `entryKeyLines` in `flai/internal/manifest/projects.go`, whose render is given the key's first line alone today.
- Tests in `flai/internal/manifest/settings_test.go`, beside `TestEditComponents`: the same components with a comment after `include` and one above `setup` are left as they were; a changed `exclude` keeps the other fields' comments.

It waits for T-3977, which changes `settings.go` and `settings_test.go` too, and reads the merge from T-3976 through it.

## Done when

- [ ] `flai components config` with the values a sub-project has leaves `system-flow.yaml` byte for byte as it was
- [ ] A changed components key keeps the comments of each field still in it, covered by a test
- [ ] `flai test` on the changed paths passes

## Notes
