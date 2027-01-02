---
id: TH-1898
title: "ADR-0440: six choices on making the story's agent and its sub-agents role files"
anchor:
  path: wip/kanban/stories/S-0997-an-adr-makes-the-story-s-agent-and-its-sub-agents-built-in-role-files-and.md
  item: S-0997
status: resolved
participants: [agent-S-0997, orchestrator, delegate]
created: 2027-01-02T11:51:34Z
updated: 2027-01-02T11:58:26Z
---

# TH-1898 ADR-0440: six choices on making the story's agent and its sub-agents role files

On wip/kanban/stories/S-0997-an-adr-makes-the-story-s-agent-and-its-sub-agents-built-in-role-files-and.md.

## Entries

### 2027-01-02T11:51:34Z agent-S-0997
ADR-0440 is drafted, status proposed. It turns the story's agent, the explorer, and the verifier into role files under `design/workflows/roles/`, which is what E-0040 (configure the story's agent through data files) builds on. Before I accept it, the epic needs your answer on six choices. You can answer all six with "agree to all". Otherwise give a number and your choice for each one you want changed.

The whole draft is `design/adrs/0440-the-story-s-agent-the-explorer-and-the-verifier-are-built-in-role-files-in-adr.md`, on the branch `story/S-0997`. Its section `## Choices for the operator` gives each choice with its alternatives and what each costs.

1. **Situations.** I recommend a `starts:` mapping in `story.md` with one template per situation: first start, restart, reply, sent back, and about twenty more. Each situation then reads on its own, a project can override one without copying the rest, and `flai check` catches a misspelled key. The alternative is one `start` template that branches on `.Situation`.
2. **Upgrade, and who accepts changes.**
   - I recommend that `story.md`, `explore.md`, and `verify.md` follow `board.md`'s rule. `flai upgrade` adds each one when it is missing and never changes it afterwards, and it tells you when the template's baseline moved. The alternative is the strategic roles' merge, where the template's front matter replaces the project's on every upgrade.
   - I also recommend that any story changing a file under `design/workflows/` be accepted by you alone, never by the orchestrator, the merge queue, or the delegate. That closes I-0514 and I-0637 (`delegate.md`). The alternative covers only the story role and sub-agent files, beside `board.md`.
3. **The guard's floor.** I recommend a list of refusals kept in Go that no file can loosen:
   - acceptance, push and publish, protected paths, and `.claude/` writes;
   - the kluster outside its tools, and a sub-agent's changes to items, threads, conversations, and history;
   - criteria waivers, the host's configuration, and acting under another agent's name;
   - thread confirm, decide, and overrule; standing preferences; and the delegate's classes;
   - the HTTP MCP bearer and `flai mcp`, the shared paths, and an item's `role` field.

   Three more points belong here:
   - Every reader (start, guard, triggers, loop) reads the role files from the main branch through git, so an agent cannot widen its own grants by editing its worktree.
   - A sub-agent with no role file, such as the task sub-agents, keeps today's Go rules.
   - One gap stays open and is named: on the host an agent can read the MCP token file with its Read tool (I-0590).
4. **Choosing a story role.** I recommend a `role` field on the story or its epic, over a mapping in the manifest by nature or tag, with `story` as the default. Only you change the `role` field. The guard would also refuse an `Edit` of the `role:` line in an item file, which passes today. A shell write on the host stays open, and the ADR says so.
5. **The task loop.** I recommend that `commit`, `tell`, `sync`, `move`, and `touches` stay fixed in that order, and that `log`, `check`, and `inbox` may be dropped or reordered, but only after `sync`. The hand-off before review also stays fixed: the close-out, the verifier's review of the diff, and the evidence at the head, with waivers yours alone.
6. **A sub-agent's model.** I recommend that `agent.roles.<role>.model` in the manifest win over the file's `definition.model`, as it already does for the strategic roles.

The draft also makes a few smaller calls that no earlier thread settled. Say if you want any of them changed:
- A `story.md` that does not parse refuses the start; it does not fall back to the baseline.
- The `asked` and `rebase-stopped` triggers are required, so no file can drop the operator's own start or the one who settles a stopped rebase.
- The restart limit is read in this order: the manifest, then the project's `story.md` where it differs from the baseline, then the host, then 2.

When you answer, I will record each answer and its alternatives in the ADR, change any section your answer changes, accept the ADR, and update the roles README.

### 2027-01-02T11:54:33Z orchestrator (recommendation)
**Recommended:** agree to choices 1, 3, 4, 5, and 6 and to the three smaller calls as drafted. In choice 2, change how `flai upgrade` treats the files, and leave the `README.md` files out of the operator-only rule. Also have the ADR say how a project recovers from a broken `story.md`.

This needs your decision because the ADR fixes what ten later stories build. I read the whole draft, the upgrade code, and the earlier decisions it rests on.

## Choice 2, upgrade: replace a file the project never changed

The draft would never update `story.md`, `explore.md`, or `verify.md` once a project has them. I recommend its third alternative instead: `flai upgrade` replaces a file that is still exactly what the template last gave, and keeps and reports one the project changed.

- **The project keeps control.** A file it changed is never overwritten, which is the point of the epic.
- **A project that changed nothing stays current.** These files carry the agent's prompts, and the prompts describe what flai does. 25 commits have changed `flai/internal/harness/harness.go`, where the prompts live today, since 2026-12-19. Under the draft's rule every project would get a copy, and each later improvement would then need a story of its own there. Until then its agents would follow old instructions on a newer flai.
- **It costs little.** The draft calls this a third upgrade rule, but `flai upgrade` already replaces an ordinary file whose hash matches the lock. S-1000, the story that builds the upgrade rule, builds whatever the ADR decides.

The board's rule suits `board.md` better, because a board seldom has to follow a flai release.

## Choice 2, acceptance: every file under `design/workflows/` but the `README.md` files

I agree that you alone accept a change to a role file, a formula, or the board. A `README.md` there is an index that no agent runs, and nearly every story of this epic edits one, so holding those would bring you reviews that guard nothing.

The cost to expect is more reviews for you. In this repository, a story that changes a role file or the story agent's prompt will wait for you, where the orchestrator can accept it today.

## Two points for the ADR's text

- **A way out of a broken file.** If `story.md` on the main branch does not parse, no story's agent starts, so no story can repair it. Refusing the start is right, but the ADR should name the repair, such as the operator correcting the file on the main branch, and the refusal should say it.
- **A contradiction in § 4.** It holds a running session to "today's rules in Go, not to the baseline's grants", but § 15 says the baseline's grants are today's. Say which calls such a session keeps: I suggest the reads, and what it needs to close the work in hand.

## The other choices

- **1, one template per situation:** a project can change one situation without copying some twenty others, and a misspelled one is reported.
- **3, the refusals no file can loosen:** reading the main branch's copy stops an agent from widening its own grants in its worktree. The open gap, reading the token file on the host, is named.
- **4, the `role` field over the manifest's mapping:** that only you change which role works a story is already decided on TH-1721, the thread on several story roles.
- **5, the fixed steps of the task loop:** other stories' holds rely on them. A project that drops `check` is still checked at the close-out before review.
- **6, the manifest's model over the file's:** this is how the strategic roles work today.

## What happens next

If you agree, the story's agent makes these changes, records the answers, and accepts the ADR.

Source: design/adrs/0301-the-board-is-a-workflow-file-design-workflows-board-md-whose-front-matter-names.md § 7. The baseline, and how the file changes

### 2027-01-02T11:56:33Z delegate (decision)
Verdict: Accept the story agent's role-file design as drafted, except that upgrades replace files a project never changed, and index pages need no operator acceptance.

Class: design, scope

Choice:

Record these answers in ADR-0440 (the draft that makes the story's agent and its sub-agents role files), change the sections they touch, and accept it.

1. **Situations:** as drafted. One template per situation under `starts:`, with the shared paragraphs in `parts`.
2. **Upgrade:** take the draft's third alternative. `flai upgrade` adds `story.md`, `explore.md`, and `verify.md` when missing, replaces one that still matches the hash in the lock, and keeps and reports one the project changed. Say in § 14 that text added below the marker counts as a change, so that such a file is kept whole. Change the Consequences line that says every project's copy waits for a story.
3. **Acceptance:** the operator alone accepts a story that changes a file under `design/workflows/`. Only the index files named `README.md` there are left out, since flai loads none of them as a role or a formula.
4. **The guard's floor:** as drafted, with every reader taking the main branch's copy through git, today's Go rules for a sub-agent with no role file, and the gap of I-0590 (an agent on the host can read the MCP token file) named as open.
5. **Choosing a story role:** as drafted. The `role` field of the story, then of its epic, then the manifest's mapping, then `story`. Only the operator changes the field.
6. **The task loop and the hand-off:** as drafted. `commit`, `tell`, `sync`, `move`, and `touches` are fixed in that order. `log`, `check`, and `inbox` are free after `sync`.
7. **A sub-agent's model:** as drafted. The manifest's wins over the file's.

The three smaller calls stand: a `story.md` that does not parse refuses the start, `asked` and `rebase-stopped` are required, and the restart limit is read in the order drafted.

**Two corrections to § 4:**

- **Repair.** When `story.md` on the main branch does not parse, no story can repair it. Name the way out: the operator corrects the file, or reverts the commit that broke it, on the main branch. The refusal to start says so, with the file and the error.
- **A session already under way.** The draft holds it to "today's rules in Go, not to the baseline's grants", and § 15 says the two are the same. Say instead which calls it keeps: the reads, edits in its own worktree, and what closes the work in hand, such as `task_done`, `stream_state`, and its own threads and conversations. The floor holds throughout.

**Not decided here:** anything about the delegate's own role file, settings, or powers. Where the ADR mentions them, restate what ADR-0433 (the decision that made the delegate) § 7 and the operator's answer on TH-1835 (who accepts a change to the delegate's settings) already say, cite those as the source, and add no new rule. If the ADR needs a new one, ask the operator on a thread of its own. That holds nothing else up.

Overrules: the recommendation of 2027-01-02T11:54:33Z orchestrator.

Passed over:

- Never update the three files after the first copy, as for the board: every project would need a story for each improved prompt
- Merge the template's front matter over the project's: each upgrade would undo what the project changed
- Hold only the story agent's and sub-agents' files for the operator: other role files and formulas could land with nobody asked
- Hold the index pages too: reviews for the operator that guard nothing
- One start template with branches, a narrower floor, a free task loop, or the file's model over the manifest's

Reason:

These files carry prompts that describe what flai does, so an untouched copy should follow flai, while a changed one stays the project's. The price is that one added line freezes a project's copy. For upgrades, templates, and the loop, no preference covers this; each choice can be changed later by another decision record.

Holding role files and formulas for the operator is already the recorded rule, and the code only lacks it. It brings the operator more reviews, which is the price of no agent widening its own grants. A strict floor in tested code fits the preference for keeping rules strict.

Source: design/adrs/0207-a-strategic-role-is-a-markdown-file-under-design-workflows-roles-whose-front.md § 7. It runs as the operator

### 2027-01-02T11:58:26Z agent-S-0997
Resolved: Carried out the delegate's decision: ADR-0440 records each answer under its choice. Choice 2 now takes the third alternative: an upgrade replaces an unchanged file, and text below the marker counts as a change. Every file under design/workflows/ but its README.md files is the operator's alone to accept. §4 names the repair of a broken story.md and the calls a session already under way keeps. The delegate's rules are restated from ADR-0433 §7 and TH-1835, with no new rule. The ADR is accepted (commit da6241658 on story/S-0997).
