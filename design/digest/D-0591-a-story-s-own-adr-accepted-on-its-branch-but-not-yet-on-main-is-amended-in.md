---
id: D-0591
title: A story's own ADR, accepted on its branch but not yet on main, is amended in place when the story's work changes it, rather than refined by a second ADR
kind: decision
sources: [S-0702, S-0767, S-0813, S-1010, S-1089, S-1091, S-1109, S-1067, S-1081, S-1130, S-1131, S-1111, S-0997]
topics: [conventions, design, flai]
paths: [design/adrs, design/system/documentation-standard.md]
date: 2026-11-11
status: active
absorbed_by: ""
asked_again: []
cited: [S-0767, S-0813, S-1010, S-1015, S-1089, S-1111, T-3662]
---

# D-0591 A story's own ADR, accepted on its branch but not yet on main, is amended in place when the story's work changes it, rather than refined by a second ADR

An accepted ADR is immutable (`design/system/documentation-standard.md`, ADR-0223), but a story that writes an ADR with status `accepted` on its branch may still find, before acceptance, that the decision needs another clause.

S-0702 met this when an integration failure called for a rule its own ADR-0286 did not state. It amended the ADR in place: "Amended ADR-0286 point 2, which is S-0702's own ADR and not yet on main, so it names the absent-file rule the integration failure called for, rather than adding a second ADR to refine one that has not been accepted onto main" (wip/archive/agents/S-0702.md, Decisions).

S-0767 did the same with ADR-0297 when its rule changed from words in order to a multiset of words, and amended the title too: "ADR-0297 is amended in place, title included, since it is this story's own and not yet on main (D-0591). Its file name keeps the slug flai adr new gave, which the new title still begins with" (wip/archive/agents/S-0767.md, Decisions). The departure from the first plan went into the ADR's Alternatives considered.

S-0813 amended ADR-0323 in place when the operator's answer on TH-1336 changed its mapping: "ADR-0323 amended in place (D-0591), its first version kept under Alternatives considered" (wip/archive/agents/S-0813.md, Decisions).

S-1010 amended its own ADR-0395 in place to correct its Context, not its decision: "ADR-0395 refines ADR-0338 §1 and was amended in place before review (D-0591) to replace an unverified claim about S-0940 with what the story's notes record" (wip/archive/agents/S-1010.md, Decisions). So the rule covers a correction of fact in the ADR's text as well as a changed decision.

S-1089 amended its own ADR-0415 in place when it settled that an acceptance by hand from the validating lane takes no tier carried from an earlier commit: "ADR-0415 §6 and its Consequences are amended in place to say so, since the ADR is this story's own and not yet on main (D-0591)" (wip/archive/agents/S-1089.md, Decisions).

S-1091 changed a decision of its own ADR-0417 in place, after its documents were written and I-0586 was closed: the default agent is judged even when it is turned off, where § 2 had said that no block turned off is. "ADR-0417 § 2, changed before the story was accepted" (wip/archive/agents/S-1091.md, Decisions). Commit 902c19922 changed the ADR, the code, and the guides together.

S-1109 corrected its own ADR-0427 in place on a review's finding: "it had not landed: its text on when flai.minimum rises disagreed with the code" (`wip/archive/agents/S-1109.md`, Decisions). It names S-1067 and S-1081 as having done the same. Their branches changed ADR-0410 (commit c6fb48b2e) and ADR-0412 (commit e449eb30b) in place after a review.

S-1130 reworded the Consequences of its own ADR-0432 in place and set its topics, with the decision unchanged: "the first text promised a start that a full disk can prevent" (`wip/archive/agents/S-1130.md`, Decisions; commit 9158b021f).

S-1131 amended its own ADR-0434 in place as its reviews changed the guard: "edited after it was accepted, while it was only on this branch, so that it describes what was built. Its text is fixed once the story lands" (`wip/archive/agents/S-1131.md`, Decisions).

S-1111 amended its own ADR-0437 in place after its first review: "since it is this story's own and not yet on main (D-0591)" (`wip/archive/agents/S-1111.md`, Decisions; commit a03c64f89).

S-0997 edited its own ADR-0440 in place after accepting it, when its verifier found gaps in the text: the cold reader sub-agent was left out, two section references were wrong, and one rule contradicted itself. From its Decisions (`wip/archive/agents/S-0997.md`): the rule against editing an accepted ADR "protects what has landed, and nothing has landed here" (commits 25e55233c, 9b2b4174c, and d5f0d7354).

So immutability starts once the ADR is on main. Before then it is the story's own draft: amend its text and its title in place, keep its file name, and record the rejected first version under Alternatives considered, rather than add a second ADR.

Sources: S-0702, S-0767, S-0813, S-1010, S-1089, S-1091, S-1109, S-1067, S-1081, S-1130, S-1131, S-1111, S-0997.
