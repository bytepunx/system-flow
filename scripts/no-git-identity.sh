#!/usr/bin/env sh
# Run a command with none of the host's git identity, as a CI runner has none:
# git reads no system configuration, takes no-git-identity.gitconfig beside
# this script as its global one in place of ~/.gitconfig and
# ~/.config/git/config, takes no identity from the environment, and does not
# work one out from the user's account and the host's name (user.useConfigOnly,
# as NoIdentity in flai/internal/gittest sets it). So a test that commits in a
# repository with no identity of its own fails on the host as it does in CI
# (I-0558). integration.sh, test.sh, and the go-test tier in system-flow.yaml
# run go test through it.
#
# GIT_CONFIG_COUNT and its GIT_CONFIG_KEY_n and GIT_CONFIG_VALUE_n are left as
# they are: the container harness gives git safe.directory for the main
# checkout through them, and go's builds in a story worktree stop with exit
# status 128 without it (I-0255).
set -eu
[ "$#" -gt 0 ] || { echo "no-git-identity: give the command to run, such as scripts/no-git-identity.sh go test ./..." >&2; exit 2; }
here="$(cd "$(dirname "$0")" && pwd)"
GIT_CONFIG_GLOBAL="$here/no-git-identity.gitconfig"
GIT_CONFIG_SYSTEM=/dev/null
export GIT_CONFIG_GLOBAL GIT_CONFIG_SYSTEM
unset GIT_AUTHOR_NAME GIT_AUTHOR_EMAIL GIT_COMMITTER_NAME GIT_COMMITTER_EMAIL EMAIL
exec "$@"
