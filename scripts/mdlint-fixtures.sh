#!/usr/bin/env sh
# Regenerate flai/internal/mdlint/testdata/cases/expected.txt: the rule and
# line markdownlint-cli2, the pinned one lint-md.sh runs, reports for each
# finding in mdlint's fixtures. flai's own lint is tested against it.
# lint-md.sh --bin finds that markdownlint-cli2, or installs it from
# scripts/tools/markdownlint's lockfile, and prints its path. The fixtures
# have findings, so markdownlint-cli2 exits 1 on them: the pipe leaves its
# status out on purpose.
set -eu
. "$(dirname "$0")/env.sh"
mdlint="$("$ROOT/scripts/lint-md.sh" --bin)"
cd "$ROOT/flai/internal/mdlint/testdata/cases"
"$mdlint" "*.md" 2>&1 \
  | sed -n 's/^\([^ :]*\.md\):\([0-9]*\)[: ].* \(MD[0-9]*\)\/.*/\1:\2 \3/p' \
  | sort -t: -k1,1 -k2,2n > expected.txt
echo "mdlint-fixtures: $(wc -l < expected.txt | tr -d ' ') findings in expected.txt"
