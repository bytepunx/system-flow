---
id: T-4808
type: task
nature: research
title: flai/domains.yaml puts each package in a domain with what it may import, and code-domains.md describes the domains
status: done
parent: S-1117
owner: alex
created: 2026-12-31T12:58:45Z
updated: 2026-12-31T23:43:00Z
transitions:
  - to: ready
    at: 2026-12-31T23:31:58Z
    by: agent-S-1117
  - to: in-progress
    at: 2026-12-31T23:31:59Z
    by: agent-S-1117
  - to: done
    at: 2026-12-31T23:43:00Z
    by: agent-S-1117
stream: S-1117
tags: [cli]
touches: [flai/domains.yaml, design/system/code-domains.md, design/system/README.md, design/system/flai-cli.md]
usage:
  source: log
  seconds: 661
  estimated: true
  priced_by: harness
  models:
    - model: claude-haiku-5-5
      input: 30
      output: 47391
      cache_read: 1246459
      cache_write: 160509
      cost: 0.1911
    - model: claude-opus-5-6
      input: 925
      output: 13022
      cache_read: 1941530
      cache_write: 66711
      cost: 1.1861
  strategic:
    - kind: orchestrator
      seconds: 28
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 8
          output: 57
          cache_read: 312308
          cache_write: 82824
          cost: 0.5078
---
# T-4808 flai/domains.yaml puts each package in a domain with what it may import, and code-domains.md describes the domains

## Work

Criteria 2 and 3. It waits for nothing: it reads the code and the imports, not the times.

Group the packages under `flai/` by concern, not by size. Start from the package list in the Internal structure section of `design/system/flai-cli.md`. Name the entry points, `cmd`, `mcpserver`, and `pilot`, as a domain of their own that every other domain is closed to.

Write `flai/domains.yaml`: per domain its name, its packages, and the domains it may import; and the exceptions, each one import of today's code that the rules do not allow, with the reason in a word or two. Hand the wide reading of the code to the explorer.

Write `design/system/code-domains.md` with the front matter a design document needs. Give each domain its concern and the interface it offers. Link `flai/domains.yaml` for the packages. Link the document from Internal structure in `flai-cli.md`.

## Done when

- Every package `go list ./...` prints is in exactly one domain, and no domain names a package that does not exist. The narrative holds the command that shows it.
- Every import between two domains is allowed or is a listed exception.
- `flai check --strict` and the markdown lint pass.

## Notes

Added by planner-S-1117 on 2026-12-31:

- **The rule for test files.** `code-domains.md` also states how the imports of `_test.go` files are judged, and `flai/domains.yaml` lists the exceptions by that rule. Criterion 3 of S-1118 enforces the rule, and nothing else writes it. Two cases to settle today: `flai/internal/serve/restart_test.go` imports `mcpserver`, and `flai/internal/harness/container_test.go` imports `flai/internal/pilot`.
- **`pilot` is two packages.** `flai/pilot` is the `main`, and `flai/internal/pilot` is the code it runs. Say for each whether it is an entry point. The second case above is an exception only if `flai/internal/pilot` is one.
- **The packages outside the usual folders.** The Internal structure list leaves packages out, so `go list ./...` is the authority. Place these too: the root package in `flai/main.go`, which imports `cmd`; `flai/internal/releaseserver/serve`, a second `main` beside `pilot`; `flai/images`; the test helpers `flai/internal/channel/channeltest` and `flai/internal/gittest`; and `flai/tests/integration`, which holds only tests.
- **The index.** Add a row for `code-domains.md` to `design/system/README.md`, which lists every design document.
