---
id: D-0776
title: "S-1015: seven choices for the assisted template upgrade ADR: 6 - I do not want to see every line/block as different when there are bound to be matching contents between a project and new template's…"
kind: recommendation
sources: [TH-1553, S-1015]
topics: [template, cli, dashboard, flai, go, flaiover, sveltekit, conventions, code, all]
paths: [design/adrs/README.md, design/system/template.md, design/adrs/0398-an-assisted-template-upgrade-runs-as-a-session-on-its-own-branch-and-worktree.md]
date: 2026-12-19
status: absorbed
absorbed_by: "design/adrs/0398-an-assisted-template-upgrade-runs-as-a-session-on-its-own-branch-and-worktree.md#2-the-three-versions-and-the-merge-base"
asked_again: []
cited: [S-1016]
---

# D-0776 S-1015: seven choices for the assisted template upgrade ADR: 6 - I do not want to see every line/block as different when there are bound to be matching contents between a project and new template's…

The operator, alex, answered TH-1553 at 2026-12-19T20:50:13Z.

What was asked:

```text
The ADR for E-0042 needs your answer on seven choices. Each lists my recommendation first. Reply with the numbers you take as recommended and the ones you want otherwise, e.g. "all as recommended" or "1a, 2b, ...". I am writing the ADR, proposed, with the recommendations meanwhile, and will change it to your answers before accepting it.
```

The recommendation it overruled:

```text
**Recommended:** all seven as recommended: 1a, 2a, 3a, 4a, 5a, 6a, 7a.

| # | Choice | Why |
|---|--------|-----|
| 1a | Built-in role `merger`, behind host action `template-upgrade` | ADR-0207 makes a role a file that flai runs on the host, behind its own action, held by `flai guard` to the calls and folders its file names. That covers "write only in the upgrade's worktree". A template upgrade is maintenance, not a deliverable increment, so it does not belong on the board. S-1018 and S-1021 are planned on 1a; 1b would mean re-planning both (TH-1552, proposal 2). |
| 2a | State under `.flai-cache/upgrade/`, never committed | Approvals and block decisions only matter while the session runs. Once the upgrade lands, the lock and the summary commit record the outcome. Keeping the state off the branch also keeps it out of the diff the operator approves file by file. If the cache is lost, the fallback is `flai upgrade abandon` and a fresh start. |
| 3a | Block conversation kept with the session's state | Thread anchors are a path plus a heading, on main's files. A block is a line range on the upgrade branch, and it goes away when the session ends. Widening thread anchors would mean a new ADR for a record that nobody reads after the upgrade lands. |
| 4a | Deep pink: a project line the merge drops. Red: a template line the merge drops | This is the only reading of E-0042's outcome 4 that gives the two colours different meanings. The epic names both as deleted lines. Answer 4b only if you meant something else by them. |
| 5a | `--no-ff` merge commit whose message is the summary | E-0042's outcome 6 says to "merge those onto the main branch with a commit that summarizes". `git log --first-parent` on main then shows one commit per upgrade, and the merger's commits stay on the branch. One caveat: the branch's first commit is the raw `--replace-all`, which a plain `git bisect` can land on. Use `--first-parent` when bisecting across an upgrade. |
| 6a | With no base, every differing line is orange and opens a block | ADR-0015 already treats every differing file as a conflict when no lock exists, so 6a extends that rule. 6b is worse: `--relock` hashes the project's current files as if the template had rendered them. Every customization would then read as baseline, which is the loss E-0042 exists to prevent. |
| 7a | Subcommands of `flai upgrade` (`start`, `status`, `diff`, `approve`, `resolve`, `block`, `finish`, `abandon`) and host methods `upgrade.*` | S-1016 to S-1022 already name these in their touches and criteria. `flai upgrade` with no subcommand keeps today's behaviour (S-1017 criterion 7). The visible label "template upgrade" keeps it apart from `flai self-upgrade`, `flai host upgrade`, the auto-upgrade, and the Updates page. |

What you need to do: confirm, or reply with the numbers you want otherwise. S-1015's agent then records your answers and the alternatives in the ADR and accepts it.

Source: design/adrs/0207-a-strategic-role-is-a-markdown-file-under-design-workflows-roles-whose-front.md
```

The operator's answer:

```text
6 - I do not want to see every line/block as different when there are bound to be matching contents between a project and new template's files. Can we avoid showing blocks as different when their equivalent content exists in the template and the project?
```

S-1015 read the reply as choice 6 otherwise and choices 1 to 5 and 7 as recommended, since it named only 6. ADR-0398 records it: content both the project and the new template hold matches however it moved or was wrapped, a run one side alone holds is kept, and with no base only a run where both sides hold different lines at one place is orange and opens a block.

Sources: TH-1553, S-1015 (wip/archive/agents/S-1015.md, Decisions).
