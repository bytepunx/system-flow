---
id: I-0422
title: flai check refuses a story in a state the project's workflow file adds, so flai verify stops at check for every story in that state
class: defect
status: open
count: 1
cost: 30m
first_reported: 2026-11-28T23:42:26Z
last_reported: 2026-11-28T23:42:26Z
updated: 2026-11-28T23:42:26Z
---

# I-0422 flai check refuses a story in a state the project's workflow file adds, so flai verify stops at check for every story in that state

## Description
flai check refuses a story in a state the project's workflow file adds, so flai verify stops at check for every story in that state

## Instances

### 2026-11-28T23:42:26Z
Story: S-0815.
S-0815's T-3463 test (flai/cmd/suites_e2e_test.go) moved a story into the integration state its fixture workflow adds between review and done. flai check then reported item.front-matter: status "integration" must be one of backlog, ready, in-progress, review, done, cancelled, and transitions[n].to "integration" is not a state that can be entered, and flai verify --all stopped at check. Item.Validate (flai/internal/workitem/item.go) judged the status against baselineFlow through isState (repo.go), while every other rule reads the repo's flow. flai serve's state job runs flai verify --all --suite, so every story entering an added state with runs would have been sent back. S-0756's test never ran flai check with an item in its added state, so it went unseen. Fixed in S-0815's T-3660: Item.ValidateIn takes the project's workflow, used by flai check, flai edit, the forecasts, and item creation.

## Remediation
