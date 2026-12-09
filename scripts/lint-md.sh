#!/usr/bin/env sh
# Lint every markdown file with the same globs and config as system-flow-check.yml,
# or, given files relative to the root, just those (as flai test's markdown tier
# names the ones it selected).
# In a close-out, which exports the story as CLOSE_OUT_STORY, the run with no
# files leaves out wip/, which the branch holds as the main branch last committed
# it, and lints instead the markdown under wip/ that the story changes against
# the main branch (committed since the merge base, uncommitted, or untracked), so
# a bad line another agent commits to main's wip fails no other story (S-0345,
# I-0117). In a merge queue batch, which exports its stories comma-separated as
# MERGE_QUEUE_STORIES, it does the same for what the batch's checkout changes,
# so a bad line on main's wip fails no batch either (I-0174). The main branch
# is the one the main checkout has, as close-out.sh takes it.
# The pinned markdownlint-cli2 is the version scripts/tools/markdownlint/
# package.json names, and that folder's package-lock.json pins it and every
# package under it by hash (S-0905, I-0394). It runs the markdownlint-cli2 on
# PATH when that is the pinned version, as scripts/install-tools.sh links it
# from the main checkout's bin/, which env.sh puts on PATH (S-0609, cause 19 in
# design/system/server-performance.md). Otherwise it runs the copy in env.sh's
# tool cache, $TOOL_CACHE/markdownlint, and first installs it there with npm ci
# from that lockfile when it is missing or not the pinned one, so it works on a
# fresh clone and in CI with Node alone. The install goes to a temporary folder
# beside it, renamed into place once whole, since many worktrees and close-outs
# lint at once: a run that loses the race keeps the winner's copy.
# With --bin, it lints nothing: it finds, or installs, that markdownlint-cli2
# the same way and prints the path of the executable to run, alone on stdout,
# so mdlint-fixtures.sh runs the version this script does.
set -eu
. "$(dirname "$0")/env.sh"
cd "$ROOT"
bin_only=
if [ "${1:-}" = --bin ]; then
  bin_only=1
  shift
  # Its progress lines go to stderr, and so does npm ci's output, so stdout
  # holds the path alone.
  exec 3>&1 1>&2
fi
MDLINT_TOOL="$ROOT/scripts/tools/markdownlint"
MDLINT_PIN="$(sed -n 's/^[[:space:]]*"markdownlint-cli2":[[:space:]]*"\([0-9][^"]*\)".*/\1/p' "$MDLINT_TOOL/package.json")"
if [ -z "$MDLINT_PIN" ]; then
  echo "lint-md: scripts/tools/markdownlint/package.json names no exact version of markdownlint-cli2" >&2
  exit 1
fi
if [ -n "${MDLINT_VERSION:-}" ] && [ "$MDLINT_VERSION" != "$MDLINT_PIN" ]; then
  echo "lint-md: MDLINT_VERSION is $MDLINT_VERSION, but scripts/tools/markdownlint/package.json pins markdownlint-cli2 $MDLINT_PIN; unset MDLINT_VERSION, or change the pin there and regenerate its lockfile with npm install --package-lock-only" >&2
  exit 1
fi
MDLINT_VERSION="$MDLINT_PIN"
# mdlint_installed says whether the markdownlint-cli2 on PATH is MDLINT_VERSION,
# from the package.json beside the script its link resolves to, without
# starting node.
mdlint_installed() {
  mdlint_bin="$(command -v markdownlint-cli2 2>/dev/null)" || return 1
  mdlint_real="$(readlink -f "$mdlint_bin" 2>/dev/null)" || return 1
  mdlint_pkg="$(dirname "$mdlint_real")/package.json"
  [ -f "$mdlint_pkg" ] && grep -q "\"version\": \"$MDLINT_VERSION\"" "$mdlint_pkg"
}
# mdlint_cached says whether prefix $1 holds what scripts/tools/markdownlint
# pins: the same lockfile, and markdownlint-cli2 at MDLINT_VERSION.
mdlint_cached() {
  cmp -s "$MDLINT_TOOL/package-lock.json" "$1/package-lock.json" &&
    grep -qs "\"version\": \"$MDLINT_VERSION\"" "$1/node_modules/markdownlint-cli2/package.json" &&
    [ -x "$1/node_modules/.bin/markdownlint-cli2" ]
}
# mdlint_install installs scripts/tools/markdownlint into MDLINT_PREFIX with npm
# ci from its lockfile, which refuses a package whose hash differs from the
# lockfile's. It installs into a temporary folder beside MDLINT_PREFIX and
# renames that into place, so another run sees no copy or a whole one; when
# another run's copy took the place first, it keeps that one and removes its own.
mdlint_install() {
  command -v npm >/dev/null 2>&1 || { echo "lint-md: npm not found; install Node, or markdownlint-cli2 $MDLINT_VERSION with scripts/install-tools.sh" >&2; exit 1; }
  mdlint_tmp="$(mktemp -d "$MDLINT_PREFIX.tmp.XXXXXX")"
  trap 'rm -rf "$mdlint_tmp"' EXIT
  cp "$MDLINT_TOOL/package.json" "$MDLINT_TOOL/package-lock.json" "$mdlint_tmp/"
  npm ci --prefix "$mdlint_tmp" --no-audit --no-fund --loglevel=error
  if [ -e "$MDLINT_PREFIX" ] && ! mdlint_cached "$MDLINT_PREFIX"; then
    # Another version, as an earlier pin left it: set it aside, then remove it.
    # When the rename fails, another run has set it aside already.
    if mv "$MDLINT_PREFIX" "$MDLINT_PREFIX.old.$$" 2>/dev/null; then
      rm -rf "$MDLINT_PREFIX.old.$$"
    fi
  fi
  if [ ! -e "$MDLINT_PREFIX" ]; then
    mv "$mdlint_tmp" "$MDLINT_PREFIX"
  fi
  # When another run's copy took the place between the test and the rename, mv
  # moved this one inside it; remove it there, or where it was made.
  rm -rf "$mdlint_tmp" "${MDLINT_PREFIX:?}/${mdlint_tmp##*/}"
  trap - EXIT
}
if mdlint_installed; then
  echo "lint-md: markdownlint-cli2 $MDLINT_VERSION, installed"
  mdlint() { markdownlint-cli2 "$@"; }
else
  MDLINT_PREFIX="$TOOL_CACHE/markdownlint"
  if mdlint_cached "$MDLINT_PREFIX"; then
    echo "lint-md: markdownlint-cli2 $MDLINT_VERSION, from $MDLINT_PREFIX"
  else
    echo "lint-md: markdownlint-cli2 $MDLINT_VERSION, installing into $MDLINT_PREFIX from scripts/tools/markdownlint/package-lock.json"
    mdlint_install
  fi
  mdlint() { "$MDLINT_PREFIX/node_modules/.bin/markdownlint-cli2" "$@"; }
fi
if [ -n "$bin_only" ]; then
  if mdlint_installed; then
    command -v markdownlint-cli2 >&3
  else
    printf '%s\n' "$MDLINT_PREFIX/node_modules/.bin/markdownlint-cli2" >&3
  fi
  exit 0
fi
if [ "$#" -gt 0 ]; then
  mdlint "$@"
  exit
fi
if [ -z "${CLOSE_OUT_STORY:-}" ] && [ -z "${MERGE_QUEUE_STORIES:-}" ]; then
  mdlint \
    "**/*.md" "!**/node_modules/**" "!**/testdata/**" "!bin/**" "!flaiover/build/**" "!**/.svelte-kit/**" "!.flai-cache/**"
  exit
fi

main="$(git -C "$CACHE_ROOT" rev-parse --abbrev-ref HEAD)"
base="$(git merge-base "$main" HEAD)" || { echo "lint-md: no merge base between $main and HEAD" >&2; exit 1; }
# Against the merge base, git diff compares the worktree, so it holds what the
# branch committed and what is not committed yet; deleted files are left out.
changed="$(git diff --name-only --diff-filter=d "$base" -- 'wip/*.md' && git ls-files --others --exclude-standard -- 'wip/*.md')"
if [ -n "${CLOSE_OUT_STORY:-}" ]; then
  echo "lint-md: close-out of $CLOSE_OUT_STORY: wip/ only where the story changes it against $main"
else
  echo "lint-md: merge queue batch of $MERGE_QUEUE_STORIES: wip/ only where the batch changes it against $main"
fi
rc=0
mdlint \
  "**/*.md" "!**/node_modules/**" "!**/testdata/**" "!bin/**" "!flaiover/build/**" "!**/.svelte-kit/**" "!.flai-cache/**" "!wip/**" || rc=$?
# markdownlint-cli2's negated globs apply to named files too, so the changed
# wip files have a run of their own.
while IFS= read -r f; do
  if [ -n "$f" ] && [ -f "$f" ]; then
    set -- "$@" "$f"
  fi
done <<EOF
$changed
EOF
if [ "$#" -gt 0 ]; then
  mdlint "$@" || rc=$?
else
  echo "lint-md: the checkout changes no markdown under wip/"
fi
exit "$rc"
