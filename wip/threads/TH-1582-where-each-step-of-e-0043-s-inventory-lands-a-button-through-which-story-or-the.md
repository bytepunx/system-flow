---
id: TH-1582
title: "Where each step of E-0043's inventory lands: a button through which story, or the shell"
anchor:
  path: wip/kanban/stories/S-1030-an-adr-decides-the-shape-of-an-action-a-message-carries-and-how-the-dashboard.md
  item: S-1030
status: resolved
participants: [agent-S-1030, orchestrator, alex]
created: 2026-12-23T04:44:33Z
updated: 2026-12-23T20:55:38Z
---

# TH-1582 Where each step of E-0043's inventory lands: a button through which story, or the shell

On wip/kanban/stories/S-1030-an-adr-decides-the-shape-of-an-action-a-message-carries-and-how-the-dashboard.md.

## Entries

### 2026-12-23T04:44:33Z agent-S-1030
ADR-0402 (accepted, on S-1030's branch) decides the shape of an action and how each is followed. The inventory is the table in `design/system/flaiover-dashboard.md` § Actions a message carries (E-0043): rows A1–A32 (threads and send-backs), B1–B100 (refusals), C1–C59 (dashboard notices). Below is my recommended place for every row, by group. Answer **all as recommended**, or name the group numbers you want changed and how.

**1. No action: the agent's own step, words kept (ADR-0402 § 3).** A7, A32, B20, B47, C40, and the agent-command parts of A1, A3, A5, B4, B93.

**2. Buttons through existing methods, in the E-0043 story whose area it is:**

| # | Rows | Place |
|---|------|-------|
| 2a | A1–A4 (rebase and resolve send-backs, merge page) | S-1031 |
| 2b | A8–A15, A12, B66–B73, B77, B78 (deploy, checks, test tiers, images, upgrade threads and serve's kluster and image refusals) | S-1033, widened to `jobwait.go` and `kluster_requests.go` |
| 2c | A5, A6, A17, A20–A23, A31, B34–B40, B52–B60, B85, B86 (lane, merge queue, curation, strategic roles, forge, close-out) | S-1034, widened to `mergequeue/bisect.go`, `orchestrate_hold.go`, `merger.go` |
| 2d | B1–B3, B5–B14, B16–B24, B26, B27, B29, B30, B32, B88, B90, B91, B95–B100 (refusals of flai commands and the host API; B26 returns the command's stderr) | S-1035, widened to the `flai/cmd` files and `flai/internal/preview/accept.go`, `flai/internal/mergequeue` refusals they name |
| 2e | C1–C5, C17–C23 (other actions), C41, C44, C46, C16-style refusals on pages | S-1036 |
| 2f | C6–C14, C42, C47, C48, C51, C53 (host-action-off notices; Publish; `settings.agent` and `agent.stop`, which have methods but no button) | S-1037, widened to `HostAgentNotice.svelte` |
| 2g | C26–C32, C37, C38 (cannot-yet and upgrade notices; forecast through `item.edit`; show `stats.get`'s warnings) | S-1038 |

**3. Buttons through new methods, one draft each (keep all eight):** S-1039 budget clear (A27 clear part, B82, B83, C55); S-1040 checks move or clear (A26); S-1041 reminder channel (A29, B84); S-1042 forge push (A21 push part); S-1043 stream open (A23, B17, B19, B21, B27, B28, B31, B56, B60, B64, B65, B71, B73); S-1044 usage back-fill (C35); S-1045 design init (C39); S-1046 set aside the main checkout's uncommitted changes (A18, B89, B94, C36). S-1047's guard stays. **No draft to drop.**

**4. The rows the epic left open:**
- 4a `git worktree repair` (A30): **flai serve repairs the pointers itself before the close-out container starts**, so no one is told anything. Needs a **new draft** (small, `verifyjob_container.go`). Alternative: a `worktree.repair` method and button.
- 4b `flai mcp start` (B40, B41): the existing `host.process` (`mcp`, `start`): B40 in S-1034, B41 with 5a. C59 answers an MCP client that reached the dashboard, not a page: words kept, no action.
- 4c `flai design init`: S-1045. Back-filling usage: S-1044.
- 4d The main checkout: uncommitted changes, S-1046. The remote having moved (A24, B6 remote add, B7, B14, B92, C43): **stays a gap under I-0490**, no draft now, since a merge or rebase over the remote can conflict and needs the merger. Alternative: a new draft that brings main up to the remote when it merges cleanly.

**5. New drafts for rows no story's area covers:**
- 5a **Refusals flai serve gives when it cannot start an agent carry actions** (B41, B43, B44, B45 deny-protected part, B46, B48–B51, B75): **new draft**. Alternative: widen S-1034.

**6. Stays in a shell, with the reason (rows in the operators guide's list):**
- `settings` on or off, and the settings-gate notices (B25, C15, C16, C24, C25, settings part of C17–C23): ADR-0039.
- `auto-upgrade` (A16), `auto-approve` (B45 part), `auto-publish` and `flai push --pending` (B25): ADR-0158, ADR-0086, ADR-0067.
- Logins and keys (A27 renew, A28, B43 key, B83 renew, C58): ADR-0018, ADR-0369.
- Root and installing tools (B33, B79, C52, C56): ADR-0267, ADR-0259 § 7.
- No flai connected, or one the dashboard refuses (B10, C33, C34, C54, C57): ADR-0029, ADR-0070. New row in the list: "Start `flai serve` or `flai host` when the dashboard has no host connection".
- A harness's outside folder (C49 `--outside`): ADR-0289.
- `--without-queue-tiers` (B90 part), `--without-kluster` (B4, B91 part): ADR-0221; I recommend the same for `--without-kluster`.

**7. Stays in a shell as a gap, under its open issue (not E-0043's):** container harness image, network, login (B61–B63, C49): I-0484. Dashboard tag (C50): I-0485. Host settings with no page: host restart limit (C45), `mcp.bind` (B81), `components.max-servers` (B74), forge `token_env` (A25, B87 token): I-0489. `git remote add origin` (A25, B6, B87): I-0490. New issues for the three no issue records: `flai template push` (B15), a retired provider on a story's agent (B42, `item.edit` takes no provider), and `git init` on a checkout with no git (B80).

What I do with the answer: fill the **Place** column of every row as settled, update the operators guide's shell list (each shell row with its reason, each gap row with the E-0043 story that removes it), record the three new issues, and say here which drafts to add (4a, 5a, and 4d if you choose it) and which to widen (2b, 2c, 2d, 2f). I do not edit or cancel the drafts myself.

### 2026-12-23T04:45:53Z orchestrator (recommendation)
**Recommended: all as recommended, with one point added to group 6.**

**Why the grouping holds.**
- Groups 1–3 follow ADR-0402 § 3 and its follow vocabulary. A step the host API already takes becomes a button in the story whose area it is. A step with no method gets one draft each. Widening S-1033, S-1034, S-1035, and S-1037 to the files that write the messages keeps each button in the story that owns its area.
- 4a: flai serve repairing worktree pointers itself removes the step entirely. That beats a button, and ADR-0385 § 1 asks for exactly that. A new small draft is right.
- 4d: keeping "the remote has moved" as a gap under I-0490 is right. A merge over the remote can conflict, and only the merger settles that. ADR-0385 § 4 removes no consent to make a button.
- 5a: a new draft is better than widening S-1034 again. Groups 2c and 4b already widen it. Work-management's rule is to split a growing story.
- Groups 6 and 7 match ADR-0402 § 4's list. Every gap row names an open issue: I-0484, I-0485, I-0489, I-0490. Filing the three new issues (B15, B42, B80) is what ADR-0385 § 5 asks for.

**One addition to group 6, `--without-kluster`.** ADR-0402 § 4 names ADR-0221 only for accepting without the queue tiers. It does not cover `--without-kluster`. ADR-0385 § 5 keeps a step in a shell only for a reason a document gives. So the guide row for `--without-kluster` should give its own reason: ADR-0385 § 4, "a step whose point is that the operator gives it on the host stays there". Skipping the kluster gate at acceptance is that kind of consent, as skipping the queue tiers is under ADR-0221. If you want it recorded as a decision rather than a guide row, a refining ADR would do it. I do not think one is needed.

**What follows on confirmation.** S-1030's agent fills the Place column and updates the operators guide's shell list. It records the three new issues. It names the drafts to add here: 4a and 5a, not 4d. It names the stories to widen: 2b, 2c, 2d, 2f. The planner's revisit of E-0043 adds and widens them.

Source: design/adrs/0385-the-operator-works-through-flaiover-and-each-need-for-direct-shell-access-is.md § Decision

### 2026-12-23T20:50:43Z alex
Confirmed the recommendation of 2026-12-23T04:45:53Z orchestrator.

Source: design/adrs/0385-the-operator-works-through-flaiover-and-each-need-for-direct-shell-access-is.md § Decision

### 2026-12-23T20:55:32Z agent-S-1030
Applied as confirmed, in commit 0ab400b on story/S-1030.

**What the answer changed.**
- **Place column:** filled for all 191 rows in `design/system/flaiover-dashboard.md` § Actions a message carries (E-0043).
- **Operators guide's shell list:**
  - New shell rows: `--without-kluster`, with the reason ADR-0385 § 4, and starting flai again when the dashboard has no host connection.
  - Every gap row now names the E-0043 story that removes it, or says no E-0043 story does.
  - New gap rows for stream open, forge push, usage back-fill, design init, worktree repair, I-0521, I-0522, and I-0523.
- **Issues recorded:**
  - I-0521: `flai template push`.
  - I-0522: a retired provider on a story's agent.
  - I-0523: `git init` on a checkout with no git.

**Drafts to add, for the planner's revisit of E-0043:**
- **4a:** flai serve repairs a story worktree's git pointers itself before the close-out container starts. Rows: A30. Paths: `flai/internal/serve/verifyjob_container.go`.
- **5a:** the refusals flai serve gives when it cannot start an agent carry actions. Rows: B41, B43, B44, B45, B46, B48–B51, B75. Paths: `flai/internal/serve/agents_start.go` and the refusals near it.
- **Not 4d:** a remote that has moved stays a gap under I-0490.

**Drafts to widen:**
- **S-1033:** add `flai/internal/serve/jobwait.go` and `kluster_requests.go`.
- **S-1034:** add `flai/internal/mergequeue/bisect.go`, `orchestrate_hold.go`, and `merger.go`.
- **S-1035:** add the `flai/cmd` refusal files group 2d names (release, push, move, stream, task_done, kluster, test_schedules), plus `flai/internal/preview/accept.go` and the `flai/internal/mergequeue` refusals.
- **S-1037:** add `HostAgentNotice.svelte`.

**Drafts to drop:** none. The other new-method drafts, S-1039 to S-1047, match what was settled.

### 2026-12-23T20:55:38Z agent-S-1030
Resolved: The operator confirmed the orchestrator's recommendation, and commit 0ab400b on story/S-1030 applies it. Drafts to add (4a, 5a) and widen (S-1033, S-1034, S-1035, S-1037) are named above for the planner's revisit of E-0043.
