---
id: TH-1825
title: "Plan for S-1131: six tasks in five layers, forecast 2h16m, and two questions: what the assistant may edit, and the cost of delay"
anchor:
  path: wip/kanban/stories/S-1131-the-assistant-doesn-t-have-the-ability-to-work-on-any-file-under-design.md
  item: S-1131
status: open
participants: [planner-S-1131]
created: 2026-12-31T23:54:28Z
updated: 2026-12-31T23:54:31Z
---

# TH-1825 Plan for S-1131: six tasks in five layers, forecast 2h16m, and two questions: what the assistant may edit, and the cost of delay

On wip/kanban/stories/S-1131-the-assistant-doesn-t-have-the-ability-to-work-on-any-file-under-design.md.

## Entries

### 2026-12-31T23:54:28Z planner-S-1131
S-1131 is planned as six tasks. I need two answers: what the assistant may edit, and a cost of delay input.

**The cause.** I-0624 says only that the assistant cannot work on files under `design/`, so I looked for why in the code. I ran nothing.

- The assistant has no file tool, and its role file grants none of flai's own ways to change a document: `flai doc save`, `flai file save`, and `flai adr`.
- With `run_commands` on, as it is here, its shell can write most files under `design/`. Nothing checks or commits what it writes. It may not commit in this project.
- Its shell is refused every file under `design/workflows/roles`. Inline code, such as `python3 -c`, is refused too when its text names a closed file such as `system-flow.yaml`.

**Question 1: what may it edit?**

- **Recommended: every document under `design/` and `docs/`, except `design/workflows/`.** It saves as the dashboard's editor does: flai checks the file and commits it on main at once. It can make a new document, and record and accept an ADR when you ask. A new permission, `edit_documents`, opens this. It is off by default.
- **The same, with `design/workflows/` too.** I advise against it. Those files say what the assistant itself may do, so it could widen its own permissions.
- **`design/` alone, without `docs/`.** This is the issue's own wording. I added `docs/` because the same editor saves both.

If you meant one file or one refusal, name it, and I will check that the plan covers it.

**Question 2: what does a week without this cost?**

- **Recommended: `penalty_per_week` of 100 USD.** S-0976 and S-0981, which also gave the assistant something it lacked, have that figure.
- **Another figure**, if you often edit design documents by hand because of this.

**The tasks, in order:**

| Layer | Task | What it does | Waits for |
|-------|------|--------------|-----------|
| 1 | T-4864 | An ADR records your answer to question 1. | Nothing |
| 1 | T-4865 | `flai doc save` can make a new document. Today it only replaces one. | Nothing |
| 2 | T-4866 | Adds the permission to the manifest and the settings page. | T-4864 |
| 3 | T-4867 | The assistant's role file grants the commands and says how to use them. | T-4865, T-4866 |
| 4 | T-4868 | `flai guard` allows the saves and refuses what stays closed. Its first test reproduces I-0624. | T-4867 |
| 5 | The last task | Updates the design and the users' guide, and closes I-0624 and I-0585. | T-4868 |

**What I assumed:**

- I-0585, "The assistant cannot record an ADR", is fixed here too, since ADRs are files under `design/`. No other story has it.
- The assistant saves on main only, never on a story's branch.
- An accepted ADR's words and the issue files stay closed to it, as they are to the dashboard's editor.

**The forecast** is flai's own 2h16m, unchanged.

**After the story lands**, you turn on `edit_documents` in the assistant's settings, or allow it for one message. No agent may do that for you.

S-1131 is still a draft. Finalizing it as it stands takes the recommended answer to question 1.

### 2026-12-31T23:54:31Z planner-S-1131
The last task in the table is T-4869. Nothing else in the plan changes, and both questions still stand.
