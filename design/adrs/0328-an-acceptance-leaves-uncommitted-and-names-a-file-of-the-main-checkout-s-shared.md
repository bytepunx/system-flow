---
id: ADR-0328
title: "An acceptance leaves uncommitted, and names, a file of the main checkout's shared set outside wip whose lint its fix cannot fix and that the story's change does not touch, in place of refusing for it; the merge queue's preflight holds only on such a file an enqueued story changes; and flai digest absorb, cited, and compact lint what they rewrite"
status: accepted
date: 2026-11-29
supersedes: []
superseded_by: []
refines: [ADR-0140, ADR-0234, ADR-0248, ADR-0318]
---

# ADR-0328 An acceptance leaves uncommitted, and names, a file of the main checkout's shared set outside wip whose lint its fix cannot fix and that the story's change does not touch, in place of refusing for it; the merge queue's preflight holds only on such a file an enqueued story changes; and flai digest absorb, cited, and compact lint what they rewrite

## Context

[ADR-0140](0140-flai-accept-refuses-an-acceptance-whose-files-a-tier-with-a-fix-command-still.md) §1 has every acceptance fix the main checkout's uncommitted files it is about to commit, then refuse when the fix leaves lint in any of them. [ADR-0248](0248-every-acceptance-commits-the-main-checkout-s-uncommitted-files-under-wip-design.md) made those files the shared set: everything uncommitted under `wip/`, `design/`, and `claims.shared`, which every acceptance commits. So a file in the shared set that the story never touched, and that nobody in the acceptance can edit, refuses every acceptance until someone corrects it by hand in the main checkout.

[I-0411](../issues/I-0411-the-acceptance-s-lint-fix-refuses-every-acceptance-while-the-curator-s.md) records what that costs. The curator writes digest entries in the main checkout, and nothing commits them until an acceptance does. On 2026-11-18 one entry, D-0671, held MD028 at line 20, which the markdown tier's fix cannot fix. Five stories that had passed their close-outs were refused on it within three hours, the orchestrator opened four threads asking the operator to correct the line, and the stories waited 76 to 82 hours. The serve journal holds 20 such refusals over 16 stories from 2026-11-15 to 2026-11-18, on six digest entries. D-0657 records the same with D-0653 a day earlier.

[ADR-0318](0318-flai-digest-new-and-edit-refuse-an-entry-whose-markdown-the-project-s-lint.md) has `flai digest new` and `edit` refuse an entry the lint rejects. `flai digest absorb`, `cited`, and `compact` rewrite an entry's front matter and body through one function, `rewrite`, which does not lint. The merge queue's preflight ([ADR-0234](0234-before-it-builds-a-batch-the-merge-queue-runs-the-landing-s-preflight-on-the.md)) lints the same uncommitted files as the landing and holds the queue on what the fix leaves, so it would hold the queue on the same file.

## Decision

An acceptance no longer refuses for unfixable lint in a file outside `wip` that its story's change does not touch: it leaves that file uncommitted and names it; the merge queue's preflight holds only on such a file an enqueued story changes; and `flai digest absorb`, `cited`, and `compact` lint the entry they rewrite.

1. **The acceptance leaves such a file uncommitted.** At its preflight, once the fix has run over the main checkout's uncommitted files it would commit (ADR-0140 §1), an acceptance takes each file the fix left lint in and is outside the manifest's `wip` folder, and asks git whether the story's change, the main branch to the story's branch from the commit they share, touches it. A file it does not touch is left out of the acceptance: it is moved from the shared set to the files the acceptance leaves as they are (ADR-0248's rest), so that no lint fix rewrites it again and neither the commit of the shared set before the merge nor the acceptance commit holds it. It stays uncommitted, as the main checkout has it. The acceptance does not refuse for it.
2. **What still refuses.** A file the story's change touches, a file under `wip`, and a failing tier whose output names no file refuse as ADR-0140 says. An acceptance with no story branch, such as an epic's, touches no file, so only those under `wip` and a tier naming no file refuse it.
3. **The acceptance names what it left.** Its answer lists the files as `lint_left`, beside `shared_uncommitted` and `uncommitted`, which now holds them too. It prints one step naming each file with its findings, and logs it at warn with the files, so the operator, the orchestrator, and the serve journal see what is still to be corrected in the main checkout. `--dry-run` neither fixes nor checks, as ADR-0140 §4 says, so it cannot list them.
4. **The merge queue's preflight holds only on such a file an enqueued story changes.** Its lint, after the fix in the scratch worktree (ADR-0234), counts a finding on a file outside `wip` only when an enqueued story's change touches that file, since the landing leaves every other such file uncommitted. A finding under `wip`, and a failing tier that names no file, hold the queue as before.
5. **`flai digest absorb`, `cited`, and `compact` lint what they rewrite.** `rewrite` lints the entry with the project's markdownlint configuration through the same helper `new` and `edit` use (ADR-0318). It refuses a rewrite that brings a finding the entry did not have before, putting the file back, with each finding as a problem of rule `markdown.MDnnn` with its line and message. A finding the entry had before does not refuse it. `cited` and `compact` stop at such an entry with that refusal, as they stop at any rewrite the check refuses.

This refines ADR-0140, ADR-0234, ADR-0248, and ADR-0318.

## Consequences

- A digest entry, analysis report, or issue file that the curator, the analyzer, or an agent left failing in the main checkout no longer holds any acceptance or the merge queue. It waits, uncommitted and named on every acceptance's answer and in the serve journal, until someone corrects it; the next acceptance after that commits it.
- An uncommitted file the lint rejects can stay uncommitted across many acceptances. `flai check` and the smoke tier's markdown lint still report it in the main checkout.
- A file under `wip` that the fix cannot fix still refuses every acceptance. flai lints what it writes there (ADR-0061), so only a hand edit puts one there, and the acceptance itself writes and archives the story's own files under `wip`, which must not be left half committed.
- Every flai write to the digest lints: `new`, `edit`, `absorb`, `cited`, and `compact`. flai's lint implements only the rules ADR-0061 lists, and MD028, I-0411's rule, is not among them, so an entry can still reach the main checkout failing markdownlint; point 1 is what keeps such an entry from holding an acceptance.
- Each acceptance whose fix left lint runs one `git diff --name-only` more, to learn which of those files the story changes.

## Alternatives considered

- **Commit the failing file anyway.** Lost: lint the fix cannot fix would reach the main branch, which ADR-0140 forbids.
- **Correct the file in the acceptance.** Lost: MD028 and its like need a judgement about the text, which no fix command makes.
- **Leave out a failing file under `wip` too, but the story's own.** Lost for now: the files an acceptance archives are known only after the merge, and a file left out of an archive move would commit the item at both paths.
- **Have the curator commit its entries.** Lost: an entry hand edited after the curator wrote it would still hold every acceptance, and the curator edits no file and commits nothing (ADR-0196).
- **Lint the digest folder in `flai check` alone.** Lost: it reports the entry after it holds the acceptances, as ADR-0318 found.
