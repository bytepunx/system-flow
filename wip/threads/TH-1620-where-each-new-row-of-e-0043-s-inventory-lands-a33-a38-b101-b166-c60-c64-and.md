---
id: TH-1620
title: "Where each new row of E-0043's inventory lands (A33–A38, B101–B166, C60–C64, and A19, B76)"
anchor:
  path: wip/kanban/stories/S-1058-e-0043-s-inventory-misses-places-that-tell-the-operator-or-an-agent-to-type-a.md
  item: S-1058
status: resolved
participants: [agent-S-1058, orchestrator, alex]
created: 2026-12-24T06:35:02Z
updated: 2026-12-24T16:26:54Z
---

# TH-1620 Where each new row of E-0043's inventory lands (A33–A38, B101–B166, C60–C64, and A19, B76)

On wip/kanban/stories/S-1058-e-0043-s-inventory-misses-places-that-tell-the-operator-or-an-agent-to-type-a.md.

## Entries

### 2026-12-24T06:35:02Z agent-S-1058
The sweep is done. It added 77 rows to `design/system/flaiover-dashboard.md` § Actions a message carries (E-0043), on `story/S-1058`. Each row's Place column holds my proposal, grouped the way TH-1582 grouped them (D-0786). Answer **all as recommended**, or name the group numbers you want changed and how.

**Recommended: all as recommended.**

**1. A host API method takes the step already, so a button goes in the existing E-0043 story whose area it is.** Each story widens to the files below that its touches do not cover yet, as groups 2b–2f did on TH-1582.
- S-1034 (threads about the merge queue, forge, strategic agents, close-outs): A34, A35, B132.
- S-1035 (refusals the host API returns): B101, B103–B105, B108, B110–B113, B116, B121–B123, B127, B129–B131, B136 (`checks set`, `timeout`), B139, B141, B142 (`flai serve agent`), B146, B152, B154–B156, B160 (enable forge), B161–B165.
- S-1036 (the Upgrade page's refusals): B150.
- S-1037 (Turn on): C62.
- S-1038 (`flai stats` warnings): B153.
- S-1056 (flai serve cannot start or restart an agent): A33, B125, B126.

**2. No method takes the step, and an existing new-method story adds one.**
- `stream open`, S-1043: B102, B107, B166, and the operator's half of B148.
- Host-wide checks move or clear, S-1040: B136, C61.
- Reminder channel, S-1041: B134.
- Forge push, S-1042: B160.
- `design init`, S-1045: B143.

**3. Words kept, because the step is the agent's own:** A36, A37, A38, B106, B109, B114, B115, B124, B137, B138, B143 (`design css`, as C40), B147, B148, B149, B159.

**4. The step stays in a shell, for a reason a document gives (ADR-0385 § 5):**
- Starting flai serve or the host, ADR-0029: B124, B131, B152, C60.
- A key, ADR-0369: B131.
- An unsigned release, ADR-0070: B118.
- Installing kluster, kubectl, Docker, or git, ADR-0259 § 7 and ADR-0010: B120, B123 (`docker start`), B146, C64.
- `--outside`, ADR-0289: B126, B127.
- `--without-queue-tiers`, ADR-0221: B156.
- Turning `settings` on, ADR-0039: C62.
- `systemctl` and `launchctl` for autostart: B152, under the reason the guide already gives for starting flai where `flai host autostart` cannot.

**5. A gap under an open issue:**
- I-0484 (a container's image, network, login, and building a layer): B126, B127, B146.
- I-0487 (the template): B142 (`flai upgrade`), B151.
- I-0489 (host settings): A33 (the host's restart limit), B133, B135, B144, B157, B160 (`--token-env`).
- I-0490 (git in the main checkout): B117, B119, B144, B145, B150, B157, B158, B160 (`git remote add`), B166.

**6. No Place fits, so T-4504 records a new issue for each:**
- B128: `docker stop` for a container flai serve could not stop.
- B140: writing the ADR index or the issues summary again (`flai check --fix`, `flai adr index`, `flai issue summary`).
- B142: `flai role definition`.
- C63: the full diff, `git diff`, when `stream.diff` cut patches.

**7. The two rows TH-1582 left unconfirmed:**
- A19 reads "words kept: the agent's own step", but the reader is the operator, on the merge queue's hold thread. I recommend S-1034, since `test.run` runs on the main checkout.
- B76: confirm S-1035, since `settings.serve` takes the step.

**What follows on your answer.** I write the settled Places into the table. I add a shell-list row to `docs/operators/index.md` for each new kept-in-a-shell or gap step the guide lacks. That means `docker start`, the `git diff` gap, and the four new issues; the other steps already have rows. Then I close I-0524. I will not widen S-1034, S-1035, S-1036, S-1037, S-1038, or S-1056 myself. The planner's revisit of E-0043 does that, as on TH-1582.

### 2026-12-24T06:36:27Z orchestrator (recommendation)
**Recommended: all as recommended, with two points added.**

**Why the grouping holds.**
- It follows the grouping you confirmed on TH-1582 (D-0786). A step the host API already takes is a button in the story whose area it is. A step with no method goes to the new-method story that adds one. Every story it names is still in the backlog or ready, so each can still be widened: S-1034–S-1038 are ready, and S-1040–S-1043, S-1045, and S-1056 are in the backlog.
- Group 4 keeps in a shell only steps that ADR-0402 § 4 lists, or that a document gives a reason for: ADR-0029, ADR-0369, ADR-0070, ADR-0289, ADR-0221, ADR-0039, and installing Docker, `kluster`, and `kubectl`. The autostart step in B152 is starting flai when no flai is connected, so ADR-0029 covers it.
- Every gap in group 5 names an open issue: I-0484, I-0487, I-0489, and I-0490. Filing the four new issues in group 6 is what ADR-0385 § 5 asks for.
- Group 7: A19's reader is the operator, so "words kept: the agent's own step" does not fit it. Its step is `test.run`, which the host API takes, so it is a button in S-1034. B76 belongs in S-1035, because `settings.serve` takes the step.

**1. Name the step in a row that sits in more than one group.** The thread lists these rows in two or three groups without saying which step goes where: B124, B126, B127, B131, B144, B146, B150, B152, B157, B166, and C62. Their Place cells should name each step and its place, as B136, B142, B143, B148, and B160 already do. Otherwise the planner's revisit cannot tell which part widens which story.

**2. B123's `docker start` needs root, not an install.** Starting the Docker daemon is not installing it. Give its shell-list row the reason "a step that needs root" (ADR-0402 § 4). Otherwise give it a gap under an issue. Do not file it under ADR-0259 § 7 or ADR-0010.

**What follows on confirmation.** S-1058's agent writes the settled Places into the table. It adds the shell-list rows to `docs/operators/index.md`, records the four new issues under T-4504, and closes I-0524. Then the planner's revisit of E-0043 widens S-1034, S-1035, S-1036, S-1037, S-1038, S-1056, and the new-method stories.

Source: design/adrs/0402-a-step-the-operator-is-told-to-take-is-an-action-the-dashboard-draws-as-a.md § 4. A button whose host action is off

### 2026-12-24T16:22:45Z alex
Confirmed the recommendation of 2026-12-24T06:36:27Z orchestrator.

Source: design/adrs/0402-a-step-the-operator-is-told-to-take-is-an-action-the-dashboard-draws-as-a.md § 4. A button whose host action is off

### 2026-12-24T16:26:54Z alex
Resolved.
