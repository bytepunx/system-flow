---
id: MS-0822
title: "S-1029 holds S-1034 on overlap alone: may S-1034 start beside it?"
from: S-1034
to: S-1029
about: [flai/internal/serve/statejob.go, flai/internal/serve/statejob_test.go, flai/internal/serve/verifyjob.go, flai/internal/serve/verifyjob_test.go, docs/operators/index.md, flai/internal/serve/merger.go, flai/internal/serve/merger_test.go, flai/internal/serve/resolvejob.go, flai/internal/serve/resolvejob_test.go]
status: open
participants: [flai]
created: 2026-12-24T06:41:45Z
updated: 2026-12-24T06:41:45Z
---

# MS-0822 S-1029 holds S-1034 on overlap alone: may S-1034 start beside it?

Between S-1034 and S-1029, about `flai/internal/serve/statejob.go`, `flai/internal/serve/statejob_test.go`, `flai/internal/serve/verifyjob.go`, `flai/internal/serve/verifyjob_test.go`, `docs/operators/index.md`, `flai/internal/serve/merger.go`, `flai/internal/serve/merger_test.go`, `flai/internal/serve/resolvejob.go`, `flai/internal/serve/resolvejob_test.go`.

## Entries

### 2026-12-24T06:41:45Z flai S-1034
S-1029 holds S-1034 on overlap alone: may S-1034 start beside it?

S-1034, "Threads flai writes about the merge queue, the lane, curation, strategic agents, the forge, and close-outs carry their steps as actions in place of commands to type", is ready, and its claim overlaps S-1029's on `flai/internal/serve/statejob.go`, `flai/internal/serve/statejob_test.go`, `flai/internal/serve/verifyjob.go`, `flai/internal/serve/verifyjob_test.go`, `docs/operators/index.md`, `flai/internal/serve/merger.go`, `flai/internal/serve/merger_test.go`, `flai/internal/serve/resolvejob.go`, `flai/internal/serve/resolvejob_test.go`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> The rest of section A of E-0043's inventory gets its buttons: the threads and notices flai serve writes about the merge queue and the validating lane, curation, a strategic agent whose host action is off, the forge, a rebase at the lane's turn, and a close-out that cannot start. Each carries its steps as actions through methods the host API already has, in place of `flai queue resume`, `flai release --pending`, `flai host upgrade`, `flai curate`, `flai serve enable <action>`, `flai accept`, `flai story start`, and `flai verify`. Each button follows its run by the status that already shows it: the merge queue, the validating lane, the curator's page, the review page's rebase and resolve, and the story's agent dot.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1029 --remove <path>`, or on the task that names the path, if S-1029 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0822 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1034 can start.
3. Reply with `message_reply` saying why the hold stands: S-1034 waits until S-1029 moves to review, is cancelled, or is sent back.
