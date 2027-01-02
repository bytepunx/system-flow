---
id: T-4964
type: task
nature: improvement
title: The new times of serve, cmd, components, and guard go into code-domains.md, and I-0625 is closed
status: done
parent: S-1240
owner: agent
created: 2027-01-02T09:27:46Z
updated: 2027-01-02T10:59:17Z
transitions:
  - to: ready
    at: 2027-01-02T10:22:43Z
    by: agent-S-1240
  - to: in-progress
    at: 2027-01-02T10:22:44Z
    by: agent-S-1240
  - to: done
    at: 2027-01-02T10:59:17Z
    by: agent-S-1240
stream: S-1240
tags: [cli]
touches: [design/system/code-domains.md, design/issues/I-0625-the-short-tests-of-guard-components-and-one-command-take-over-two-minutes-much.md, design/issues/summary.md]
after: [T-4961, T-4962, T-4963]
usage:
  source: log
  seconds: 2193
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 4662
      output: 32529
      cache_read: 3587306
      cache_write: 345966
      cost: 3.5354
---
# T-4964 The new times of serve, cmd, components, and guard go into code-domains.md, and I-0625 is closed

## Work

Criteria 5 and 6. It waits for T-4961, T-4962, and T-4963, since it measures what the three gave.

Run `scripts/test-cost.sh --save` as the baseline was run, and bring `code-domains.md` in line:

- **The times.** Correct the four packages in the table of what the packages cost, and the passage that says some of the time is waiting. Keep the figures of 2026-12-31 as the start of this epic, with the date of each.
- **The splits.** In the table of figures of each split, give each row not yet split its time before, as measured now.
- **Two targets.** They were set while the slow tests were slow:
  - Publishing a release: 23 s was four fifths of the 29 s its tests took, 10 s of them one wait. Take four fifths of what they take now, about 17 s.
  - The strategic roles: 17 s, from about 81 s for `serve` once the six tests are quick. Check it against the time measured.

Then close the issue with `flai issue close I-0625 --reason`, naming what each task changed and the time it saved.

## Done when

- Each new figure has its date and its command.
- A row whose split has landed meanwhile keeps its figures.
- When one of the four packages is no quicker, the document says so, and no target is lowered for it.
- I-0625 is closed, and `design/issues/summary.md` is current.
- `flai check --strict` and the markdown lint pass.

## Notes

- One run of the whole module's short tests takes 10 to 20 minutes. Run it in the background, twice, since two runs differed by up to 32 s for `guard`.
- To sum the time of one split's tests, such as those of publishing, add up its test files from the `go test -json` output of the same run.
