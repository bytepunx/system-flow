---
id: ADR-0427
title: "flai runs a workflow file that names a rule it does not implement without that rule, warns at each move that skips it, and flai check still reports it as an error"
status: accepted
date: 2026-12-31
supersedes: []
superseded_by: []
refines: [ADR-0301, ADR-0307]
topics: [cli]
---

# ADR-0427 flai runs a workflow file that names a rule it does not implement without that rule, warns at each move that skips it, and flai check still reports it as an error

## Context

A workflow file names its rules from a vocabulary flai implements (ADR-0301 §4). A flai that met a name it does not implement refused to open the project (ADR-0307 §2): every command, the MCP server, and `flai serve` stopped.

A story that adds a rule could therefore not name it in this repository's own board (I-0518). Its branch's flai knew the rule, but the board lands on main at acceptance, and the flai installed on the host learns the rule only at the release after it. In between, the host's flai refused the project, and with it the publish that would have ended the refusal. The rule had to land in one story and the board's use of it in another, after a release.

An unknown rule is unlike the other errors of a workflow file. The board without the rule is still a whole board: its states, moves, effects, and other rules are all known. The operator confirmed this decision on TH-1790.

## Decision

flai runs a workflow file that names a rule it does not implement as if the file did not list that rule, and says so.

1. **The file loads.** The parser takes each rule it does not know out of its transition's rules and keeps it apart, with its severity and its line. The transition's other rules stay, in their order.
2. **Each move that skips a rule warns.** A move by a transition that lists an unknown rule is made when its other rules pass, with one warning for each rule skipped, naming it. The severity the file gives the rule changes nothing: flai cannot judge the rule, so a rule set to `refuse` is skipped with a warning too. Opening the project logs the board's unknown rules once per process.
3. **`flai check` still fails.** An unknown rule stays the error `workflow.rule`, on the rule's own line. A misspelled rule therefore cannot land. The check goes on to judge the items and the suites against the project's board, since the project runs it.
4. **Everything else ADR-0307 §2 refuses is still refused:** an unknown key, state kind, effect, `by`, or severity, a rule name that is not kebab-case, and a board with no pull or no acceptance.
5. **The release ends the skip.** The names of the rules join the fields file, `flai/internal/workitem/front-matter-fields.txt`. The first publish from a flai that carries the new rule, or from a newer one, then raises `flai.minimum` to the release that added it. From then a flai that lacks the rule stops on the manifest, naming the release to install.

This refines ADR-0307 §2, whose list of refusing findings loses `workflow.rule`, and ADR-0301 §4.

## Consequences

- A story that adds a rule may name it in this repository's own board in the same story, once the host runs a release that carries this decision. A flai older than that still refuses the file.
- Between that story's acceptance and the upgrade of the host to the release that carries the rule, the host's flai makes moves without it. The warning says which rule was not checked.
- In that time `flai check` with the host's flai reports the error on main. The validating lane and the merge queue check main again with the flai main builds (ADR-0311), which knows the rule, so they are not held.
- A misspelled rule on a board that was never checked lets moves through with a warning, where it used to stop the project.

## Alternatives considered

- **Refuse only the moves that list the unknown rule.** The project opens, but on a rule for the move to review or the acceptance, no story could land until the release, which is the hold I-0518 records.
- **Honour the severity: skip a rule set to `warn`, refuse the move for `refuse`.** Most rules refuse by default, and an older flai does not know a new rule's default, so it could not tell the two apart.
- **Document the order: release the rule first, change the board after.** It needs no code, but each new rule costs two stories and a release between them, and a board changed too early still stops the host.
