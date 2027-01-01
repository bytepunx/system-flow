package guard

import (
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
)

// I-0499: the assistant was refused git fetch and every command that moves a
// clone to another branch or commit, so the operator brought a stale clone up
// to date in a shell before it could commit a fix there. S-0981: with
// commit_repos on, or allowed for the message, it fetches, switches to the
// branch, and fast-forwards it, in each form ADR-0388 lets through; with it
// off, each is refused, naming the setting.
func TestTheAssistantBringsAStaleCloneUpToDate(t *testing.T) {
	setting := manifest.AssistantPermissionKey(manifest.PermitCommitRepos)
	for _, line := range []string{
		// the issue's own steps
		"git -C /srv/other fetch origin",
		"git -C /srv/other switch main",
		"git -C /srv/other merge --ff-only origin/main",
		"git -C /srv/other fetch origin && git -C /srv/other switch main && git -C /srv/other merge --ff-only origin/main 2>&1 | tail -5",
		// the other forms
		"git -C /srv/other fetch --all",
		"git -C /srv/other fetch origin main v1.2.0 --no-tags --progress",
		"git -C /srv/other fetch --dry-run --verbose --quiet --tags https://example.com/x.git main",
		"git -C /srv/other fetch /srv/demo main",
		"git -C /srv/other ls-remote origin",
		"git -C /srv/other ls-remote --heads --tags --refs --symref --quiet --branches https://example.com/x.git main",
		"git -C /srv/other switch --detach v1.2.0",
		"git -C /srv/other switch -c fix origin/main",
		"git -C /srv/other switch --create=fix --no-track --quiet",
		"git -C /srv/other switch --track --guess --progress feature",
		"git -C /srv/other checkout -b fix",
		"git -C /srv/other checkout -b fix origin/main --track",
		"git -C /srv/other checkout --detach origin/main",
		"git -C /srv/other merge --ff-only --stat --quiet origin/main",
		"git -C /srv/other pull --ff-only",
		"git -C /srv/other pull --ff-only --no-tags origin main",
	} {
		if v := assistantRuns(assisting(manifest.Permissions{CommitRepos: true}), line); v.Outcome != Allow {
			t.Errorf("%s with commit_repos on: %s", line, v.Reason)
		}
		if v := assistantRuns(assisting(manifest.Permissions{}, manifest.PermitCommitRepos), line); v.Outcome != Allow {
			t.Errorf("%s with commit_repos allowed for the message: %s", line, v.Reason)
		}
		if v := assistantRuns(assisting(manifest.Permissions{}), line); v.Outcome != Deny || v.Needs != setting {
			t.Errorf("%s with commit_repos off: %+v", line, v)
		}
		// publish_repos, which pushes, moves no clone
		if v := assistantRuns(assisting(manifest.Permissions{PublishRepos: true}), line); v.Outcome != Deny || v.Needs != setting {
			t.Errorf("%s with publish_repos alone: %+v", line, v)
		}
	}
}

// S-0981: whatever its permissions, the assistant is refused every fetch or
// pull that forces or prunes or names a program, every switch or checkout
// that throws away or merges local changes, resets a branch, makes an orphan,
// or checks out paths, and every merge or pull that is not a fast-forward, in
// any abbreviation or cluster git takes, in this project and outside it,
// through a wrapper or a shell's -c too; the refusal says which and asks for
// no permission, since none allows it.
func TestTheAssistantNeverForcesPrunesOrDiscardsInAClone(t *testing.T) {
	on, off := assisting(manifest.Permissions{CommitRepos: true}), assisting(manifest.Permissions{})
	for rest, want := range map[string]string{
		"fetch --force origin":                     forcesFetch,
		"fetch --forc origin":                      forcesFetch,
		"fetch -f origin":                          forcesFetch,
		"fetch -qf origin":                         forcesFetch,
		"fetch -fq origin":                         forcesFetch,
		"fetch origin +main":                       forcesFetch,
		"fetch origin '+main:refs/remotes/o/main'": forcesFetch,
		"fetch origin -- +main":                    forcesFetch,
		"fetch --prune origin":                     prunesRefs,
		"fetch --prun origin":                      prunesRefs,
		"fetch -p origin":                          prunesRefs,
		"fetch -qp origin":                         prunesRefs,
		"fetch --all --prune":                      prunesRefs,
		"fetch --prune-tags origin":                prunesRefs,
		"fetch -P origin":                          prunesRefs,
		"fetch --upload-pack=/tmp/x origin":        runsProgram,
		"fetch --upload-pack /tmp/x origin":        runsProgram,
		"fetch --upl=/tmp/x origin":                runsProgram,
		"ls-remote --upload-pack=/tmp/x origin":    runsProgram,
		"ls-remote --exec=/tmp/x origin":           runsProgram,
		"switch --force main":                      discardsChanges,
		"switch -f main":                           discardsChanges,
		"switch -qf main":                          discardsChanges,
		"switch --discard-changes main":            discardsChanges,
		"switch --disc main":                       discardsChanges,
		"switch --merge main":                      mergesChanges,
		"switch -m main":                           mergesChanges,
		"switch --conflict=diff3 main":             mergesChanges,
		"switch -C fix":                            resetsBranch,
		"switch -qC fix":                           resetsBranch,
		"switch --force-create fix":                resetsBranch,
		"switch --orphan x":                        makesOrphan,
		"switch -c fix --":                         checksOutPaths,
		"checkout -f main":                         discardsChanges,
		"checkout --force main":                    discardsChanges,
		"checkout -qf -b fix":                      discardsChanges,
		"checkout -m main":                         mergesChanges,
		"checkout --merge main":                    mergesChanges,
		"checkout -B fix":                          resetsBranch,
		"checkout -qB fix":                         resetsBranch,
		"checkout --orphan x":                      makesOrphan,
		"checkout -- lib/a.js":                     checksOutPaths,
		"checkout main -- lib/a.js":                checksOutPaths,
		"checkout -b fix -- lib/a.js":              checksOutPaths,
		"checkout --patch":                         checksOutPaths,
		"checkout -p main":                         checksOutPaths,
		"checkout --ours lib/a.js":                 checksOutPaths,
		"checkout --theirs lib/a.js":               checksOutPaths,
		"checkout --pathspec-from-file=x":          checksOutPaths,
		"merge --no-ff origin/main":                notFastForward,
		"merge --ff origin/main":                   notFastForward,
		"merge --ff-only --no-ff origin/main":      notFastForward,
		"merge --squash origin/main":               notFastForward,
		"merge --sq origin/main":                   notFastForward,
		"merge -s ours origin/main":                notFastForward,
		"merge -qs ours origin/main":               notFastForward,
		"merge --strategy=ours origin/main":        notFastForward,
		"merge -X theirs origin/main":              notFastForward,
		"merge --abort":                            abortsMerge,
		"merge --quit":                             quitsMerge,
		"merge --continue":                         continuesMerge,
		"pull --rebase":                            rebasesCommits,
		"pull --ff-only --rebase":                  rebasesCommits,
		"pull --reb origin main":                   rebasesCommits,
		"pull -r":                                  rebasesCommits,
		"pull -qr":                                 rebasesCommits,
		"pull --force":                             forcesFetch,
		"pull -f --ff-only":                        forcesFetch,
		"pull --ff-only origin +main":              forcesFetch,
		"pull --prune --ff-only":                   prunesRefs,
		"pull --no-ff":                             notFastForward,
		"pull --squash":                            notFastForward,
		"pull -s ours":                             notFastForward,
		"pull --upload-pack=/tmp/x":                runsProgram,
	} {
		for _, line := range []string{"git -C /srv/other " + rest, "git " + rest, "git -C /srv/demo " + rest, "cd /srv/other && git " + rest, "sudo git -C /srv/other " + rest, "bash -c \"git -C /srv/other " + rest + "\""} {
			for name, g := range map[string]Guard{"on": on, "off": off} {
				if v := assistantRuns(g, line); v.Outcome != Deny || v.Needs != "" || !strings.Contains(v.Reason, want) || !strings.Contains(v.Reason, "no setting allows the assistant that") {
					t.Errorf("%s with commit_repos %s: %+v, want %q", line, name, v, want)
				}
			}
		}
	}
	// a flag's value is no flag, an allowed flag that begins as one is not
	// it, and git's own -C is not switch's
	for _, line := range []string{"git -C /srv/other switch -cf", "git -C /srv/other switch -c -f", "git -C /srv/other checkout -bf", "git -C /srv/other merge --ff-only origin/main",
		"git -C /srv/other merge --ff-only --stat --quiet origin/main", "git -C /srv/other fetch --progress origin", "git -C /srv/other switch main"} {
		if v := assistantRuns(on, line); strings.Contains(v.Reason, "no setting allows") {
			t.Errorf("%s: %+v", line, v)
		}
	}
}

// S-0981: the assistant fetches, switches, checks out, merges, and pulls in
// none of this project's main checkout, a folder of it, or a story's
// worktree, wherever it stands, with commit_repos on or off; flai moves them.
func TestTheAssistantNeverMovesThisProjectsCheckouts(t *testing.T) {
	on, off := assisting(manifest.Permissions{CommitRepos: true}), assisting(manifest.Permissions{})
	for _, folder := range []string{"/srv/demo", "/srv/demo/", "/srv/demo/flai", "/srv/demo/.flai-cache/worktrees/S-0007", "/srv/other/../demo", "/srv/wt", "/srv/module"} {
		for rest, want := range map[string]string{"fetch origin": "it fetches", "ls-remote origin": "it lists a remote's refs", "switch main": "it switches branch", "checkout -b fix": "it checks out a branch",
			"checkout main": "it checks out a branch", "merge --ff-only origin/main": "it merges", "merge origin/main": "it merges", "pull --ff-only": "it pulls"} {
			for _, g := range []Guard{on, off} {
				if v := assistantRuns(g, "git -C "+folder+" "+rest); v.Outcome != Deny || v.Needs != "" || !strings.Contains(v.Reason, want+" in this project's main checkout or a story's worktree, and "+movesHere+", whatever the settings") {
					t.Errorf("%s in %s: %+v", rest, folder, v)
				}
			}
		}
	}
	setting := manifest.AssistantPermissionKey(manifest.PermitCommitRepos)
	for _, line := range []string{"git fetch origin", "git switch main", "git checkout -b fix", "git merge --ff-only origin/main", "git pull --ff-only", "cd .flai-cache/worktrees/S-0007 && git pull --ff-only"} {
		if v := assistantRuns(on, line); v.Outcome != Deny || v.Needs != "" || !strings.Contains(v.Reason, "with no -C runs in this project, and "+movesHere) {
			t.Errorf("%s: %+v", line, v)
		}
		if v := assistantRuns(off, line); v.Outcome != Deny || v.Needs != setting || !strings.Contains(v.Reason, "with no -C runs in this project") {
			t.Errorf("%s while commit_repos is off: %+v", line, v)
		}
	}
}

// S-0981: a fetch, an ls-remote, a switch, a checkout, a merge, or a pull the
// guard cannot read whole, or in a form ADR-0388 does not list, is refused
// while commit_repos is on, saying the form that passes; and git's other
// writes that move a clone are refused as before.
func TestTheAssistantsUpdatesAreReadWhole(t *testing.T) {
	on := assisting(manifest.Permissions{CommitRepos: true})
	const which = "cannot tell which repository this is for"
	for line, want := range map[string]string{
		"git -C /srv/other checkout main":                        "git checkout main checks out a file of that name when no branch has it, which throws away the file's changes; write it as git -C <folder> switch main",
		"git -C /srv/other checkout":                             "it makes no branch and does not detach",
		"git -C /srv/other checkout --track origin/fix":          "write it as git -C <folder> switch origin/fix",
		"git -C /srv/other checkout -b fix --detach main":        "it both makes a branch and detaches",
		"git -C /srv/other checkout --detach":                    "it does not name a new branch and where it starts, or the commit it detaches at",
		"git -C /srv/other checkout -b fix main lib/a.js":        "it does not name a new branch and where it starts",
		"git -C /srv/other merge origin/main":                    "it does not give --ff-only",
		"git -C /srv/other merge --ff-only":                      "it does not name one commit",
		"git -C /srv/other merge --ff-only a b":                  "it does not name one commit",
		"git -C /srv/other merge --ff-only -m x origin/main":     "it may not give -m",
		"git -C /srv/other pull":                                 "it does not give --ff-only",
		"git -C /srv/other pull origin main":                     "it does not give --ff-only",
		"git -C /srv/other pull --ff-only origin main x":         "it names more than a remote and a branch",
		"git -C /srv/other pull --ff-only origin main:main":      "main:main names where it fetches to",
		"git -C /srv/other pull --ff-only 'ext::sh -c x'":        "cannot tell what git reaches ext::sh -c x with",
		"git -C /srv/other fetch":                                "it names no remote",
		"git -C /srv/other fetch --all origin":                   "it fetches --all and names a remote too",
		"git -C /srv/other fetch origin main:main":               "main:main names where it fetches to",
		"git -C /srv/other fetch 'ext::sh -c x'":                 "cannot tell what git reaches ext::sh -c x with",
		"git -C /srv/other fetch ~/other main":                   "cannot tell what git reaches ~/other with",
		"git -C /srv/other fetch -- --upload-pack=/tmp/x":        "cannot tell what git reaches --upload-pack=/tmp/x with",
		"git -C /srv/other fetch origin 'refs/heads/*'":          "the shell may make another word of refs/heads/*",
		"git -C /srv/other fetch -q origin":                      "it may not give -q",
		"git -C /srv/other fetch --recurse-submodules origin":    "it may not give --recurse-submodules",
		"git -C /srv/other ls-remote":                            "it names no remote",
		"git -C /srv/other ls-remote 'ext::sh -c x'":             "cannot tell what git reaches ext::sh -c x with",
		"git -C /srv/other switch":                               "it does not name one branch",
		"git -C /srv/other switch a b":                           "it does not name one branch",
		"git -C /srv/other switch -c a b c":                      "it does not name one branch",
		"git -C /srv/other switch --detach":                      "it does not name one branch",
		"git -C /srv/other switch -c a --detach b":               "it both makes a branch and detaches",
		"git -C /srv/other switch --recurse-submodules main":     "it may not give --recurse-submodules",
		"git -C /srv/other switch $B":                            "the shell may make another word of $B",
		"git -C /srv/other switch -c":                            "the guard cannot read the value of -c",
		"GIT_DIR=/srv/demo/.git git -C /srv/other fetch origin":  which,
		"export HOME=/tmp/h && git -C /srv/other pull --ff-only": which,
		"bash -c 'git -C /srv/other switch main'":                which,
		"git -C /srv/other -c core.x=y fetch origin":             which,
		"git -C /srv/other fetch origin $(echo main)":            which,
		"cd /srv/other && git fetch origin":                      "write it as git -C <folder> fetch <remote>",
		"cd /srv/other && git checkout -b fix":                   "write it as git -C <folder> checkout -b <new>",
		"git -C ../other fetch origin":                           "give the folder's full path",
		"git -C /srv/plain switch main":                          "git finds no repository at /srv/plain",
		"git -C /srv/other reset --hard origin/main":             "it runs only git's reads",
		"git -C /srv/other rebase origin/main":                   "it runs only git's reads",
		"git -C /srv/other restore lib/a.js":                     "it runs only git's reads",
		"git -C /srv/other branch -f main origin/main":           "it runs only git's reads",
		// S-1131: another program runs the same words, with more from its input
		"git -C /srv/other fetch origin; echo --prune | xargs git -C /srv/other fetch origin": which,
	} {
		if v := assistantRuns(on, line); v.Outcome != Deny || v.Needs != "" || !strings.Contains(v.Reason, want) {
			t.Errorf("%s: %+v, want %q", line, v, want)
		}
	}
}

// S-0981: no other session flai serve starts under a role, and no sub-agent,
// the assistant's own among them, fetches, switches, or merges by the
// assistant's permission.
func TestNoOtherSessionUpdatesAClone(t *testing.T) {
	on := assisting(manifest.Permissions{CommitRepos: true}, manifest.PermitCommitRepos)
	for _, line := range []string{"git -C /srv/other fetch origin", "git -C /srv/other switch main", "git -C /srv/other checkout -b fix", "git -C /srv/other merge --ff-only origin/main", "git -C /srv/other pull --ff-only"} {
		if v := Decide(on, Call{Role: RoleAssist, Subagent: true, Agent: "general-purpose", Kind: Shell, Command: line}); v.Outcome != Deny {
			t.Errorf("the assistant's sub-agent: %s passes", line)
		}
		for _, role := range []string{RolePlan, RoleOrchestrate, RoleAnalyze, RoleCurate} {
			other := on
			other.Role = role
			if v := Decide(other, Call{Role: role, Kind: Shell, Command: line}); v.Outcome != Deny {
				t.Errorf("%s: %s passes", role, line)
			}
		}
	}
}
