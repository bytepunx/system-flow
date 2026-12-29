#!/usr/bin/env sh
# Checks no-git-identity.sh, offline, in scratch repositories (I-0558): with an
# identity in a scratch HOME's .gitconfig and its .config/git/config and in the
# identity variables, a commit outside the script succeeds, and under it a
# commit in a repository that sets no identity fails, as on a CI runner, while
# one in a repository that sets its own succeeds with that identity. A setting
# given through GIT_CONFIG_COUNT still reaches git, as the container harness's
# safe.directory must (I-0255), and the command's arguments and exit status
# pass through. Skips when git is absent.
set -eu
script="$(cd "$(dirname "$0")" && pwd)/no-git-identity.sh"

command -v git >/dev/null 2>&1 || { echo "no-git-identity-test: skipped, git is not on PATH"; exit 0; }

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

fail() {
  echo "no-git-identity-test: $1 (I-0558)"
  exit 1
}

# The host's identity, as a developer's machine has it: in HOME's .gitconfig,
# in the XDG configuration, and in the environment. A GIT_CONFIG_GLOBAL or
# GIT_CONFIG_SYSTEM already set, as under no-git-identity.sh itself, would hide
# the scratch HOME, so neither is inherited.
HOME="$tmp/home"
XDG_CONFIG_HOME="$HOME/.config"
mkdir -p "$XDG_CONFIG_HOME/git"
printf '[user]\n\tname = Host User\n\temail = host@example.invalid\n' >"$HOME/.gitconfig"
printf '[user]\n\tname = Host User\n\temail = host@example.invalid\n' >"$XDG_CONFIG_HOME/git/config"
GIT_AUTHOR_NAME="Env Author"
GIT_AUTHOR_EMAIL="author@example.invalid"
GIT_COMMITTER_NAME="Env Committer"
GIT_COMMITTER_EMAIL="committer@example.invalid"
EMAIL="env@example.invalid"
export HOME XDG_CONFIG_HOME GIT_AUTHOR_NAME GIT_AUTHOR_EMAIL GIT_COMMITTER_NAME GIT_COMMITTER_EMAIL EMAIL
unset GIT_CONFIG_GLOBAL GIT_CONFIG_SYSTEM GIT_CONFIG_NOSYSTEM GIT_CONFIG_COUNT

none="$tmp/none"
own="$tmp/own"
git init -q "$none"
git init -q "$own"
git -C "$own" config user.name "Repo User"
git -C "$own" config user.email "repo@example.invalid"

# Without the script the host's identity commits, from the environment and from
# HOME alone, so the failure below is the script's doing.
git -C "$none" commit -q --allow-empty -m "env identity" ||
  fail "a commit outside the script failed with the identity in the environment; the scratch setup is wrong"
(
  unset GIT_AUTHOR_NAME GIT_AUTHOR_EMAIL GIT_COMMITTER_NAME GIT_COMMITTER_EMAIL EMAIL
  git -C "$none" commit -q --allow-empty -m "home identity"
) || fail "a commit outside the script failed with the identity in HOME; the scratch setup is wrong"

if out="$("$script" git -C "$none" commit --allow-empty -m "no identity" 2>&1)"; then
  fail "a commit under no-git-identity.sh in a repository that sets no identity succeeded, as $(git -C "$none" log -1 --format='%an <%ae>, committed by %cn <%ce>')"
fi
case "$out" in
  *"Please tell me who you are"*) ;;
  *) fail "a commit under no-git-identity.sh in a repository that sets no identity failed, but not for want of one: $out" ;;
esac

"$script" git -C "$own" commit -q --allow-empty -m "own identity" ||
  fail "a commit under no-git-identity.sh in a repository that sets its own identity failed"
got="$(git -C "$own" log -1 --format='%an <%ae> %cn <%ce>')"
[ "$got" = "Repo User <repo@example.invalid> Repo User <repo@example.invalid>" ] ||
  fail "a commit under no-git-identity.sh in a repository with its own identity was made as $got, not as the repository's Repo User <repo@example.invalid>"

got="$(GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=safe.directory GIT_CONFIG_VALUE_0="$own" "$script" git config --get safe.directory)" ||
  fail "safe.directory given through GIT_CONFIG_COUNT did not reach git under no-git-identity.sh"
[ "$got" = "$own" ] ||
  fail "safe.directory given through GIT_CONFIG_COUNT reached git under no-git-identity.sh as $got, not $own"

got="$("$script" sh -c 'printf "[%s]" "$@"' sh "a b" "" '*' "\$HOME")"
# shellcheck disable=SC2016 # the literal $HOME is the argument the command was given
want='[a b][][*][$HOME]'
[ "$got" = "$want" ] || fail "no-git-identity.sh gave the command the arguments $got, not $want"

status=0
"$script" sh -c 'exit 7' || status=$?
[ "$status" -eq 7 ] || fail "no-git-identity.sh exited $status when its command exited 7"

status=0
"$script" >/dev/null 2>&1 || status=$?
[ "$status" -eq 2 ] || fail "no-git-identity.sh with no command exited $status, not 2"

echo "no-git-identity-test: passed"
