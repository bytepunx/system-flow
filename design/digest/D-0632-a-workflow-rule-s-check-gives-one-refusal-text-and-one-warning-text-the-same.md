---
id: D-0632
title: "A workflow rule's check gives one refusal text and one warning text, the same words on any transition that lists it, and the transition's severity picks which; criteria-ticked alone keeps two of its own"
kind: decision
sources: [S-0738, S-0906, I-0403, S-0969, S-1070]
topics: [flai, go, code, workflow]
paths: [flai/internal/workitem/rules.go, flai/internal/workflow/rules.go, design/system/workflow.md]
date: 2026-11-15
status: active
absorbed_by: ""
asked_again: []
cited: [TH-1218, TH-1219, TH-1220, TH-1421]
---

# D-0632 A workflow rule's check gives one refusal text and one warning text, the same words on any transition that lists it, and the transition's severity picks which; criteria-ticked alone keeps two of its own

S-0738 made `Repo.Move` run the rules a transition lists, each refusing or warning by its severity (ADR-0301 §4). Its narrative's Decisions (`wip/archive/agents/S-0738.md`) record what a rule says:

> T-3202: a rule's check gives a refusal text and a warning text, alike for all but criteria-ticked, which keeps today's two (refuse at done, warn at review); a transition's severity picks one. A worktree git cannot read always warns.
>
> Accepted as it is: a rule an operator's workflow puts on another transition keeps its words, so has-task says 'before it goes to review' and criteria-ticked at warn says 'goes to review with unticked acceptance criteria' wherever they are listed. Today's words are what criterion 3 holds; texts per transition can come with a story that asks for them.

S-0906 was that story, the fix of I-0403. Each move rule's text now names the state the move goes to (`c.to` in `flai/internal/workitem/rules.go`): `has-task`, `no-open-question`, `clean-worktree`, and the `criteria-ticked` warning. So `has-task` on the move into an added `testing` state says the story needs a task before it goes to `testing`. From its Decisions (`wip/archive/agents/S-0906.md`):

> Fix as the planner proposed: each move rule names c.to. no-open-question says 'before <state>', so the baseline's words are unchanged.

`design/system/workflow.md` now states that a move rule's refusal or warning names the state the move goes to. What still holds from S-0738: a rule has one refusal text and one warning text, the transition's severity picks which, and `criteria-ticked` alone keeps two of its own. A test of a rule's words reads the text for the state it moves into.

S-0969 (ADR-0379) kept that shape and changed what `criteria-ticked` says. Its refusal on a move into a state of the `accepted` kind is still "has unchecked acceptance criteria". Its refusal on any other move names the criteria neither ticked nor waived and how to tick or waive them. The refusal on such a move and the warning both end with what the kluster namespace shows, where the transition also names `kluster-verified`. No code finds the warning by its words any more (D-0721).

S-1070 (ADR-0406) kept both texts and changed when they come: a criterion the operator waived no longer counts as open on any transition, so the refusal into a state of the `accepted` kind, still "has unchecked acceptance criteria", means one that is neither ticked nor waived (`openCriteria` in `flai/internal/workitem/rules.go`).

Sources: S-0738's narrative, `wip/archive/agents/S-0738.md`, § Decisions; S-0906's narrative, `wip/archive/agents/S-0906.md`, § Decisions; S-0969's narrative, `wip/archive/agents/S-0969.md`, § Decisions; I-0403; S-1070.
