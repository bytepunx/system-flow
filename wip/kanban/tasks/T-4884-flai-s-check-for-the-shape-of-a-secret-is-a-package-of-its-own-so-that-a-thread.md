---
id: T-4884
type: task
nature: improvement
title: flai's check for the shape of a secret is a package of its own, so that a thread's decision can use it as the digest does
status: backlog
parent: S-1136
owner: alex
created: 2027-01-01T02:02:40Z
updated: 2027-01-01T02:02:40Z
transitions: []
stream: S-1136
tags: [cli]
touches: [flai/internal/secretshape/secretshape.go, flai/internal/secretshape/secretshape_test.go, flai/internal/digest/secret.go, flai/internal/digest/secret_test.go, flai/internal/digest/digest.go, flai/internal/digest/seed.go, flai/internal/digest/onanswer.go]
---
# T-4884 flai's check for the shape of a secret is a package of its own, so that a thread's decision can use it as the digest does

## Work

Move the check, with its tests, from `flai/internal/digest/secret.go` to a package of its own, `flai/internal/secretshape`, which imports nothing of flai's. It waits for no other task.

ADR-0433 section 6 has a decision refused when its text has a secret's shape, as the digest refuses an entry. The digest imports the threads package, so the threads package cannot call the digest's check.

The digest calls the new package and changes in nothing else: the same shapes, the same rule name `digest.secret`, and the same words. Each match keeps the kind of secret beside its description, since a description shows the value's first four characters and a decision's refusal may not.

## Done when

- The check's tests pass in the new package, and the digest's tests pass with no change to what they expect.
- No second list of shapes is left in flai.
- A match gives its kind and its line without any character of the value, and a test checks it for each kind.
- `flai test` passes on the paths.

## Notes
