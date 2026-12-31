---
id: T-4737
type: task
nature: improvement
title: flai can read the GitHub workflow run of a flai release tag
status: done
parent: S-1098
owner: alex
created: 2026-12-30T13:16:31Z
updated: 2026-12-30T15:03:43Z
transitions:
  - to: ready
    at: 2026-12-30T14:58:52Z
    by: agent-S-1098
  - to: in-progress
    at: 2026-12-30T14:58:54Z
    by: agent-S-1098
  - to: done
    at: 2026-12-30T15:03:43Z
    by: agent-S-1098
stream: S-1098
tags: [cli]
touches: [flai/internal/selfupgrade/workflowrun.go, flai/internal/selfupgrade/workflowrun_test.go]
usage:
  source: log
  seconds: 289
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 201
      output: 8447
      cache_read: 984108
      cache_write: 80488
      cost: 1.0105
    - model: claude-sonnet-5-6
      input: 23
      output: 19582
      cache_read: 775153
      cache_write: 187789
      cost: 0.7429
---
# T-4737 flai can read the GitHub workflow run of a flai release tag

## Work

First, since the thread names the run this reads. It waits for no task. Read the answer on the plan's thread before you start: it stands over what follows.

Add to `flai/internal/selfupgrade` a function that answers the newest run of `release-flai.yml` for a flai version. Build it on `Options`, so it uses the repository, the API address, the token, and the retries that `List` uses.

- Ask `GET /repos/{repo}/actions/workflows/release-flai.yml/runs` with `event=push` and `branch=flai/vX.Y.Z`. GitHub gives a tag push's run the tag as its `head_branch`. On 2026-12-30 this query answered one run for `flai/v1.136.2`, `completed` with `failure`, and one for `flai/v1.136.29`, `completed` with `success`, with no token.
- Answer whether a run was found, whether it has ended, its conclusion, and its page's address.
- Take the address only when it is an `https` URL, since it goes into a thread as a link.

## Done when

- Tests against a stub server cover a run that failed, one that passed, one still queued or running, and one cancelled or timed out.
- Tests cover the failures: no run for the tag, a 404 as an older release server gives, a 403 as a used-up rate limit gives, an answer that is not JSON, a dropped connection, and a context that ends.
- A test covers an address that is not an `https` URL, which is left out.
- A test shows the request names the workflow, the event, and the escaped tag, and carries the token when there is one.
- A test fails when `.github/workflows/release-flai.yml` is not in the tree, so that a rename of the workflow is noticed.
- `flai test` passes on the changed files.

## Notes
