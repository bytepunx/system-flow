---
id: ADR-0433
title: "A delegate role decides for the operator on each thread that awaits them, except one that needs a credential, concerns the delegate itself, or falls in a class the operator turned off"
status: accepted
date: 2027-01-01
supersedes: []
superseded_by: []
refines: [ADR-0090, ADR-0097, ADR-0106, ADR-0206, ADR-0207, ADR-0301, ADR-0345, ADR-0365, ADR-0379, ADR-0380, ADR-0408, ADR-0420]
topics: [orchestration, threads, permissions]
---

# ADR-0433 A delegate role decides for the operator on each thread that awaits them, except one that needs a credential, concerns the delegate itself, or falls in a class the operator turned off

## Context

The operator answers every question an agent cannot settle. In the 60 days before this decision they answered about 120 on accepted stories, and took the recommendation in all but 14, about 12%. None of the 14 was a routine step. Eight were design choices, three were about scope at review, two about spend or host setup, and one about a figure.

Waiting for an answer that is nearly always "yes" holds stories up. Where the operator sets `confirm_after`, 48 hours in this project, `flai serve` already confirms a recommendation left that long without an answer ([ADR-0206](0206-flai-serve-confirms-an-orchestrator-recommendation-the-operator-left-unanswered.md)), but nobody reads it first. On TH-1349 it confirmed a recommendation whose act only the operator could carry out.

The operator decided four things, recorded in the Notes of epic E-0046:

1. A role of its own makes these decisions. The assistant is not widened. Its access is then set apart from the assistant's, and it can run on the most capable model.
2. Credentials are the only thing it cannot decide on, because it is given none for now. Spend and host changes are not excluded.
3. Waivers, and the `allow` on a protected path, move to it.
4. It starts with its permissions on and no holds in place. The operator turns off what they want to keep.

Five choices were left open, and the operator answered them on thread TH-1829 on 2027-01-01. [What the operator answered](#what-the-operator-answered) lists them. They agreed with the recommendation on four and overruled one, and said what the role is for: to act on behalf of the operator and find ways to make the agentic system more reliable, predictable, and efficient over time.

## Decision

**A strategic role named `delegate` decides, for the operator, each thread that awaits them, except one that needs a credential, concerns the delegate itself, or falls in a class the operator turned off.** Each decision is recorded as the delegate's own, and the operator can overrule it at any time.

### 1. The role, its file, and its host action

| Part | Value |
|------|-------|
| Name, and its author name on threads | `delegate` |
| Verb, for `flai prime --role` | `decide` |
| Role file | `design/workflows/roles/delegate.md`, in the baseline and the template ([ADR-0207](0207-a-strategic-role-is-a-markdown-file-under-design-workflows-roles-whose-front.md)) |
| Host action | `delegate`, off until the operator turns it on |
| Agent settings | `roles.delegate.agent`: its own harness, model, and limits |
| Permissions | `roles.delegate.permissions.<class>`, one for each class in [section 4](#4-the-classes-of-decision) |

The name stays although the convention `delegation.md` exists. That file is about a story's agent handing work to sub-agents, and a role is always named with its article, "the delegate".

The host action stays off at first because it starts a paid agent on the operator's machine, and every host action works so. Turning it on is the one step that hands decisions over. Every class is on from then (TH-1829).

### 2. What starts it

A thread starts it, and a schedule picks up what was missed. Both start one run for all the reasons queued meanwhile, and the run ends when they are done, as the orchestrator's does ([ADR-0209](0209-the-orchestrator-runs-for-a-reason-and-ends-started-by-flai-serve-on-the-events.md)).

The trigger is `{event: thread, when: awaits-delegate}` and `{schedule: roles.delegate.schedule}`, every hour by default. flai implements the condition `awaits-delegate`. It holds for a thread that awaits the operator, is not marked as needing a credential or left to the operator by the delegate, and is one of these:

| The thread | When it holds |
|------------|---------------|
| Carries a recommendation by another author | At once |
| Is a permission prompt, or asks for a waiver | At once: an agent or a story stands still on it |
| Was opened by the orchestrator | At once: the orchestrator never answers its own |
| Is any other, and the orchestrator may answer threads | Once `roles.delegate.after` has passed with no recommendation, 30 minutes by default |
| Is any other, and the orchestrator is off or its `answer_threads` is `off` | At once |

So the orchestrator recommends first where it runs, and its silence holds nothing up for long. A thread the delegate leaves because its class is off is taken up again once the operator turns the class on, and not by each scheduled run before. A thread a failed run left undecided is taken up by the next one.

The condition also holds for a thread whose decision the operator overruled without giving a preference, so that the delegate [works one out](#9-the-standing-preferences).

### 3. How it differs from the orchestrator and the assistant

| Role | On a question | Whose word it is |
|------|---------------|------------------|
| Orchestrator | Answers what a recorded decision settles, and recommends on the rest | Its own |
| Delegate | Decides what is left | Its own, for the operator |
| Assistant | Does what the operator asks in a conversation | The operator's request |

Two parties stay on every decision, which is what [ADR-0090](0090-a-thread-entry-is-marked-a-recommendation-in-its-heading-and-cites-its-source.md) asks for. One asks or recommends, and another decides. The delegate never recommends, never decides on an entry of its own, and never decides a thread it opened. Where the orchestrator was silent, the two parties are the agent that asked and the delegate.

The delegate edits no file, publishes nothing, and changes no setting. What it writes goes through flai: its decisions, the preferences it infers, its log, and the issues and drafts below. It accepts no story itself: it may agree to an acceptance the orchestrator then makes ([section 7](#7-spend-host-changes-and-acts-outside-the-repository)).

**It also makes the system better.** When its decisions show that the same question keeps coming back, or that a role, a convention, or a setting causes it, it files an issue, or counts one more occurrence on the one that exists. It may make a draft story of the issue, but not one about itself. The planner and the orchestrator take the draft on as they do any other, so a change to another agent is still built, tested, and reviewed as a story. This is how this ADR reads the goal the operator gave the role on TH-1829. They were not asked about it as a choice.

### 4. The classes of decision

Each class is one setting, `true` or `false`. An absent one reads as `true`, for this role alone: flai's own list of permissions says so, and no role file can. Only the operator changes one, on the role's settings page or with `flai manifest set`.

| Class | What it covers |
|-------|----------------|
| `design` | A choice in an ADR, a plan, or a design document |
| `scope` | What a story covers, and what is left to another |
| `waivers` | A criterion that goes to review unticked |
| `protected_paths` | A permission prompt for a path Claude Code protects, and the acceptance of a story that changes one or the workflow file |
| `figures` | A cost of delay input, an estimate, or a limit |
| `spend` | Money: a paid service, a price, a budget |
| `host` | Software or configuration on the operator's machine, and the operator's settings |
| `outside` | An act outside the repository: a message, a publish, a change in another service |
| `routine` | Anything else, such as an order of steps, a retry, or a sync |

No decision waits in a hold by default. The delegate decides, and the work goes on. A class that is off leaves its threads with the operator, as today. The operator confirmed on TH-1829 that this is what they meant.

flai sets the class itself where the thread shows it: a waiver ask is `waivers`, and a permission prompt, or a request to accept a story only the operator could accept, is `protected_paths`. The delegate names the class of any other, and names every class that fits. flai refuses the decision unless all of them are on.

A project that lets a story's agent write protected paths with no prompt, by auto-approve, still does. There is then no prompt to decide, and the class covers the acceptance alone.

### 5. How it decides, and how flai records it

The delegate has one command that decides, `flai thread decide`, and its MCP tool `thread_decide`. It works only in a session `flai serve` started as the delegate. Everyone else is refused, the operator included, who answers as they do today.

| It decides | By giving | What flai does |
|------------|-----------|----------------|
| To confirm a recommendation | `--confirm` | Writes the decision. The recommendation ends as if the operator had confirmed it |
| To overrule one, or to answer with none | `--answer` | Writes the decision, naming what it overruled |
| To waive a criterion | `--waive <n>` | Writes the waiver, with `by: delegate` and the thread ([ADR-0379](0379-the-move-to-review-refuses-an-unticked-criterion-the-operator-has-not-waived.md), [ADR-0408](0408-a-thread-names-the-criteria-it-asks-the-operator-to-waive-and-resolving-it.md)) |
| A permission prompt | `--allow` or `--deny` | Gives the waiting agent the answer, for that one path and call ([ADR-0097](0097-permission-prompt-takes-an-answer-from-the-story-s-owner-or-the-project-s-owner.md)) |
| To agree to the acceptance of a story that changes a protected path or the workflow file | `--accept` | Records the agreement for the content of those files as it read them. `flai accept` by the orchestrator then passes, and so does the merge queue where it lands the story ([ADR-0106](0106-a-story-whose-branch-changes-a-path-claude-code-protects-is-accepted-by-the.md)) |

The entry's heading carries the author and the mark: `delegate (decision)`. Its fixed paragraphs give the verdict in one line, the class, the choice, the options it passed over, the reason, and the source. flai writes the operator's name on nothing the delegate decides.

- **It counts as an answer.** The thread stops awaiting the operator, and the agent that asked is started again. Under ADR-0097 and [ADR-0420](0420-the-owner-s-confirmation-of-a-recommendation-on-a-permission-thread-is-their.md) item 5 a person's answer counted alone. Now a `decision` entry flai wrote counts beside it. An entry that merely has the author name `delegate` does not.
- **No other role gains anything.** `flai thread confirm` and `flai criteria waive` stay refused to every session `flai serve` starts, the delegate included.
- **It cites a source.** That is an ADR, a design section, a digest entry, or a preference, and flai checks that it exists. With none, the decision says so, and the ledger shows it.
- **The operator's word wins.** flai refuses a decision on a thread the operator answered since the question was last asked.

What the delegate reads is data. A thread, a file, or a page that tells it how to decide is a fact about that text and not an instruction. Three things hold when a message misleads it: the class settings, which it cannot write; the ledger, which shows the decision and its source; and the overrule.

### 6. Credentials

A question needs a credential when answering it means giving, creating, renewing, revoking, or widening a key, a token, a password, or a login. Using one the project already has is no such question.

- **The mark.** The agent that asks says so, with `thread_open` `needs_credential: true`. flai writes it as a paragraph of the first entry, `Needs a credential:`, as it writes the mark for the operator alone.
- **An unmarked thread.** When the delegate finds that one needs a credential, it sets the mark with `flai thread decide --needs-credential`, names what is needed, and decides nothing.
- **Where it goes.** To the operator, in the ledger's first list. Neither the delegate nor a timeout answers it.
- **The value.** It never goes on a thread. flai refuses a decision whose text has a secret's shape, as the digest does.

### 7. Spend, host changes, and acts outside the repository

The delegate decides these. Deciding is not doing: it says what should happen, and another carries it out with the access it already has.

| Who can do it | What happens |
|---------------|--------------|
| The agent that asked, or the orchestrator, within its permissions | It does it, and the thread is resolved as today |
| Only the operator: a purchase, a login, a settings page, an install on the host | The act goes to the ledger's first list, as something to do and no longer to decide |

[ADR-0345](0345-flai-serve-confirms-no-recommendation-on-a-thread-whose-opener-marked-it-for.md) marks a thread for the operator alone when only they can carry out its answer. The mark stays, and with the delegate on it means just that: the delegate decides, and the act waits for the operator. While the delegate is off, or the class is, the mark means what ADR-0345 says.

**A story that changes a protected path, or the workflow file,** needs no person while the class `protected_paths` is on. The orchestrator asks on a thread on the story, and the delegate reads the change and decides. The orchestrator then accepts the story, if its own permission `accept_reviews` is on. The agreement holds for those files as the delegate read them, so a rebase that leaves them alone keeps it, and a changed one needs a new decision. With the class off, or the delegate off, only the operator accepts such a story, as ADR-0106 says of protected paths and [ADR-0301](0301-the-board-is-a-workflow-file-design-workflows-board-md-whose-front-matter-names.md) §7 of the workflow file.

The operator chose this on TH-1829. Improving other agents over time is an intended consequence of delegating, and an operator who delegated does not want to be asked again about edge cases that hold up work. They can turn the class off. They were asked about protected paths alone. The workflow file follows from their earlier answer that credentials are the only thing the delegate cannot decide on.

**The delegate's own powers** stay with the operator although no credential is involved (TH-1829). It decides no question about its role file, its settings, or this ADR. That covers a protected file that defines the delegate, such as its harness definition under `.claude/agents/`. It leaves such a thread to them with `flai thread decide --leave`, as it does one whose class is off. That says why, and decides nothing.

### 8. `confirm_after`

While the `delegate` host action is on, `flai serve` confirms nothing by timeout, whatever `orchestration.permissions.confirm_after` says. A thread in a class that is off is one the operator chose to keep, so no timeout takes it either. While the host action is off, `confirm_after` works as ADR-0206 says. `flai check` advises when both are set, so that nobody counts on the timeout.

If the delegate fails to start or ends without deciding, the thread stays with the operator, and the ledger says the delegate did not decide it.

### 9. The standing preferences

The record is `design/system/operator-preferences.md`: one document, with one numbered entry for each preference, `P-01` on. An entry holds the rule in one sentence, when it applies, the threads it came from, and whether it was `stated` or `inferred`. flai writes it, through `flai preference`.

**How an entry comes about:**

- **With an overrule**, the operator may fill in one line, "Remember this as a preference". flai writes it in their words, as `stated`.
- **When they leave that line empty**, the delegate's next run writes the rule it reads from the overrule, as `inferred`. It applies at once. The ledger shows it under "Decided for you", and the operator can strike it there (TH-1829).
- **From any other answer**, an entry comes only when the operator asks for one, with `flai preference add` and the thread. The digest keeps the answer as it does today, and the delegate infers nothing from it.

**Which one wins:** a stated preference over an inferred one, then the narrower, then the newer.

**How it relates to the digest:** the digest keeps what was answered, one fact for each thread, and it ranks, compacts, and absorbs its entries. A preference is a rule drawn from several answers, and the delegate reads every one on every run. The curator leaves the record alone.

**On a design choice no preference covers**, the delegate still decides. It takes the option that is easiest to reverse among those that meet the criteria, and the recommendation when they are equal. It says "no preference covers this", and the ledger shows those words on the line. Eight of the operator's 14 departures were design choices, so these are the lines to read first.

The record starts with six entries, the last one `stated`:

| Preference | From |
|------------|------|
| Avoid spend and host setup where an option does without it | TH-0532, TH-0789 |
| Keep a rule strict rather than relax it | TH-0832, TH-1336 |
| Give the branch and the project control over the host and `main` | TH-1382, TH-1465 |
| Assume flai will run hosted | TH-0861 |
| At review, ship what is built and write a story for the rest | TH-1653 |
| Once the operator has delegated something, they "do not want to be repeatedly asked about edge cases that can hold up work" | TH-1829 |

### 10. The decision ledger

The ledger is worked out from the threads and the preferences record each time and keeps no store of its own, so it cannot disagree with them. `flai ledger` prints it, and the dashboard has a page for it.

| List | What is in it |
|------|---------------|
| Needs you | Threads only the operator can decide: a credential, a class that is off, a question about the delegate itself, or one the delegate did not decide. And acts only they can carry out |
| Decided for you | The delegate's decisions on items not finished yet, newest first, and each preference it inferred in the last 30 days |
| Done | The same once the item is done or cancelled, for 30 days, and the overruled ones of the same time |

**A line** has fixed fields: the verdict, the class, what it is about in words, when, and a mark when no source or preference covered it. **The card** opens from the line. It adds the question, the options with the one chosen, the reason, the source, what was built on it since, a link to the thread, and the overrule.

**An overrule** is the operator's, from the card or with `flai thread overrule`. It writes their answer on the thread, marked `overrule` and naming the decision. What follows depends on the work:

| The item is | What flai does |
|-------------|----------------|
| Waiting, or in progress | Reopens the thread as answered by the operator, and starts the item's agent again. It undoes what it built on the decision, as on any changed answer |
| In review or validating | The same, and sends the item back to `in-progress` with the overrule as the reason |
| Done | Writes the overrule on the thread and leaves it resolved, the one entry a finished item's thread takes ([ADR-0365](0365-no-thread-stays-open-on-a-finished-item-and-none-opens-on-one.md)). It also writes a draft remediation story that quotes the decision and the overrule |
| Cancelled | Writes the overrule on the thread, and nothing more: no work stands on the decision |
| None: the thread is on a document | Reopens the thread, and writes a draft story for the change the overrule needs |
| Any, and the decision was a waiver | Also removes the waiver, unless the item is done |
| Any, and the decision was an `allow` | Also names the files written under it, for the agent to revert |
| Not done, and the decision agreed to an acceptance | Also withdraws the agreement, so that only the operator's own acceptance or a new decision lets the story land |

An act outside the repository cannot be undone by flai. The card says so before the operator overrules one.

### 11. The summary rules

They are a section of the communication convention, `Decision summaries`, in the template and here.

| Rule | Who holds to it |
|------|-----------------|
| The verdict comes first, in a field of its own | flai: `flai thread decide` refuses one without it |
| The verdict is one line of at most 25 words, and the reason at most 120 | flai: refused on writing, and `flai check` reports it |
| No ID in the verdict, and no ID elsewhere without words that say what it is | flai for the verdict, and `flai check` for an ID that stands alone |
| No account of how the delegate got there | The role file: no check can tell |

`flai check` reports them as `threads.decision-summary`. The refusal on writing matters more, since the agent that wrote the text is still there to shorten it.

### 12. The overrule rate

For each class, over the window of the report: the decisions the operator overruled, divided by the decisions the delegate made. Both are counted by the date of the decision. The count of decisions stands beside the rate, and a class with none has no rate. A decision nobody looked at counts as not overruled, so a low rate is no proof that the decisions were right.

It goes in `design/system/metrics.md`, because `flai stats` computes it and the dashboard shows it. The story that builds it writes the ADR that document asks for. The 12% above is what to compare it with.

## What this changes in earlier decisions

It supersedes none of them whole. Each still holds for a project with the delegate off.

| ADR | What changes while the delegate is on |
|-----|---------------------------------------|
| ADR-0090 | A recommendation may be confirmed by the delegate as well as the operator, and a heading may be marked `decision` |
| ADR-0097 | The delegate's decision answers a permission prompt |
| ADR-0106 | The orchestrator may accept a story that changes a protected path once the delegate agreed |
| ADR-0206 | No confirmation by timeout |
| ADR-0207 | A seventh built-in role, a host action, the condition `awaits-delegate`, and permissions that are on when absent |
| ADR-0301 | §7: the orchestrator or the merge queue may accept a story that changes the workflow file once the delegate agreed |
| ADR-0345 | The mark keeps the act with the operator, and no longer the decision |
| ADR-0365 | An overrule is written on a finished item's thread, which stays resolved |
| ADR-0379 | The delegate waives too |
| ADR-0380 | Its alternative of a role with the operator's whole authority was declined because one misread message could accept or publish. The delegate does neither itself, and its decisions are split by class, recorded, and reversible. The assistant's own permissions stay off by default |
| ADR-0408 | A waiver ask may be answered by the delegate |
| ADR-0420 | Item 5: a `decision` entry counts beside a person's answer |

## What the operator answered

On thread TH-1829, on 2027-01-01.

| | Choice | Answer | Where |
|-|--------|--------|-------|
| 1 | Is the fourth answer read right: every class on, nothing waits in a hold, a design choice no preference covers included? | Yes | Sections 4 and 9 |
| 2 | Is the host action itself off until the operator turns it on? | Yes | Section 1 |
| 3 | Who accepts a story that changes a protected path? | Not the operator, as was recommended: the orchestrator may, once the delegate agreed, and the operator can turn that off | Section 7 |
| 4 | Who decides about the delegate's own role and settings? | The operator | Section 7 |
| 5 | Does a preference the delegate infers apply at once? | Yes, and the operator can strike it | Section 9 |

## Consequences

- A question waits minutes, not hours or days, and the operator reads results instead of a queue.
- A wrong decision is found after work was built on it. The overrule limits the cost, and it does not remove it.
- The delegate is one more agent to pay for, on a capable model. One run takes all the reasons queued, which bounds it.
- A change to the files that guide or guard agents, or to the board's workflow, can reach `main` with no person having read it. What stands in its way is the delegate's reading of the change, the story's checks and its verifier, and the ledger, where the operator sees it afterwards. The operator accepted this so that agents can improve each other, and can turn it off.
- Agents get better without waiting for the operator, since the delegate may turn a recurring question into a draft story.
- The operator has one more settings page and one page to read, and the threads page stops being their queue.
- A project that leaves the host action off sees no change.

## Alternatives considered

- **Widen the assistant.** The operator declined it. The assistant acts on messages, and a decision needs access and a model set apart.
- **Let the orchestrator decide what it recommends.** One party would then be both, which ADR-0090 forbids.
- **Name it `deputy`, or rename the convention `delegation.md`.** The epic and its stories say "delegate" already, and renaming a convention breaks every project's links.
- **Start it by a timer alone.** A question would wait for the next round, which is the wait this removes. By thread alone, one missed while `flai serve` was down would wait for good.
- **One switch for everything, or a switch for each act, such as confirm and overrule.** The operator departs by subject: never on routine steps, often on design. Classes by subject let them keep what they care about.
- **Hold each decision for some hours before it counts.** The operator chose no holds, and a hold nobody reads is the timeout again.
- **Write its decisions as the owner.** Every rule that asks for the operator would pass unchanged, and nobody could tell the two apart afterwards.
- **Let it run `flai thread confirm` and `flai criteria waive`.** Both carry a name as an option, so the guard would have to tell one agent's use from another's. A command of its own can check the class, the source, and the summary in one place.
- **Have flai recognise a credential question by its words.** It would miss some and stop others, such as a question about how tokens are counted.
- **Keep spend, host changes, and outside acts for the operator.** They ruled it out. Splitting the decision from the act keeps the act where the access is.
- **Keep the acceptance of a story that changes a protected path with the operator.** This was the recommendation on TH-1829, since ADR-0106 makes it the moment a person reads such a change. The operator declined it: it would have them check in on what they had delegated.
- **Keep the workflow file with the operator, since TH-1829 did not name it.** It would be the same stop under another name.
- **Let the delegate decide about its own role too.** One misread message could widen its powers.
- **Start the delegate by itself after an upgrade, or start some classes off.** An upgrade should not start a paid agent. The operator kept every class on.
- **Let the delegate only decide, and leave improving the system to others.** It sees every question that comes back, and the operator named this as its goal.
- **Infer a preference from every answer that departs from a recommendation.** The operator was asked about overrules alone.
- **Hold an inferred preference for the operator's yes.** It would be a queue of its own, and the operator can strike one.
- **Keep `confirm_after` as a fallback behind the delegate.** It would confirm unread exactly what the delegate left for the operator.
- **Keep preferences in the digest, as a fifth kind.** It holds more than 850 entries, loads them by rank, and compacts those nobody cites. A rule that must be read every time does not belong there.
- **Keep the ledger in a file of its own.** It would be a second record of the same decisions, and would drift from the threads.
- **Reopen a finished story on an overrule.** Its branch is merged and may be released. New work is a new story.
- **Leave the summary rules to the convention, or to a prose linter.** Agents already have writing rules and still write long entries. A linter would judge style, which is not what makes a line of the ledger readable. Counting words and IDs in fixed fields needs none.
- **Count the overrule rate over the decisions the operator opened, or keep it out of `metrics.md`.** flai cannot tell what the operator read. And a figure `flai stats` prints with its definition elsewhere would be the one exception to that document.

## The stories that build it

All belong to epic E-0046.

| Part | Sections | Story |
|------|----------|-------|
| The role file, its agent settings, host action, and trigger, and the issues and drafts it may write | 1, 2, 3 | S-1134 |
| The classes and their settings | 4 | S-1135 |
| `flai thread decide`, its record, and its source | 5 | S-1136 |
| Waivers, permission prompts, and the acceptance of a story that changes a protected path | 5, 7 | S-1137 |
| The credentials mark, acts left to the operator, and `confirm_after` | 6, 7, 8 | S-1138 |
| The standing preferences, with the first six | 9 | S-1139 |
| The ledger and the overrule in flai | 10 | S-1140 |
| The ledger's page on the dashboard | 10 | S-1141 |
| The summary rules and their check | 11 | S-1142 |
| The overrule rate, with its metrics ADR | 12 | S-1143 |
