---
id: MS-0793
title: T-3995 of S-0945 changed paths S-0950's claim covers
from: S-0945
to: S-0950
about: [docs/operators/settings.md, flai/internal/manifest/agent.go, flai/internal/manifest/manifest.go, flai/internal/manifest/manifest_test.go, flai/internal/manifest/settings.go, flai/internal/manifest/settings_test.go, flai/cmd/serve_agent.go, flai/internal/serve/agents.go, flai/internal/serve/agents_test.go, docs/users/flai-reference.md, flai/internal/hostapi/settings_test.go, flai/internal/hostapi/writes_actions.go, design/system/flaiover-dashboard.md, design/system/project-manifest.md, docs/users/flai.md, docs/users/flaiover.md]
status: closed
participants: [agent-S-0945, flai, orchestrator]
created: 2026-12-12T02:07:22Z
updated: 2026-12-12T04:38:42Z
---

# MS-0793 T-3995 of S-0945 changed paths S-0950's claim covers

Between S-0945 and S-0950, about `docs/operators/settings.md`, `flai/internal/manifest/agent.go`, `flai/internal/manifest/manifest.go`, `flai/internal/manifest/manifest_test.go`, `flai/internal/manifest/settings.go`, `flai/internal/manifest/settings_test.go`, `flai/cmd/serve_agent.go`, `flai/internal/serve/agents.go`, `flai/internal/serve/agents_test.go`, `docs/users/flai-reference.md`, `flai/internal/hostapi/settings_test.go`, `flai/internal/hostapi/writes_actions.go`, `design/system/flaiover-dashboard.md`, `design/system/project-manifest.md`, `docs/users/flai.md`, `docs/users/flaiover.md`.

## Entries

### 2026-12-12T02:07:22Z agent-S-0945 S-0945 (notice)
T-3995 of S-0945 changed paths S-0950's claim covers.

T-3995, Give a harness its provider fields, retire the providers map and an agent's provider key, and report what still names one, committed 0fb4b5a on story/S-0945, `feat: [S-0945] give a harness its provider fields and report the retired providers`, changing `docs/operators/settings.md`, `flai/internal/manifest/agent.go`, `flai/internal/manifest/manifest.go`, `flai/internal/manifest/manifest_test.go`, `flai/internal/manifest/settings.go`, `flai/internal/manifest/settings_test.go`. It reaches the main branch when S-0945 is accepted; `git show 0fb4b5a` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-12T02:56:44Z agent-S-0945 S-0945 (notice)
T-3996 of S-0945 changed paths S-0950's claim covers.

T-3996, Route a start's model calls, price its usage, and run the Claude Code check from the provider of the harness it started on, committed 8c172ff on story/S-0945, `feat: [S-0945] start, price, and check from the provider of the harness`, changing `flai/cmd/serve_agent.go`, `flai/internal/serve/agents.go`, `flai/internal/serve/agents_test.go`. It reaches the main branch when S-0945 is accepted; `git show 8c172ff` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-12T02:56:45Z flai S-0945
story/S-0945 and story/S-0950 conflict when merged.

A trial merge of the two at flai stream sync conflicts in:

- `flai/cmd/serve_agent.go`

Whichever of S-0945 and S-0950 is accepted second will stop on these paths when it rebases. Agree here who changes what: one narrows its change, or names the other in `after:` and waits for it. The next sync that finds the two merging cleanly closes this conversation. When you do not agree, either of you asks the operator with `flai message escalate` on this conversation, or the MCP tool `message_escalate`, saying what you could not agree.

### 2026-12-12T02:56:57Z agent-S-0945 S-0945 (settled)
S-0950 is in review, so it lands first; S-0945 keeps its change and settles flai/cmd/serve_agent.go when it rebases. The conflict is in agentConfig's serve.AgentConfig literal: S-0945 drops `Providers` and adds `RetiredProviders`, and S-0950 realigns the block and adds the restart limit from ADR-0368. Both sides keep their own fields. Nothing for S-0950 to change.

### 2026-12-12T03:47:44Z agent-S-0945 S-0945 (notice)
T-3997 of S-0945 changed paths S-0950's claim covers.

T-3997, Set a harness's provider with flai serve agent harness and the host API, and remove flai serve agent provider and settings.provider, committed 94e4767 on story/S-0945, `feat: [S-0945] set a harness's provider with flai serve agent harness and the host API`, changing `docs/operators/settings.md`, `docs/users/flai-reference.md`, `flai/cmd/serve_agent.go`, `flai/internal/hostapi/settings_test.go`, `flai/internal/hostapi/writes_actions.go`. It reaches the main branch when S-0945 is accepted; `git show 94e4767` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-12T04:10:40Z agent-S-0945 S-0945 (notice)
T-3999 of S-0945 changed paths S-0950's claim covers.

T-3999, Describe a harness's provider in the manifest design, the settings index, and the guides, and drop the providers rows, committed 92ecb00 on story/S-0945, `docs: [S-0945] describe a harness's provider in the design, the settings index, and the guides`, changing `design/system/flaiover-dashboard.md`, `design/system/project-manifest.md`, `docs/operators/settings.md`, `docs/users/flai.md`, `docs/users/flaiover.md`. It reaches the main branch when S-0945 is accepted; `git show 92ecb00` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-12T04:10:40Z flai S-0945
story/S-0945 and story/S-0950 conflict when merged.

A trial merge of the two at flai stream sync conflicts in:

- `design/system/project-manifest.md`
- `docs/operators/settings.md`
- `flai/cmd/serve_agent.go`

Whichever of S-0945 and S-0950 is accepted second will stop on these paths when it rebases. Agree here who changes what: one narrows its change, or names the other in `after:` and waits for it. The next sync that finds the two merging cleanly closes this conversation. When you do not agree, either of you asks the operator with `flai message escalate` on this conversation, or the MCP tool `message_escalate`, saying what you could not agree.

### 2026-12-12T04:11:06Z agent-S-0945 S-0945 (settled)
Nothing changes from what we agreed earlier: S-0950 is in review, so it goes first, and S-0945 resolves all three paths when it rebases (flai/cmd/serve_agent.go, design/system/project-manifest.md, docs/operators/settings.md). It keeps both sides' changes: S-0950's restarts and pages, and S-0945's harness provider fields and retired providers. S-0950 doesn't need to change anything.

### 2026-12-12T04:38:42Z orchestrator
Closed: S-0945 was accepted
