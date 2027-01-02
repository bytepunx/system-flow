---
id: D-0875
title: A change to flai guard that must keep every verdict, such as a speed-up, is proved by having the old and the new code judge every call in the package's tests and comparing the verdicts
kind: decision
sources: [S-1240, T-4963, I-0625]
topics: [testing, go, flai, code]
paths: [flai/internal/guard/roles.go, flai/internal/guard/roles_test.go, flai/internal/guard/guard.go]
date: 2027-01-02
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0875 A change to flai guard that must keep every verdict, such as a speed-up, is proved by having the old and the new code judge every call in the package's tests and comparing the verdicts

S-1240 made the tests of `flai/internal/guard` quick, from 176 to 10 s, by changing the guard and not the tests. From its narrative (`wip/archive/agents/S-1240.md`, Decisions):

```text
`guard` spent two thirds of its processor time parsing flai's seven embedded
role files anew for each call it judged. It parses them once now [...]. No
test's combinations were reduced. Old and new code judged 23,661 calls
(23,211 of them distinct) with no difference in a verdict.
```

Its task T-4963 asked for that comparison, since the guard is what keeps an agent to what the operator allows: "When a speed-up needs a rule to be judged differently, leave it out." It also asked for a processor profile first, which found a cause that none of the four files planned for the task held.

The parsed files, `baselineRoles` in `flai/internal/guard/roles.go`, are now shared by every call the guard judges, so no code may write to their lists. `TestSessionsJudgedSideBySideShareNothingOfTheirOwn` covers it.

Sources: S-1240 (`wip/archive/agents/S-1240.md`, Decisions), T-4963, I-0625.
