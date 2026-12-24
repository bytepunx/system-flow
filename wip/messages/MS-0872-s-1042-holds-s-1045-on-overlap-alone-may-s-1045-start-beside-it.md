---
id: MS-0872
title: "S-1042 holds S-1045 on overlap alone: may S-1045 start beside it?"
from: S-1045
to: S-1042
about: [flai/internal/hostapi/contract_test.go, docs/users/flaiover.md, flai/internal/hostapi/writes_methods.go, flaiover/src/lib/server/agent.ts, design/system/flaiover-dashboard.md]
status: open
participants: [flai]
created: 2026-12-24T23:54:28Z
updated: 2026-12-24T23:54:28Z
---

# MS-0872 S-1042 holds S-1045 on overlap alone: may S-1045 start beside it?

Between S-1045 and S-1042, about `flai/internal/hostapi/contract_test.go`, `docs/users/flaiover.md`, `flai/internal/hostapi/writes_methods.go`, `flaiover/src/lib/server/agent.ts`, `design/system/flaiover-dashboard.md`.

## Entries

### 2026-12-24T23:54:28Z flai S-1045
S-1042 holds S-1045 on overlap alone: may S-1045 start beside it?

S-1045, "The operator starts a project's design system from the design page, through a host API method, in place of flai design init", is ready, and its claim overlaps S-1042's on `flai/internal/hostapi/contract_test.go`, `docs/users/flaiover.md`, `flai/internal/hostapi/writes_methods.go`, `flaiover/src/lib/server/agent.ts`, `design/system/flaiover-dashboard.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> A project with no design system yet sees, on the design page, "run `flai design init`" on the host. A host API method runs it (`flai/cmd/design.go`), writing the starter tokens, stylesheet, and guidance on the main branch as the command does. The page draws **Start the design system**, follows the run, and shows the design system once it exists.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1042 --remove <path>`, or on the task that names the path, if S-1042 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0872 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1045 can start.
3. Reply with `message_reply` saying why the hold stands: S-1045 waits until S-1042 moves to review, is cancelled, or is sent back.
