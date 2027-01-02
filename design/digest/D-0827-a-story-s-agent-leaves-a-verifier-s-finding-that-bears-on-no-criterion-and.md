---
id: D-0827
title: A story's agent leaves a verifier's finding that bears on no criterion and breaks nothing, and names it in its Decisions, rather than fix it before the move to review, since a fix costs another close-out and review
kind: decision
sources: [S-1051, S-1086, S-1090, S-1089, S-1083, S-1052, S-1110, S-1131, I-0619, S-1141, S-1145, S-1114, S-1115, S-1160]
topics: [delegation, workflow, acceptance]
paths: [design/conventions/delegation.md, design/conventions/work-management.md]
date: 2026-12-30
status: active
absorbed_by: ""
asked_again: []
cited: [S-0997]
---

# D-0827 A story's agent leaves a verifier's finding that bears on no criterion and breaks nothing, and names it in its Decisions, rather than fix it before the move to review, since a fix costs another close-out and review

Under [ADR-0405](../adrs/0405-before-every-move-to-review-a-story-s-agent-has-its-verifier-review-the-diff-at.md) §5, a fix after the verifier's review costs a commit, a new close-out, and a review at the new head. The ADR says what to do with an unmet criterion. It does not say what to do with a finding that bears on none.

S-1051's agent left two such findings and moved the story to review. From its narrative (`wip/archive/agents/S-1051.md`, Decisions):

> Left the verifier's two optional nits, since neither bears on a criterion and fixing either would cost another close-out and review

One was a sentence a design paragraph lacks, the other a comment that now sits above another function.

S-1086's agent also left three minor findings of its last review, and named each in its Decisions (`wip/archive/agents/S-1086.md`). Its reasons were its own: two err on the side of refusing, and the third is a spelling [ADR-0413](../adrs/0413-the-http-mcp-server-judges-each-tool-call-of-a-run-s-caller-with-flai-guard-s.md) does not claim to catch.

So a story's agent leaves such a finding and names it in its Decisions with the reason. This does not cover a criterion found unmet or met in part, which is unticked and then fixed or waived (ADR-0405 §2 and §4), nor a finding that a convention is broken or that the change is wrong. When another finding needs a fix commit anyway, the minor ones cost little more in the same commit. S-1090's agent did that: its verifier found criterion 6 unmet, and also that no test held four of the prompt's instructions. It fixed both in one commit (`wip/archive/agents/S-1090.md`, Decisions).

Both cases of a finding left were before [ADR-0416](../adrs/0416-a-story-s-agent-has-its-verifier-review-the-diff-while-the-first-close-out-runs.md), which S-1090 wrote. Two things changed with it:

- The agent "fixes what both find in one commit". The ADR does not say whether a finding that bears on no criterion and breaks nothing may be left when it is all that was found.
- The review after a fix reads the fix, not the whole diff, and runs beside the close-out. S-1090's took 15 s, against 2 min 16 s for the whole diff. So the cost that is the reason here is lower than it was.

S-1089's agent left a flaw for the same reason, though its narrative does not say who found it: in one case a refusal of an acceptance by hand from the lane names the wrong `flai verify` run as the one that reused a suite's tiers. From its Decisions (`wip/archive/agents/S-1089.md`): "The refusal and what it advises are right, so the wording was not worth another close-out."

S-1083's agent left three texts its verifier saw still drawing an ID as plain text, which none of its criteria name. It listed them in the inventory of its epic, E-0044, as well as in its Decisions (`wip/archive/agents/S-1083.md`), so a later story of the epic can take them.

S-1052's agent drew the line between the two kinds. Its verifier found three sentences of `design/system/flaiover-dashboard.md` that the story had made false. It fixed those and ran the close-out again before review. It left a stale comment in a test and a new-tab link that two dialogs each write by hand, "as neither blocks a criterion and IdLink is outside the touches" (`wip/archive/agents/S-1052.md`, Decisions). So a design sentence the story makes false is fixed, not left.

S-1110's agent left a finding outside its story's scope and recorded it as an issue. Its review named goroutines in other tests with the fault the story fixed in six helpers. From its Decisions (`wip/archive/agents/S-1110.md`): they "are recorded as an issue and left alone: the scope settled on TH-1791 is the six." The issue is I-0619. So a finding that is a defect of its own gets an issue, not only a line in the Decisions.

S-1131's agent, working under ADR-0416, left three wording points of its last review, two in its own ADR-0434 and one in a refusal's text, and named each in its Decisions (`wip/archive/agents/S-1131.md`). It gives no reason there. Its first review had found a real hole, a command that `xargs` could run again, and that was fixed.

S-1141's agent left two optional findings of its review and named both in its Decisions (`wip/archive/agents/S-1141.md`). The Ledger page's link to the preferences' record takes the design folder's default name, "as every other link the browser makes does". And an overrule that flai stopped part way is not offered for sending again after a reload of the page, since the 500 is not kept.

S-1145's agent left two remarks of its review "as they are, since neither breaks a criterion", and named both in its Decisions (`wip/archive/agents/S-1145.md`). One was a function of `flai/cmd/root.go` that only tests call now. The other was that no test holds `Execute` itself.

S-1114's agent, working under ADR-0416, left two wording suggestions of its second review, "because neither breaks a rule and each would cost another round of review", and named both in its Decisions (`wip/archive/agents/S-1114.md`). They are two sentences of the communication and documentation conventions that could say more plainly what they refer to.

S-1115's agent, working under ADR-0416, fixed four findings of its review in one commit and left a fifth: the Context of its own ADR-0439 says that two reviews come before a move to review, where ADR-0405 and ADR-0416 decide one. From its Decisions (`wip/archive/agents/S-1115.md`): "The decision does not rest on it, and an accepted ADR is not edited." The ADR was not yet on main, and other stories have amended their own in place there (D-0591), so the first reason is the one that carries over.

S-1160's agent, working under ADR-0416, left the nits of its review, which changed only a test file, and named two in its Decisions (`wip/archive/agents/S-1160.md`): a shadowed name, and two helpers with no timeout of their own. From there: "none affects a criterion, and vitest's 5 s limit ends a hang."

Sources: S-1160, S-1115, S-1114, S-1145, S-1051, S-1086, S-1090, S-1089, S-1083, S-1052, S-1110, S-1131, I-0619, S-1141.
