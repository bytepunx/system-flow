---
id: T-4224
type: task
nature: feature
title: Write the ADR, proposed, that makes the story's agent and its sub-agents built-in role files
status: done
parent: S-0997
owner: alex
created: 2026-12-17T21:07:23Z
updated: 2027-01-02T11:50:45Z
transitions:
  - to: ready
    at: 2027-01-02T11:39:20Z
    by: agent-S-0997
  - to: in-progress
    at: 2027-01-02T11:39:20Z
    by: agent-S-0997
  - to: done
    at: 2027-01-02T11:50:45Z
    by: agent-S-0997
stream: S-0997
tags: [conventions]
touches: [design/adrs/README.md, design/adrs/0440-the-story-s-agent-the-explorer-and-the-verifier-are-built-in-role-files-in-adr.md]
usage:
  source: log
  seconds: 685
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 85
      output: 43489
      cache_read: 6864514
      cache_write: 206535
      cost: 3.5817
    - model: claude-sonnet-5-6
      input: 45
      output: 24631
      cache_read: 1293372
      cache_write: 263290
      cost: 1.034
  strategic:
    - kind: orchestrator
      seconds: 43
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 14
          output: 92
          cache_read: 496280
          cache_write: 109399
          cost: 0.7763
---
# T-4224 Write the ADR, proposed, that makes the story's agent and its sub-agents built-in role files

## Work

Write the ADR with `flai adr new`, status proposed. It refines ADR-0207, ADR-0236, ADR-0250, and ADR-0060. It covers the story role file's fields, situations, and template fields; the sub-agent role files and their generated definitions; the grant, trigger, and task loop vocabularies and the guard's floor; how a story role is chosen; how upgrade and acceptance treat the files; and the baseline. Read `flai/internal/harness/harness.go` (`Prompt`, its `why` switch, and `Request`) for the situations and fields, and `flai/internal/roles/start.go` for how a strategic role's `start` is rendered today. Name too what `Prompt` and the launcher gained after the epic was written:

- a send back on the operator's reply (`SentBack.RepliedIn`), a reply on any thread on a story in progress (`Replied`, ADR-0407 §3), and a rebase that stopped while the story waits in review (`Stays`, ADR-0401 §3), saying for each which trigger entry it falls under;
- who reviews the diff before the move to review (`review`, ADR-0405): the verifier, the agent itself with the verifier off or with no sub-agents, or nobody for a formula's instance.

In choice 2, ask whether the operator-only rule covers the story role and sub-agent files alone or every file under `design/workflows/`. Recommend every file, which I-0514 asks for. In choice 3, name beside the epic's list what the guard refuses in Go today: `flai criteria waive` and `unwaive` (ADR-0379), the host's configuration, and a call under another agent's name (ADR-0143). In choice 5, recommend that the close-out, the review of the diff (ADR-0405), and the evidence at the branch's head (ADR-0404) stay fixed in the hand-off before review.

Write each of the six choices in E-0040's Notes under `Choices for the operator`, with the recommendation first. Waits for no task.

## Done when

- The ADR is in `design/adrs/`, status proposed, with every section the story's criteria 1 to 5 and 7 name.
- `flai check --strict` passes.

## Notes

Added by planner-S-0997 on 2026-12-29, from `harness.go` and the plans of the stories that read this ADR.

Situations and fields that neither criterion 2's list nor the Work names:

- A story begun on another host (`Begun`), and the operator's own start, plain or past a hold or a full limit (`Started`, `Past`).
- What varies inside a situation: shares (`Shares`, ADR-0134), outside folders (`Outside`, ADR-0289), and sub-agents turned off (`DisabledRoles`, ADR-0372).
- Whether a situation carries the whole workflow. A new session does; a resumed one keeps its first prompt and gets only `rules` (D-0810).
- The probe (`Probe`) works no story. Say whether its prompt stays in Go.

Points the later stories assume and this ADR decides:

- **S-0999:** the heading under `## Project additions` that adds to one situation.
- **S-0998, S-1001:** whether `story.md`, `explore.md`, and `verify.md` stay out of the strategic roles' list (`roles.Load`, `roles.Baseline`), as both stories assume.
- **S-1001:** `agent.roles.<role>.enabled: false` still turns a sub-agent off over the story role's list, in a story's session alone (ADR-0372 §4, TH-1533).
- **S-1003:** the order of the restart limit. Recommend the order below, as confirmed on TH-1535. It replaces the one these Notes gave before, with the project's `story.md` always over the host.
  1. The manifest's `agent.auto_restarts`.
  2. The project's `story.md`, where its `auto_restarts` differs from the baseline's.
  3. The host's `agent.auto_restarts`.
  4. The baseline's 2.
  - The template ships `story.md` with 2. Counted always, it would drop a host's 5 to 2 on upgrade, with nobody choosing it. ADR-0368 says nothing breaks for an existing host.
  - One limit: a project that wants exactly 2 over its host's value sets it in the manifest.
  - The alternative: the role's value under the host's. It is simpler, but editing `story.md` then does nothing on a host that sets a limit.
  - This refines ADR-0368 too, which the Work does not list: its §2 fixes the order as manifest, host, then 2, and its §3 names only the sources `project`, `host`, and `default`.
- **A project's file that does not parse.** A strategic role then runs the baseline (`roles.Builtin`), which could grant a story's agent more than the project's file does. Recommend refusing the start, naming the file, and holding a session under way to the guard's floor.

What S-1002 assumes under choice 3. Added by planner-S-1002 on 2026-12-31, as confirmed on TH-1534. The operator still settles it with the six choices in T-4225.

- **Which copy of the role files flai and the guard read.** Recommend the main branch's, read with git. This replaces the main checkout's copy, which these Notes recommended before.
  - ADR-0207 §7 has a role file change only through a story the operator accepts. The worktree's copy breaks that, since the story's agent can edit it.
  - A story's container mounts the main checkout's `.git` (ADR-0246) and not its `design/` (ADR-0253), so git reads the file there and on the host with no new mount.
  - Name one copy for every reader, so that a session is not started from one text and held to another: `flai serve`'s start (S-0998), the guard (S-1002), the triggers (S-1003), the task loop (S-1004), and a second role (S-1005). ADR-0413 §2 has the HTTP MCP server judge by the main checkout's copy, so refine it for the story role.
  - One effect: an uncommitted edit of a role file in the main checkout grants nothing until it is committed.
  - The alternative: mount the main checkout's roles folder in the container. That needs a new ADR and one more task in S-1002.
- **A sub-agent with no role file**, such as `general-purpose` or the fork. Recommend today's rules in Go, unchanged (ADR-0060). The alternative, refusing it everything but reads, would stop the task sub-agents from editing code.
- **The story role's `files`.** Recommend that the worktree needs no entry, as today. ADR-0207 §2 refuses the project root, `.claude/`, and `design/workflows/` in `files`, so the story role could not list its own worktree. The floor still holds the protected paths inside it.

Who may change which role works a story, under choices 3 and 4. Added by planner-S-1005 on 2026-12-31, as confirmed on TH-1721. The operator still settles it with the six choices in T-4225.

- **Recommend the operator alone.** A role decides what an agent may do, so an agent that set its own story's role could widen its grants. ADR-0096 §2 is the precedent: no agent changes the shared paths. `flai guard` refuses the item's `role` field, in `flai edit` and `item_edit`, to every session flai serve started and to every sub-agent, whatever a role file grants.
- **The manifest's mapping has the same effect.** Recommend that the operator alone accepts a story that changes it.
- **A gap to settle.** An `Edit` of the `role:` line in the item's file passes the guard today, since ADR-0298 judges only a `Write` of the whole file. Refuse that edit too, or say it is left open. Say the same of a story created with a role, and of a write through the shell.
- **The alternative:** planners may also set the field on a draft. The orchestrator can finalize drafts, so a role an agent chose could then stand without the operator seeing it.

What S-1004 assumes under choice 5, the task loop. Added by planner-S-1004 on 2027-01-01, as confirmed on TH-1536. The operator still settles it with the six choices in T-4225.

- **`tell` is a fixed step.** Recommend it after `commit` and before `sync`. Choice 5 names it neither fixed nor free.
  - It messages each other open story whose claim covers what the commit changed, and it reads the commit the close just made. After a sync that stopped on conflicts, a second call has nothing to commit, so a later `tell` would lose the notice.
  - It never stops a close, so a fixed `tell` costs a project nothing.
  - The alternative: a project may leave it out. Other stories then learn of the change from a trial merge that conflicts (ADR-0121), or when it lands.
- **A close reads the main branch's `story.md`**, as the point above on which copy is read says for every reader. One effect to name in the ADR: a story that changes the loop closes its own tasks by the old loop until it lands.
- **The ADR refines ADR-0107 too**, which the Work does not list. ADR-0107 fixes the steps of a close and their order, and S-1004 makes them data.

Added by planner-E-0040 on 2027-01-02. The first list is from the code on main at `f26ff7b8f`. The second holds answers the delegate confirmed in the operator's place. Each is still settled with the six choices in T-4225.

What `Prompt` and the launcher gained since 2026-12-29, for the situations and their fields:

- **A send back with no thread** (`SentBack.Job`, ADR-0432). `startRecordSentBack` in `flai/internal/serve/sendback_record.go` starts the agent from the job's record. Recommend the send back's trigger entry, and a situation of its own, since there is no thread to read.
- **A decision of the delegate's** (`SentBack.Decided`, ADR-0433 §5), on the agent's question, on a reply in progress, and on a send back from review. Recommend a field of those situations, not a situation.
- **An act the decision left the operator, now done** (`SentBack.ActDone`, ADR-0436). The thread is resolved, so the agent is told to write nothing on it. Recommend a field too, under the thread's trigger entry.
- **A stopped rebase in a container** (`staysInContainer`, ADR-0428 §4), whose text differs from the host's throughout.
- **A dated block whose date has come** (ADR-0418). `flai serve` closes the block and the story starts in pull order. Recommend the pull's trigger entry.

What the delegate confirmed on 2027-01-02:

- **The heading of an addition** (TH-1531): `### Start prompt: <situation>`. A `### Start prompt` with no situation is `roles.file` in `story.md`, since it names nothing to add to.
- **A name an older flai does not know** (TH-1536), such as a field a later story of E-0040 adds. flai passes over it with a warning and still starts the agent, as ADR-0427 has it for the workflow file, and `flai check` still fails on it.
  - An unknown name among the grants or triggers allows nothing and starts nothing. A call with a condition flai does not know is dropped whole, not only the condition.
  - The story role's field names join `flai/internal/workitem/front-matter-fields.txt`, so that the first release with a new field raises `flai.minimum`.
  - A file broken in any other way still refuses the start.
- **The HTTP MCP server's bearer and `flai mcp`** (TH-1534), under choice 3: the floor refuses a story's agent both. Name the gap that stays: on the host an agent can still read the token's file with its harness's Read tool (I-0590).
- **The manifest's mapping** (TH-1721), under choice 4: the operator alone accepts a story that changes it, and S-1005 builds the rule.

Also for choice 3. Since ADR-0433 the guard refuses every session `flai serve` starts more calls in Go: `flai thread confirm`, `decide`, and `overrule`, `flai preference add` and `strike`, and a change of the delegate's classes. Name them in the floor.

Also for choice 2. Every file under `design/workflows/` would hold `delegate.md` too, which closes I-0637. S-1234 was drafted for that issue alone.
