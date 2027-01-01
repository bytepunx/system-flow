#!/usr/bin/env sh
# Checks test-cost.sh, offline, on a small Go module in a scratch repository
# (S-1117): the packages that import each one, directly, through a third, and
# through a test's import alone; the sums, from a times file whose figures are
# known; a package whose tests fail and one with none; a --from file that is
# missing or damaged, and each argument it refuses; and the stories of a window, one of which changed no Go
# file, one a package that is no longer there, and one that is not accepted.
# Skips when go or git is absent.
set -eu
here="$(cd "$(dirname "$0")" && pwd)"
. "$here/env.sh"
for tool in go git; do
  command -v "$tool" >/dev/null 2>&1 || { echo "test-cost-test: skipped, $tool is not on PATH"; exit 0; }
done

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
repo="$tmp/repo"
out="$tmp/out"
err="$tmp/err"
failures=0

pass() { echo "PASS $1"; }
fail() {
  echo "FAIL $1: $2"
  failures=$((failures + 1))
}
# run runs the scratch repository's test-cost.sh, its output in $out and $err
# and its exit status in $status.
run() {
  status=0
  "$repo/scripts/test-cost.sh" "$@" >"$out" 2>"$err" || status=$?
}
# holds checks that a line of $2, with its runs of spaces made one, is $3 or,
# where $3 ends in a *, begins with it.
holds() {
  if tr -s ' ' <"$2" | sed 's/ $//' | awk -v want="$3" '
    BEGIN { open = want ~ /\*$/; if (open) want = substr(want, 1, length(want) - 1) }
    $0 == want || (open && index($0, want) == 1) { found = 1 }
    END { exit !found }'; then
    pass "$1"
  else
    fail "$1" "no line '$3' in: $(cat "$2")"
  fi
}
exits() {
  if [ "$status" -eq "$2" ]; then pass "$1"; else fail "$1" "exit $status, not $2: $(cat "$err")"; fi
}
# package writes a package of the module: its folder, what it imports, and the
# body of its test, none when empty; a fourth argument is what the test imports.
package() {
  dir="$repo/flai/$1"
  name="$(basename "$1")"
  mkdir -p "$dir"
  {
    echo "package $name"
    for i in $2; do echo "import _ \"example.test/m/$i\""; done
  } >"$dir/$name.go"
  if [ -n "$3" ]; then
    {
      echo "package $name"
      echo 'import "testing"'
      for i in ${4:-}; do echo "import _ \"example.test/m/$i\""; done
      echo "func TestIt(t *testing.T) { $3 }"
    } >"$dir/${name}_test.go"
  fi
}
commit() {
  git -C "$repo" add -A
  GIT_AUTHOR_DATE="$1" GIT_COMMITTER_DATE="$1" git -C "$repo" commit -q --allow-empty -m "$2"
}

# base <- middle <- top, and tested, which only a test of helper imports.
mkdir -p "$repo/scripts" "$repo/flai" "$repo/design"
cp "$here/env.sh" "$here/test-cost.sh" "$here/no-git-identity.sh" "$here/no-git-identity.gitconfig" "$repo/scripts/"
printf '.flai-cache/\nbin/\n' >"$repo/.gitignore"
printf 'module example.test/m\n\ngo 1.21\n' >"$repo/flai/go.mod"
printf 'package main\n\nfunc main() {}\n' >"$repo/flai/main.go"
package base "" "t.Log(1)"
package middle base "t.Log(1)"
package top middle "t.Log(1)"
package tested "" "t.Log(1)"
package helper "" "t.Log(1)" tested
package quiet "" ""
git init -q -b main "$repo"
git -C "$repo" config user.name "Test Cost"
git -C "$repo" config user.email "test-cost@example.invalid"
commit 2026-01-01T00:00:00Z "chore: start"

# The times are given, so that the sums are known.
times="$tmp/times.tsv"
{
  echo "# test-cost.sh times 1: package, result, seconds"
  printf '%s\t%s\t%s\n' . none 0.00 base ok 1.00 middle ok 2.50 top ok 4.00 tested ok 8.00 helper ok 16.00 quiet none 0.00
} >"$times"

run --from "$times"
exits "a times file with every package passes" 0
holds "a package with no importer costs its own tests" "$out" "top ok 4.0 0 4.0"
holds "an importer through a third package counts" "$out" "base ok 1.0 2 7.5 middle top"
holds "an importer through a test import alone counts" "$out" "tested ok 8.0 1 24.0 helper"
holds "a package with no tests costs none" "$out" "quiet none 0.0 0 0.0"
holds "the total is every package once" "$out" "7 packages, 31.5 s of tests"

# The stories: S-0001 changes base, and a file in its testdata; S-0002 only a
# document; S-0003 a package it moves away and one that stays; S-0004 is not
# accepted; S-0005 is accepted before the window.
echo "// changed" >>"$repo/flai/tested/tested.go"
commit 2026-01-02T00:00:00Z "feat: [S-0005] change tested"
commit 2026-01-02T01:00:00Z "chore: [S-0005] accept and archive"
echo "// changed" >>"$repo/flai/base/base.go"
commit 2026-01-08T00:00:00Z "feat: [S-0001] change base"
mkdir -p "$repo/flai/base/testdata/deep"
echo data >"$repo/flai/base/testdata/deep/one.txt"
commit 2026-01-11T00:00:00Z "test: [S-0001] a fixture of base's"
commit 2026-01-11T01:00:00Z "chore: [S-0001] accept and archive"
echo words >"$repo/design/words.md"
commit 2026-01-12T00:00:00Z "docs: [S-0002] words"
commit 2026-01-12T01:00:00Z "chore: [S-0002] accept and archive, with E-0001"
package old "" "t.Log(1)"
echo "// changed" >>"$repo/flai/middle/middle.go"
commit 2026-01-13T00:00:00Z "feat: [S-0003] add old"
rm -r "$repo/flai/old"
commit 2026-01-13T01:00:00Z "refactor: [S-0003] old is gone"
commit 2026-01-13T02:00:00Z "chore: [S-0003] accept and archive"
echo "// changed" >>"$repo/flai/top/top.go"
commit 2026-01-14T00:00:00Z "feat: [S-0004] change top"

run --from "$times" --stories 2026-01-10
exits "a replay of the stories passes" 0
holds "a story selects its packages and their importers, from its commits before the window too" "$out" "S-0001 1 1.0 2 7.5 base"
holds "a story that changed no Go file selects none" "$out" "S-0002 0 0.0 0 0.0 none: no path under flai/"
holds "a package that is gone is named and has no time" "$out" "S-0003 1 2.5 1 6.5 middle gone: old"
holds "only the stories accepted in the window count" "$out" "3 stories accepted since 2026-01-10, 2 of them with a package under flai/"
holds "the sums are over the stories with a package" "$out" "changed packages alone: p50 1.0 s, p85 2.5 s, sum 3.5 s"
holds "the sums with importers count a package once a story" "$out" "with their importers: p50 6.5 s, p85 7.5 s, sum 14.0 s"
run --from "$times" --stories 2026-01-01 --until 2026-01-03
holds "--until ends the window" "$out" "1 stories accepted since 2026-01-01 until 2026-01-03, 1 of them with a package under flai/"

run --from "$times" --stories 2026-01-11T01:00:01Z --until 2026-01-12T01:00:00Z
holds "a window may be given to the second" "$out" "1 stories accepted since 2026-01-11T01:00:01Z until 2026-01-12T01:00:00Z, 0 of them with a package under flai/"
run --from "$times" --stories 2026-01-11
holds "a date is its first second, whatever the time of day" "$out" "3 stories accepted since 2026-01-11, 2 of them with a package under flai/"

# A times file older than the tree: a package it does not hold is named.
grep -v '^top' "$times" >"$tmp/older.tsv"
run --from "$tmp/older.tsv" --stories 2026-01-10
exits "a times file that lacks a package is still used" 0
holds "a package with no time says so" "$out" "top untimed 0.0 0 0.0"
holds "a story whose importers have no time says so" "$out" "S-0001 1 1.0 2 3.5 base untimed: top"
holds "the packages with no time are named" "$err" "test-cost.sh: no time for: top"

# --from files it cannot use, and arguments.
run --from "$tmp/absent.tsv"
exits "a missing --from file is refused" 2
holds "a missing --from file is named" "$err" "test-cost.sh: --from $tmp/absent.tsv is not a file; make one with --save"
echo "top ok" >"$tmp/other.txt"
run --from "$tmp/other.txt"
exits "a --from file that is not a times file is refused" 2
printf 'top\tok\n' >>"$times.cut"
cat "$times" "$times.cut" >"$tmp/cut.tsv"
run --from "$tmp/cut.tsv"
exits "a --from file cut in a line is refused" 2
holds "the damaged line is named" "$err" "test-cost.sh: --from $tmp/cut.tsv is damaged: line 9 is not a package*"
: >"$tmp/empty.tsv"
run --from "$tmp/empty.tsv"
exits "an empty --from file is refused" 2
run --stories
exits "--stories with no date is refused" 2
run --until 2026-01-03
exits "--until without --stories is refused" 2
run --from "$times" --stories lately
exits "a --stories that is no date is refused" 2
holds "the word that is no date is named" "$err" "test-cost.sh: --stories lately is not a date such as*"
for when in 2026-13-01 2026-02-29 2026-01-00 2026-01-10T24:00:00Z 2026-01-10T01:60:00Z 2026-01-10T01:00; do
  run --from "$times" --stories "$when"
  exits "$when, which does not exist or is cut short, is refused" 2
done
run --from "$times" --stories 2024-02-29
exits "the 29th of February of a leap year is a date" 0
run --from "$times" --stories 2026-01-01 --until later
exits "an --until that is no date is refused" 2
run --from "$times" --save "$tmp/both.tsv"
exits "--save with --from is refused" 2
run --save "$tmp/nowhere/kept.tsv"
exits "a --save in a folder that does not exist is refused" 2
holds "that folder's file is named" "$err" "test-cost.sh: --save $tmp/nowhere/kept.tsv: its folder does not exist"
run --speed
exits "an unknown argument is refused" 2
git -C "$repo" branch -q -m main trunk
run --from "$times" --stories 2026-01-10
exits "a repository with no main branch is refused" 2
git -C "$repo" branch -q -m trunk main

# A real run: a package whose tests fail is named, the rest is printed, the
# exit is 1, and the times it keeps are a --from file.
package broken "" 't.Fatal("no")'
run --save "$tmp/kept.tsv"
exits "a run with a failing package exits 1" 1
holds "the failing package has its line" "$out" "broken fail *"
holds "the packages after it are printed too" "$out" "top ok *"
holds "the failing package is named" "$err" "test-cost.sh: tests failed in: broken"
holds "its failing test is named" "$err" " example.test/m/broken TestIt"
rm "$repo/flai/broken/broken_test.go"
echo "func {" >>"$repo/flai/quiet/quiet.go"
run
exits "a package that does not build stops the script" 1
git -C "$repo" checkout -q -- flai/quiet
run --from "$tmp/kept.tsv"
exits "the times of a failed run still fail a replay" 1
grep -v '^broken' "$tmp/kept.tsv" >"$tmp/passed.tsv"
rm -r "$repo/flai/broken"
run --from "$tmp/passed.tsv"
exits "kept times are a --from file" 0

if [ "$failures" -gt 0 ]; then
  echo "test-cost-test: $failures failed"
  exit 1
fi
echo "test-cost-test: passed"
