#!/usr/bin/env sh
# What a change to each of flai's Go packages costs in tests (E-0048), printed
# the same way before and after a split.
#
#   scripts/test-cost.sh [--save <file>] [--from <file>] [--stories <since> [--until <when>]]
#
# The first table has a line for each package under flai/: the seconds its
# -short tests took, the number of packages that import it, directly or through
# others, the seconds of it and them together, and their names. With --stories,
# a second table has a line for each story accepted on main from <since> up to
# <when>: the packages its paths under flai/ select, and their seconds, first
# alone and then with the packages that import them. Each is a date, 2026-12-04,
# which is its first second in UTC, or a time, 2026-12-04T15:00:00Z, so that the
# same window gives the same stories whenever it is asked for.
#
# The times come from one run of the whole module under the settings of the
# go-test tier in system-flow.yaml: -short, -p 1, GOMAXPROCS=2, -count=1, so
# that none comes from Go's cache, and none of the host's git identity. A time
# is the test binary's own, without compiling and linking it. The run takes 10
# to 20 minutes; --save keeps its times in <file>, and --from takes the times of
# such a file in place of a run.
#
# Paths select packages as that tier does (flai/internal/verify): a file counts
# for the nearest package at or above it, and an import in a test file counts as
# any other. A package a story changed that is no longer there is named after
# "gone:" and has no time in the sums, so that a replay after a split does not
# take it for a saving. A package --from has no time for is named after
# "untimed:" in the same way.
#
# Exits 1, after printing everything, when a package's tests failed or gave no
# result, naming each; 2, before any test runs, on an argument, a --from file,
# or a repository it cannot use.
set -eu
. "$(dirname "$0")/env.sh"

usage="usage: scripts/test-cost.sh [--save <file>] [--from <file>] [--stories <since> [--until <when>]]"
refuse() {
  echo "test-cost.sh: $1" >&2
  exit 2
}
# absolute prints $1 as an absolute path, since the script changes folder.
absolute() {
  case "$1" in
    /*) printf '%s\n' "$1" ;;
    *) printf '%s/%s\n' "$PWD" "$1" ;;
  esac
}
# moment prints the time the date or time $2 names, for option $1. git log reads
# a bare date as that day at the present time of day, a word it does not know as
# now, and a day or an hour that does not exist as another one.
moment() {
  printf '%s\n' "$2" | awk '
    { at = $0; if (at ~ /^[0-9-]+$/) at = at "T00:00:00Z" }
    at !~ /^[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9]Z$/ { exit 1 }
    {
      y = substr(at, 1, 4) + 0; m = substr(at, 6, 2) + 0; d = substr(at, 9, 2) + 0
      days = m == 2 ? ((y % 4 == 0 && y % 100 != 0) || y % 400 == 0 ? 29 : 28) : (m == 4 || m == 6 || m == 9 || m == 11 ? 30 : 31)
      if (m < 1 || m > 12 || d < 1 || d > days) exit 1
      if (substr(at, 12, 2) > 23 || substr(at, 15, 2) > 59 || substr(at, 18, 2) > 59) exit 1
      print at
    }' || refuse "$1 $2 is not a date such as 2026-12-04 or a time such as 2026-12-04T15:00:00Z"
}
from="" save="" since="" until=""
while [ "$#" -gt 0 ]; do
  case "$1" in
    --from | --save | --stories | --until)
      if [ "$#" -lt 2 ] || [ -z "$2" ]; then refuse "$1 needs a value; $usage"; fi
      ;;
  esac
  case "$1" in
    --from) from="$(absolute "$2")" ;;
    --save) save="$(absolute "$2")" ;;
    --stories) since="$2" ;;
    --until) until="$2" ;;
    -h | --help) echo "$usage"; exit 0 ;;
    *) refuse "unknown argument $1; $usage" ;;
  esac
  shift 2
done
[ -z "$until" ] || [ -n "$since" ] || refuse "--until needs --stories; $usage"
since_at="" until_at=""
[ -z "$since" ] || since_at="$(moment --stories "$since")"
[ -z "$until" ] || until_at="$(moment --until "$until")"
main=main
if [ -n "$since" ]; then
  git -C "$ROOT" rev-parse -q --verify "refs/heads/$main" >/dev/null || refuse "--stories reads the branch $main, which $ROOT does not have"
fi
[ -z "$from" ] || [ -z "$save" ] || refuse "--save keeps the times of a run, and --from makes none; give one of them"

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
tab="$(printf '\t')"
header="# test-cost.sh times 1: package, result, seconds"

if [ -n "$from" ]; then
  [ -f "$from" ] || refuse "--from $from is not a file; make one with --save"
  awk -F '\t' -v header="$header" '
    NR == 1 { if ($0 != header) { print "its first line is not \"" header "\""; exit }; next }
    NF != 3 || $1 == "" || $2 !~ /^(ok|fail|none)$/ || $3 !~ /^[0-9]+(\.[0-9]+)?$/ { print "line " NR " is not a package, a result, and seconds: " $0; exit }
    seen[$1]++ { print "line " NR " gives " $1 " a second time"; exit }
    END { if (NR < 2) print "it holds no times" }' "$from" >"$work/damage"
  [ ! -s "$work/damage" ] || refuse "--from $from is damaged: $(head -n 1 "$work/damage"); make it again with --save"
fi
[ -z "$save" ] || [ -d "$(dirname "$save")" ] || refuse "--save $save: its folder does not exist"

cd "$ROOT/flai"
module="$(go list -m)"
# A line for each package, "P <package>", and for each import of a package of
# the module, in its own files or its test files, "I <importer> <imported>".
# shellcheck disable=SC2016 # a Go template, whose $p is not the shell's
go list -f '{{$p := .ImportPath}}P {{$p}}{{range .Imports}}
I {{$p}} {{.}}{{end}}{{range .TestImports}}
I {{$p}} {{.}}{{end}}{{range .XTestImports}}
I {{$p}} {{.}}{{end}}' ./... >"$work/list"
# Every name relative to flai/, "." for flai/ itself, as system-flow's own tools
# and flai/domains.yaml give it.
awk -v module="$module" '
  function rel(p) {
    if (p == module) return "."
    if (index(p, module "/") == 1) return substr(p, length(module) + 2)
    return ""
  }
  $1 == "P" { print "P\t" rel($2) }
  $1 == "I" && rel($3) != "" && $3 != $2 { print "I\t" rel($2) "\t" rel($3) }' "$work/list" | LC_ALL=C sort -u >"$work/graph"
# "<package> <member>" for each package and each member of what a change to it
# reaches: itself, and every package that imports it, directly or through others.
awk -F '\t' '
  $1 == "P" { pkg[++n] = $2 }
  $1 == "I" { by[$3] = by[$3] $2 "\t" }
  END {
    for (i = 1; i <= n; i++) {
      split("", seen)
      head = 1; tail = 1; queue[1] = pkg[i]; seen[pkg[i]] = 1
      while (head <= tail) {
        p = queue[head++]
        print pkg[i] "\t" p
        m = split(by[p], next_, "\t")
        for (j = 1; j < m; j++) if (!(next_[j] in seen)) { seen[next_[j]] = 1; queue[++tail] = next_[j] }
      }
    }
  }' "$work/graph" | LC_ALL=C sort >"$work/reach"

if [ -n "$from" ]; then
  cp "$from" "$work/times"
  echo "times: from $from"
else
  echo "test-cost.sh: running the -short tests of $(grep -c "^P" "$work/graph") packages; this takes 10 to 20 minutes" >&2
  # 20 minutes a package: the slowest took under 5 with the host at a load of 17.
  "$ROOT/scripts/no-git-identity.sh" env GOMAXPROCS=2 go test -json -p 1 -short -count=1 -timeout 20m -skip '^TestGateway' ./... >"$work/run" 2>"$work/run.err" || true
  # A package's own events carry no Test, so Package stands right before Elapsed.
  awk -v module="$module" -v header="$header" '
    BEGIN { print header }
    /^\{("Time":"[^"]*",)?"Action":"(pass|fail|skip)","Package":"[^"]*","Elapsed":/ {
      result = /"Action":"pass"/ ? "ok" : /"Action":"fail"/ ? "fail" : "none"
      p = $0; sub(/^.*"Package":"/, "", p); sub(/".*$/, "", p)
      s = $0; sub(/^.*"Elapsed":/, "", s); sub(/[,}].*$/, "", s)
      p = p == module ? "." : substr(p, length(module) + 2)
      printf "%s\t%s\t%.2f\n", p, result, s
    }' "$work/run" >"$work/times"
  echo "times: a run of $(date -u +%Y-%m-%dT%H:%M:%SZ), at $(git rev-parse --short HEAD 2>/dev/null || echo "no commit")"
  if [ -n "$save" ]; then
    cp "$work/times" "$save"
    echo "times kept in $save"
  fi
fi

echo
awk -F '\t' '
  FILENAME == ARGV[1] { if (FNR > 1) { result[$1] = $2; secs[$1] = $3 }; next }
  {
    if (!($1 in own)) { own[$1] = 1; order[++n] = $1 }
    sum[$1] += secs[$2]
    if ($2 != $1) { count[$1]++; names[$1] = names[$1] " " $2 }
  }
  END {
    printf "%-32s %-7s %9s %9s %14s  %s\n", "PACKAGE", "TESTS", "SECONDS", "IMPORTERS", "WITH IMPORTERS", "IMPORTED BY"
    for (i = 1; i <= n; i++) {
      p = order[i]
      total += secs[p]
      printf "%-32s %-7s %9.1f %9d %14.1f %s\n", p, (p in result) ? result[p] : "untimed", secs[p], count[p], sum[p], names[p]
    }
    printf "%d packages, %.1f s of tests\n", n, total
  }' "$work/times" "$work/reach"

if [ -n "$since" ]; then
  # The stories accepted in the window, by the commit flai accept makes. A
  # commit of a story that is not accepted yet, such as a waived criterion's, is
  # none of them.
  set -- --since="$since_at"
  [ -z "$until" ] || set -- "$@" --until="$until_at"
  git -C "$ROOT" log "$main" "$@" --reverse --format='%s' |
    sed -n 's/^chore: \[\(S-[0-9]*\)\] accept and archive.*$/\1/p' >"$work/accepted"
  # Every path each story's commits changed, a renamed file under both names.
  git -C "$ROOT" -c core.quotepath=off log "$main" --no-merges --no-renames --name-only --format='@%s' -- flai |
    awk '
      /^@/ { story = ""; if (match($0, /\[S-[0-9]+\]/)) story = substr($0, RSTART + 1, RLENGTH - 2); next }
      $0 != "" && story != "" { print story "\t" substr($0, length("flai/") + 1) }' | LC_ALL=C sort -u >"$work/paths"
  echo
  awk -F '\t' -v since="$since" -v until="$until" '
    # add puts p in the space-separated set list names, once.
    function add(list, p) { return index(" " list " ", " " p " ") ? list : (list == "" ? p : list " " p) }
    # holder is the package that holds the path, "" when it is gone: a Go file
    # counts for its own folder, any other for the nearest package at or above
    # it, and a folder the go tool ignores for the one above. gone is set to the
    # folder of a package that is no longer there.
    function holder(path, go, i, m, parts, d, own) {
      gone = ""
      go = path ~ /\.go$/
      m = split(path, parts, "/")
      d = "."
      for (i = 1; i < m; i++) {
        if (parts[i] == "testdata" || parts[i] ~ /^[._]/) { go = 0; break }
        d = d == "." ? parts[i] : d "/" parts[i]
      }
      own = d
      while (!(d in pkg)) {
        if (go || d !~ /\//) { gone = own; return "" }
        sub(/\/[^\/]*$/, "", d)
      }
      return d
    }
    function sortn(a, n, i, j, t) { for (i = 2; i <= n; i++) { t = a[i]; for (j = i - 1; j >= 1 && a[j] > t; j--) a[j + 1] = a[j]; a[j + 1] = t } }
    function at(a, n, q, i) { if (n == 0) return 0; i = int(q * n); if (i < q * n) i++; return a[i < 1 ? 1 : i] }
    FILENAME == ARGV[1] { if (FNR > 1) { secs[$1] = $3; timed[$1] = 1 }; next }
    FILENAME == ARGV[2] { pkg[$1] = 1; reach[$1] = reach[$1] " " $2; next }
    FILENAME == ARGV[3] {
      p = holder($2)
      if (p != "") changed[$1] = add(changed[$1], p)
      else missing[$1] = add(missing[$1], gone)
      next
    }
    !($1 in listed) { listed[$1] = 1; story[++n] = $1 }
    END {
      printf "%-8s %8s %9s %9s %14s  %s\n", "STORY", "PACKAGES", "SECONDS", "IMPORTERS", "WITH IMPORTERS", "PACKAGES CHANGED"
      for (i = 1; i <= n; i++) {
        s = story[i]
        alone = 0; whole = 0; reached = 0; untimed = ""
        split("", seen)
        m = split(changed[s], c, " ")
        for (j = 1; j <= m; j++) seen[c[j]] = 1
        for (j = 1; j <= m; j++) {
          alone += secs[c[j]]
          if (!(c[j] in timed)) untimed = add(untimed, c[j])
          k = split(reach[c[j]], r, " ")
          for (l = 1; l <= k; l++) if (!(r[l] in counted) || counted[r[l]] != s) {
            counted[r[l]] = s
            whole += secs[r[l]]
            if (!(r[l] in seen)) reached++
            if (!(r[l] in timed)) untimed = add(untimed, r[l])
          }
        }
        note = m ? changed[s] : missing[s] == "" ? "none: no path under flai/" : ""
        if (missing[s] != "") note = note (note == "" ? "" : "  ") "gone: " missing[s]
        if (untimed != "") note = note "  untimed: " untimed
        printf "%-8s %8d %9.1f %9d %14.1f  %s\n", s, m, alone, reached, whole, note
        if (m) { a[++go] = alone; w[go] = whole; asum += alone; wsum += whole }
      }
      sortn(a, go); sortn(w, go)
      printf "%d stories accepted since %s%s, %d of them with a package under flai/\n", n, since, until == "" ? "" : " until " until, go
      printf "changed packages alone:  p50 %.1f s, p85 %.1f s, sum %.1f s\n", at(a, go, 0.5), at(a, go, 0.85), asum
      printf "with their importers:    p50 %.1f s, p85 %.1f s, sum %.1f s\n", at(w, go, 0.5), at(w, go, 0.85), wsum
    }' "$work/times" "$work/reach" "$work/paths" "$work/accepted"
fi

# Last, so that nothing above is lost: what the times do not say.
status=0
failed="$(awk -F '\t' '$2 == "fail" { printf " %s", $1 }' "$work/times")"
if [ -n "$failed" ]; then
  status=1
  echo "test-cost.sh: tests failed in:$failed" >&2
  if [ -s "$work/run" ]; then
    sed -n 's/^.*"Action":"fail","Package":"\([^"]*\)","Test":"\([^"]*\)".*$/  \1 \2/p' "$work/run" >&2
    cat "$work/run.err" >&2
  fi
fi
untimed="$(awk -F '\t' 'FILENAME == ARGV[1] { timed[$1] = 1; next } $1 == "P" && !($2 in timed) { printf " %s", $2 }' "$work/times" "$work/graph")"
if [ -n "$untimed" ]; then
  echo "test-cost.sh: no time for:$untimed" >&2
  [ -n "$from" ] || status=1
fi
removed="$(awk -F "$tab" 'FILENAME == ARGV[1] { there[$2] = 1; next } FNR > 1 && !($1 in there) { printf " %s", $1 }' "$work/graph" "$work/times")"
[ -z "$removed" ] || echo "test-cost.sh: timed, but no longer there:$removed" >&2
exit "$status"
