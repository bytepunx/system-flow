#!/usr/bin/env sh
# Close out a story before review: flai verify, then the commit, then the
# sync check, stopping at the first step that fails (I-0012). When main moved
# during the run, it syncs and runs them again, at most three rounds
# (ADR-0156). A close-out asked for a branch already behind main syncs first:
# when a round's flai verify stops at sync, it commits what is outstanding,
# runs flai stream sync, and verifies again within the same three rounds
# (I-0383).
# The close-out runs as a flai serve job (ADR-0229): a story's agent asks for
# it with the flai MCP tool verify, or flai verify S-nnnn --job -m "<message>"
# on the host, and waits for its verified event rather than running this
# script in a turn; the job runs this script in the story's worktree. Run it
# by hand only where no flai serve runs: the operator, or a session without
# serve.
# Usage: scripts/close-out.sh [--fresh] [--all] S-nnnn [git commit options: -m,
# or -F with a file outside the worktree, which git add -A would otherwise
# commit]
# Commit a fix before asking for the next close-out: at the same base commit it
# then runs again only the tiers the fix's paths select, and reuses the rest
# (ADR-0415). After one that began with something uncommitted, or after a
# change to system-flow.yaml's tests, every tier runs.
# --fresh, or CLOSE_OUT_FRESH=1, has the first round's flai verify run every
# step whatever the verify record holds, so a second close-out, in another
# place such as the agent's container, checks a commit the record already
# passed; later rounds reuse what this run passed (ADR-0156). --all, or
# CLOSE_OUT_ALL=1, has every round's flai verify run every suite's tiers and
# the tiers it would leave to the merge queue (ADR-0174, ADR-0312). Both go
# before the story, since everything after it is git commit's and --all is a
# git commit option too. flai serve's close-out job sets the two variables
# when the request asks for fresh or all (S-0671).
# CLOSE_OUT_RESOLVE=1, which flai serve's rebase and resolve job sets and no
# other job does, passes --as-acceptance to every round's last check, so that
# a main that moved while the tiers ran ends the close-out in that round when
# the acceptance's verify_behind_main would send back no tier at the head it
# verified, and syncs for the next round only when it would (ADR-0330 §3). It
# passes it, under CLOSE_OUT_RESOLVE_REUSE=1, which a flai serve that takes
# it sets beside CLOSE_OUT_RESOLVE, to every round's flai verify
# --record-issues too, so that across
# the rebase, with the branch's own change unchanged, only the paths main
# brought in that overlap its change set send a tier back (S-0867).
# The cycle before it (git.md): close each task when it is done with
# flai task done, which commits, syncs, and checks, resolve what a stopped
# sync lists, run the task's tests, and close any fix the same way; then
# commit what is outstanding and sync again before this.
# Run it in the story's worktree. flai verify runs every check (S-0270), so
# the close-out and flai verify never disagree: no rebase left unfinished, the
# branch contains the main branch, the narrative, flai check --strict scoped
# to the story, then the tiers of system-flow.yaml's tests that the branch's
# changes select, of the suites the moves out of the story's state need: those
# the verify of each transition out of it in the workflow file lists, or every
# suite when one gives all or none gives verify, as the baseline's move to
# review does (ADR-0312 §2), with CLOSE_OUT_STORY set to the story in their
# environment (which the scripts and the Go tests a tier runs read to scope
# themselves, ADR-0085). In this repository those are static and behavior, whose
# Go tests are those of the changed packages alone, with -short, on two cores.
# No integration tier runs here, nor the tests of a package that only imports a
# changed one (ADR-0411): the integration suite, with those and the Go tests
# that need real git, and smoke, whose check.sh and lint-md.sh check and lint
# the repository again, run once the story enters the validating lane
# (ADR-0409). --record-issues
# records the check's findings outside the story in design/issues, which the
# commit step commits (S-0249).
# While the merge queue can batch for the project, flai verify leaves to its
# batch the tiers of each suite the move to review leaves out, or that the
# move's verify gives a when matching neither the story's claim nor its changed
# paths, and lists each as queued (ADR-0174, ADR-0359); a tier's own queue and
# when count only while the workflow file does not say (ADR-0323). In this
# repository it leaves none: the board has the validating lane, with which the
# merge queue builds no batch (ADR-0394). Elsewhere the queue can batch when
# the merge-queue host action is on in the configuration flai reads, which
# scripts/flai.sh sets to .flai-cache/config.json and not to flai serve's own,
# accept_reviews is on, and acceptance is local. While it cannot, flai verify
# runs those tiers and says why on a line before its last (S-0466).
set -eu
. "$(dirname "$0")/env.sh"
cd "$ROOT"

usage="usage: scripts/close-out.sh [--fresh] [--all] S-nnnn [git commit options]"
fresh=""
all=""
resolve=""
reuse=""
[ "${CLOSE_OUT_FRESH:-}" != 1 ] || fresh=1
[ "${CLOSE_OUT_ALL:-}" != 1 ] || all=1
[ "${CLOSE_OUT_RESOLVE:-}" != 1 ] || resolve=1
[ "${CLOSE_OUT_RESOLVE_REUSE:-}" != 1 ] || reuse=1
# The tiers flai verify runs inherit this environment: they are not asked.
unset CLOSE_OUT_FRESH CLOSE_OUT_ALL CLOSE_OUT_RESOLVE CLOSE_OUT_RESOLVE_REUSE
while [ $# -ge 1 ]; do
  case "$1" in
    --fresh) fresh=1 ;;
    --all) all=1 ;;
    -*) echo "close-out: unknown option $1 before the story" >&2; echo "$usage" >&2; exit 2 ;;
    *) break ;;
  esac
  shift
done
[ $# -ge 1 ] || { echo "$usage" >&2; exit 2; }
story="$1"
shift

# Every run ends with one line on stdout naming the story, the outcome, and
# the step it stopped at, so nobody runs it again to learn why it stopped
# (S-0266), and the round it ended on when it ran more than one (ADR-0156).
# Set once the story is known: a usage error prints only the usage.
# The trap reads $? before anything else can change it, and exits with it.
# A pass or a stop at flai verify carries the tiers verify reused (S-0341).
step="the worktree check"
hint=""
signal=""
reused=""
tmp=""
round=1
rounds=3
finish() {
  code="$1"
  [ -z "$tmp" ] || rm -rf "$tmp" || :
  [ "$step" = "flai verify" ] || [ "$code" -eq 0 ] || reused=""
  in=""
  [ "$round" -eq 1 ] || in=" in round $round of $rounds"
  if [ -n "$signal" ]; then
    echo "close-out: $story stopped at $step$in ($signal)"
  elif [ "$code" -eq 0 ]; then
    echo "close-out: $story passed every step$in; ready to move to review$reused"
  else
    echo "close-out: $story stopped at $step$in (exit $code)$reused$hint"
  fi
  exit "$code"
}
trap 'finish "$?"' EXIT
# An interrupt exits, which runs the EXIT trap once, with the signal's status.
trap 'signal=interrupted; exit 130' INT
trap 'signal=terminated; exit 143' TERM

# flai verify runs in the story's worktree whatever the checkout it is called
# from, and the commit below is made in this one: they must be the same.
branch="$(git rev-parse --abbrev-ref HEAD)"
[ "$branch" = "story/$story" ] || { echo "close-out: this checkout is on $branch, not story/$story; run this in $story's worktree" >&2; exit 1; }

# run runs a flai verify: its output shows as it comes and is kept, to read
# its last line into $last, and its status goes through a file into $rc,
# which the pipe would otherwise hide.
tmp="$(mktemp -d)"
run() {
  { rc=0; "$ROOT/scripts/flai.sh" verify "$@" || rc=$?; echo "$rc" >"$tmp/status"; } | tee "$tmp/out"
  rc="$(cat "$tmp/status")"
  last="$(tail -n 1 "$tmp/out")"
}

# commit_outstanding commits what is outstanding with the git commit options
# given, and stops when there is something to commit and no options.
commit_outstanding() {
  status="$(git status --porcelain)"
  [ -n "$status" ] || return 0
  [ $# -gt 0 ] || { git status --short >&2; echo "close-out: uncommitted changes and no message; pass the message as git commit options (-m, or -F with a file outside the worktree)" >&2; exit 1; }
  echo "close-out: commit"
  git add -A
  git diff --cached --stat
  git commit "$@"
}

# sync_round runs flai stream sync for the next round, saying why: main moved
# during the run, or the branch was behind main when the close-out was asked
# for. A sync that stops ends the close-out there, its output shown as it
# comes and kept, so that the last line names the merger's state: while the
# merger has the rebase's conflicts, the line the sync printed for it, and
# what to do once every file is approved, in place of resolving them; while
# it cannot take them, why, beside how to resolve them (ADR-0400 §5).
sync_round() {
  round=$((round + 1))
  step="flai stream sync"
  hint="; resolve each conflicting path flai stream sync lists above in the worktree, git add it, run flai stream sync $story again, which continues the rebase, and run this again"
  echo "close-out: $1; flai stream sync $story (round $round of $rounds)"
  { rc=0; "$ROOT/scripts/flai.sh" stream sync "$story" || rc=$?; echo "$rc" >"$tmp/status"; } | tee "$tmp/sync"
  rc="$(cat "$tmp/status")"
  [ "$rc" -ne 0 ] || return 0
  merger="$(grep -m 1 '^The merger has it: ' "$tmp/sync" || :)"
  off="$(grep -m 1 '^The merger does not have it: ' "$tmp/sync" || :)"
  if [ -n "$merger" ]; then
    hint="; the merger has the rebase's conflicts (${merger#The merger has it: }): leave the conflicting paths alone while it settles them, and the operator settles a block it leaves open; once every file is approved, run flai stream sync $story, which continues the rebase, and run this again"
  elif [ -n "$off" ]; then
    hint="$hint (the merger does not have them: ${off#The merger does not have it: })"
  fi
  exit "$rc"
}

while :; do
  step="flai verify"
  hint="; flai verify's last line above names the step it stopped at, or why it could not run"
  reused=""
  echo "close-out: $step $story --record-issues${fresh:+ --fresh}${all:+ --all}${reuse:+ --as-acceptance}"
  # Without --fresh, a second run at an unchanged head and base runs again only
  # the tiers that did not pass, or answers from the record at a commit it
  # passed, and one after a clean rebase reuses the tiers main's new paths do
  # not select, wherever they stand (ADR-0156, ADR-0342), or, under
  # CLOSE_OUT_RESOLVE_REUSE=1, those main's new paths that overlap the
  # branch's change set do not select (S-0867). One after new commits on the
  # branch, such as a fix a review asked for, runs again only the tiers whose
  # paths match what they changed, when the base commit is the same and neither
  # run had anything uncommitted (ADR-0415). verify's last line then ends
  # "(reused N tiers from <time>)".
  run "$story" --record-issues ${fresh:+"--fresh"} ${all:+"--all"} ${reuse:+"--as-acceptance"}
  # Only the first round is fresh: a later one reuses what this run passed.
  fresh=""
  case "$last" in
    "verify: $story "*" (reused "[0-9]*" tier"*")") reused=" (${last##*" ("}" ;;
  esac
  if [ "$rc" -ne 0 ]; then
    # The branch was behind main when the close-out was asked for, or main
    # moved since the last round's sync, when it stopped at the sync step: it
    # commits, since flai stream sync refuses uncommitted changes, syncs, and
    # verifies again within the same rounds (I-0383). At any other step, or
    # after the last round, it stops here.
    case "$last" in
      "verify: $story stopped at sync ("*) ;;
      *) exit "$rc" ;;
    esac
    [ "$round" -lt "$rounds" ] || exit "$rc"
    step="commit"
    hint=""
    commit_outstanding "$@"
    sync_round "the branch is behind main"
    continue
  fi
  hint=""

  step="commit"
  commit_outstanding "$@"

  # The branch still contains the main branch flai verify checked it against,
  # which may have moved while the tiers ran: flai verify --sync-only asks again
  # at the new head, and passes over commits on the main branch that change only
  # paths under flai's folders (wip/ and design/digest, analysis, and issues)
  # the branch does not change, such as flai's replans (ADR-0135, ADR-0342).
  step="the sync check"
  hint="; run flai stream sync $story, resolve what it reports, and run this again"
  # Under CLOSE_OUT_RESOLVE=1 it passes over a main that moved when the
  # acceptance's gate would send back no tier, saying so on a line before its
  # last, and stops naming the tiers and paths when it would.
  echo "close-out: flai verify $story --sync-only${resolve:+ --as-acceptance}"
  run "$story" --sync-only ${resolve:+"--as-acceptance"}
  [ "$rc" -ne 0 ] || break
  # Main moved, such as by an acceptance, when it stopped at the sync step; at
  # any other step, or after the last round, the close-out stops here. Else it
  # syncs and runs every step again (I-0136, ADR-0156).
  case "$last" in
    "verify: $story stopped at sync ("*) ;;
    *) exit "$rc" ;;
  esac
  [ "$round" -lt "$rounds" ] || exit "$rc"
  # The round line names the tiers and paths main sends back when the last
  # check named them (ADR-0330 §5).
  why="main moved during the run"
  case "$last" in
    "verify: $story stopped at sync (sends back "*")")
      why="$why and ${last#"verify: $story stopped at sync ("}"
      why="${why%")"}"
      ;;
  esac
  sync_round "$why"
done
hint=""

step="the clean worktree check"
status="$(git status --porcelain)"
[ -z "$status" ] || { git status --short >&2; echo "close-out: the worktree is not clean after the commit" >&2; exit 1; }
# The EXIT trap prints the passing line.
