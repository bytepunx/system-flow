#!/usr/bin/env sh
# Install the development tools this repo needs (golangci-lint, GoReleaser, ShellCheck, markdownlint-cli2) into the main checkout's bin/ (git-ignored),
# which env.sh puts on PATH in every story worktree too, and pnpm into .flai-cache/pnpm. Does not touch ~/go/bin.
set -eu
. "$(dirname "$0")/env.sh"
GOLANGCI_LINT_VERSION="${GOLANGCI_LINT_VERSION:-v2.5.0}"
GORELEASER_VERSION="${GORELEASER_VERSION:-v2.18.1}"  # pinned; needs Go 1.27, which the go toolchain fetches automatically
BIN="$CACHE_ROOT/bin"
mkdir -p "$BIN"
echo "installing golangci-lint $GOLANGCI_LINT_VERSION and goreleaser $GORELEASER_VERSION into $BIN"
GOBIN="$BIN" go install "github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$GOLANGCI_LINT_VERSION"
GOBIN="$BIN" go install "github.com/goreleaser/goreleaser/v2@$GORELEASER_VERSION"
# ShellCheck from its GitHub release. The release publishes no checksums, so the
# sha256 of each supported asset is pinned here; another version needs SHELLCHECK_SHA256.
SHELLCHECK_VERSION="${SHELLCHECK_VERSION:-v0.10.0}"
if "$BIN/shellcheck" --version 2>/dev/null | grep -qx "version: ${SHELLCHECK_VERSION#v}"; then
  echo "shellcheck $SHELLCHECK_VERSION already in $BIN"
else
  case "$(uname -s)" in
    Linux) sc_os=linux ;;
    Darwin) sc_os=darwin ;;
    *) echo "install-tools: no ShellCheck release for $(uname -s); install shellcheck $SHELLCHECK_VERSION into $BIN by hand" >&2; exit 1 ;;
  esac
  case "$(uname -m)" in
    x86_64 | amd64) sc_arch=x86_64 ;;
    aarch64 | arm64) sc_arch=aarch64 ;;
    *) echo "install-tools: no ShellCheck release for $(uname -m); install shellcheck $SHELLCHECK_VERSION into $BIN by hand" >&2; exit 1 ;;
  esac
  sc_asset="shellcheck-$SHELLCHECK_VERSION.$sc_os.$sc_arch.tar.xz"
  case "$sc_asset" in
    shellcheck-v0.10.0.linux.x86_64.tar.xz) sc_pinned=6c881ab0698e4e6ea235245f22832860544f17ba386442fe7e9d629f8cbedf87 ;;
    shellcheck-v0.10.0.linux.aarch64.tar.xz) sc_pinned=324a7e89de8fa2aed0d0c28f3dab59cf84c6d74264022c00c22af665ed1a09bb ;;
    shellcheck-v0.10.0.darwin.x86_64.tar.xz) sc_pinned=ef27684f23279d112d8ad84e0823642e43f838993bbb8c0963db9b58a90464c2 ;;
    shellcheck-v0.10.0.darwin.aarch64.tar.xz) sc_pinned=bbd2f14826328eee7679da7221f2bc3afb011f6a928b848c80c321f6046ddf81 ;;
    *) sc_pinned="" ;;
  esac
  sc_sha256="${SHELLCHECK_SHA256:-$sc_pinned}"
  if [ -z "$sc_sha256" ]; then
    echo "install-tools: no pinned sha256 for $sc_asset; set SHELLCHECK_SHA256 to its sha256" >&2
    exit 1
  fi
  echo "installing shellcheck $SHELLCHECK_VERSION into $BIN"
  sc_tmp="$(mktemp -d)"
  trap 'rm -rf "$sc_tmp"' EXIT
  curl -fsSL -o "$sc_tmp/$sc_asset" "https://github.com/koalaman/shellcheck/releases/download/$SHELLCHECK_VERSION/$sc_asset"
  if command -v sha256sum >/dev/null 2>&1; then
    sc_got="$(sha256sum "$sc_tmp/$sc_asset")"
  else
    sc_got="$(shasum -a 256 "$sc_tmp/$sc_asset")"
  fi
  sc_got="${sc_got%% *}"
  if [ "$sc_got" != "$sc_sha256" ]; then
    echo "install-tools: $sc_asset has sha256 $sc_got, want $sc_sha256; not installed" >&2
    exit 1
  fi
  tar -xJf "$sc_tmp/$sc_asset" -C "$sc_tmp"
  install -m 0755 "$sc_tmp/shellcheck-$SHELLCHECK_VERSION/shellcheck" "$BIN/shellcheck"
  rm -rf "$sc_tmp"
  trap - EXIT
fi
# markdownlint-cli2 and pnpm, each only through npm ci from its committed
# lockfile, scripts/tools/<tool>/package-lock.json: npm ci refuses a package
# whose hash differs from the lockfile's, as the ShellCheck pin above does for
# its archive (S-0905, I-0394). Each version's one home is the package.json
# beside that lockfile.
# npm_tool_pin prints the exact version of package $2 that
# scripts/tools/$1/package.json names, and fails when the environment variable
# named $3, whose value is $4, asks for another.
npm_tool_pin() {
  pin="$(sed -n "s/^[[:space:]]*\"$2\":[[:space:]]*\"\([0-9][^\"]*\)\".*/\1/p" "$ROOT/scripts/tools/$1/package.json")"
  if [ -z "$pin" ]; then
    echo "install-tools: scripts/tools/$1/package.json names no exact version of $2" >&2
    exit 1
  fi
  if [ -n "$4" ] && [ "$4" != "$pin" ]; then
    echo "install-tools: $3 is $4, but scripts/tools/$1/package.json pins $2 $pin; unset $3, or change the pin there and regenerate its lockfile with npm install --package-lock-only" >&2
    exit 1
  fi
  printf '%s\n' "$pin"
}
# npm_tool_current says whether prefix $2 holds what scripts/tools/$1 pins: the
# same lockfile, and package $3 installed at version $4.
npm_tool_current() {
  cmp -s "$ROOT/scripts/tools/$1/package-lock.json" "$2/package-lock.json" &&
    grep -qs "\"version\": *\"$4\"" "$2/node_modules/$3/package.json"
}
# npm_tool_ci installs scripts/tools/$1 into prefix $2 with npm ci, over the
# package.json and lockfile an earlier npm install left there.
npm_tool_ci() {
  mkdir -p "$2"
  cp "$ROOT/scripts/tools/$1/package.json" "$ROOT/scripts/tools/$1/package-lock.json" "$2/"
  npm ci --prefix "$2" --no-audit --no-fund --loglevel=error
}
# markdownlint-cli2, linked from bin/, so lint-md.sh runs it from PATH (S-0609).
MDLINT_VERSION="$(npm_tool_pin markdownlint markdownlint-cli2 MDLINT_VERSION "${MDLINT_VERSION:-}")"
MDLINT_PREFIX="$CACHE_ROOT/.flai-cache/markdownlint"
if npm_tool_current markdownlint "$MDLINT_PREFIX" markdownlint-cli2 "$MDLINT_VERSION" && [ -L "$BIN/markdownlint-cli2" ]; then
  echo "markdownlint-cli2 $MDLINT_VERSION already in $BIN"
else
  echo "installing markdownlint-cli2 $MDLINT_VERSION into $MDLINT_PREFIX from scripts/tools/markdownlint/package-lock.json, linked from $BIN"
  npm_tool_ci markdownlint "$MDLINT_PREFIX"
  ln -sf "$MDLINT_PREFIX/node_modules/.bin/markdownlint-cli2" "$BIN/markdownlint-cli2"
fi
# pnpm, which env.sh puts on PATH from its prefix.
PNPM_VERSION="$(npm_tool_pin pnpm pnpm PNPM_VERSION "${PNPM_VERSION:-}")"
PNPM_PREFIX="$CACHE_ROOT/.flai-cache/pnpm"
if npm_tool_current pnpm "$PNPM_PREFIX" pnpm "$PNPM_VERSION"; then
  echo "pnpm $PNPM_VERSION already in $PNPM_PREFIX"
else
  echo "installing pnpm $PNPM_VERSION into $PNPM_PREFIX from scripts/tools/pnpm/package-lock.json"
  npm_tool_ci pnpm "$PNPM_PREFIX"
fi
"$PNPM_PREFIX/node_modules/.bin/pnpm" --version
"$BIN/golangci-lint" version
"$BIN/goreleaser" --version | head -1
"$BIN/shellcheck" --version | sed -n 's/^version: /shellcheck /p'
"$BIN/markdownlint-cli2" --help | head -1
