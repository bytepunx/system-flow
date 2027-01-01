package guard

import (
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
)

// S-0976: whatever its permissions, the assistant is refused every commit
// that amends or skips a hook and every tag moved or deleted, in any form git
// takes, in this project and outside it, through a wrapper or a script of its
// own line too; the refusal says which and asks for no permission, since none
// allows it.
func TestTheAssistantNeverAmendsSkipsAHookOrMovesATag(t *testing.T) {
	on, off := assisting(manifest.Permissions{CommitRepos: true}), assisting(manifest.Permissions{})
	const amends, skips, moves, deletes = "rewrites the last commit", "skips the repository's hooks", "moves a tag", "deletes a tag"
	for rest, want := range map[string]string{
		"commit --amend -m x":                    amends,
		"commit --am -m x":                       amends,
		"commit --amen --no-edit":                amends,
		"commit -m x --amend":                    amends,
		"commit -am x lib/a.js --amend":          amends,
		"commit --author 'A <a@x>' --amend":      amends,
		"commit --no-verify -m x":                skips,
		"commit --no-v -m x":                     skips,
		"commit -m x --no-verif":                 skips,
		"commit -n -m x":                         skips,
		"commit -nm x":                           skips,
		"commit -anm x":                          skips,
		"commit -m x -qn":                        skips,
		"-c core.hooksPath=/dev/null commit":     skips,
		"-c CORE.HOOKSPATH= commit -m x":         skips,
		"-ccore.hooksPath=/tmp commit -m x":      skips,
		"--config-env=core.hooksPath=X commit":   skips,
		"--config-env core.hooksPath=X commit":   skips,
		"-c 'core.hooksPath=/tmp/x y' tag v1":    skips,
		"tag -f v1":                              moves,
		"tag --force v1 HEAD":                    moves,
		"tag --forc v1":                          moves,
		"tag v1 HEAD --force":                    moves,
		"tag -af -m x v1":                        moves,
		"tag -fam x v1":                          moves,
		"tag -d v1":                              deletes,
		"tag --delete v1":                        deletes,
		"tag --del v1":                           deletes,
		"tag v1 -d":                              deletes,
		"-c user.name=x -C /srv/other tag -d v1": deletes,
	} {
		for _, line := range []string{"git -C /srv/other " + rest, "git " + rest, "git -C /srv/demo " + rest, "cd /srv/other && git " + rest, "sudo git -C /srv/other " + rest, "bash -c \"git -C /srv/other " + rest + "\""} {
			for name, g := range map[string]Guard{"on": on, "off": off} {
				if v := assistantRuns(g, line); v.Outcome != Deny || v.Needs != "" || !strings.Contains(v.Reason, want) || !strings.Contains(v.Reason, "no setting allows the assistant that") {
					t.Errorf("%s with commit_repos %s: %+v, want %q", line, name, v, want)
				}
			}
		}
	}
	// a flag's value is no flag, nor is a path after --
	for _, line := range []string{"git -C /srv/other commit -mn", "git -C /srv/other commit -m --amend", "git -C /srv/other commit -m x -- --amend", "git -C /srv/other tag -a -m -d v1"} {
		if v := assistantRuns(on, line); strings.Contains(v.Reason, "no setting allows") {
			t.Errorf("%s: %+v", line, v)
		}
	}
	for _, line := range []string{"git -C /srv/other $(echo commit) --amend", "c=$X; git -C /srv/other $c --amend", "git -c alias.X='commit --amend' X", "git -C /srv/other -c alias.X=commit X -n"} {
		if v := assistantRuns(on, line); v.Outcome != Deny || !strings.Contains(v.Reason, "the guard cannot tell what git does") {
			t.Errorf("%s: %+v", line, v)
		}
	}
}

// S-0976: the assistant stages, commits, and tags nothing in this project's
// main checkout, a folder of it, or a story's worktree, wherever it stands,
// with commit_repos on or off.
func TestTheAssistantNeverCommitsInThisProject(t *testing.T) {
	on, off := assisting(manifest.Permissions{CommitRepos: true}), assisting(manifest.Permissions{})
	for _, folder := range []string{"/srv/demo", "/srv/demo/", "/srv/demo/flai", "/srv/demo/.flai-cache/worktrees/S-0007", "/srv/other/../demo", "/srv/wt", "/srv/module"} {
		for rest, want := range map[string]string{"add -A": "it stages changes", "commit -m x": "it commits", "commit": "it commits", "tag v1": "it makes a tag"} {
			for _, g := range []Guard{on, off} {
				if v := assistantRuns(g, "git -C "+folder+" "+rest); v.Outcome != Deny || v.Needs != "" || !strings.Contains(v.Reason, want+" in this project's main checkout or a story's worktree, and "+commitsHere+", whatever the settings") {
					t.Errorf("%s in %s: %+v", rest, folder, v)
				}
			}
		}
	}
	setting := manifest.AssistantPermissionKey(manifest.PermitCommitRepos)
	for _, line := range []string{"git add -A", "git commit -m x", "git tag v1", "cd .flai-cache/worktrees/S-0007 && git commit -am x"} {
		if v := assistantRuns(on, line); v.Outcome != Deny || v.Needs != "" || !strings.Contains(v.Reason, "with no -C runs in this project, and "+commitsHere) {
			t.Errorf("%s: %+v", line, v)
		}
		if v := assistantRuns(off, line); v.Outcome != Deny || v.Needs != setting || !strings.Contains(v.Reason, "with no -C runs in this project") {
			t.Errorf("%s while commit_repos is off: %+v", line, v)
		}
	}
}

// S-0976: an add, a commit, or a tag the guard cannot read whole is refused
// while commit_repos is on, saying the form that passes, and so is every
// other git command that writes.
func TestTheAssistantsCommitsAreReadWhole(t *testing.T) {
	on := assisting(manifest.Permissions{CommitRepos: true})
	const which, editor, message = "cannot tell which repository this is for", "git opens an editor", "cannot read the message"
	for line, want := range map[string]string{
		"cd /srv/other && git commit -m x":                           "write it as git -C <folder> commit -m <message>",
		"cd /srv/other && git add -A":                                "write it as git -C <folder> add <path>",
		"cd /srv/other && git tag v1":                                "write it as git -C <folder> tag <name>",
		"git -C ../other commit -m x":                                "give the folder's full path",
		"git -C $X commit -m x":                                      "give the folder's full path",
		"git -C /srv/plain commit -m x":                              "git finds no repository at /srv/plain",
		"git -C /srv/other -C /srv/demo commit -m x":                 which,
		"git -C /srv/other -c user.name=x commit -m x":               which,
		"git --git-dir=/srv/demo/.git commit -m x":                   which,
		"bash -c 'git -C /srv/other commit -m x'":                    which,
		"echo x | xargs git -C /srv/other commit -m":                 which,
		"A=1 git -C /srv/other commit -m x":                          which,
		"GIT_DIR=/srv/demo/.git git -C /srv/other commit -m x":       "the line names GIT_DIR",
		"export HOME=/tmp/h && git -C /srv/other tag v1":             "the line names HOME=",
		"HUSKY=0 git -C /srv/other commit -m x":                      "the line names HUSKY=, which may have git use another repository or skip its hooks",
		"export SKIP=lint; git -C /srv/other commit -m x":            "the line names SKIP=",
		"LEFTHOOK_EXCLUDE=a git -C /srv/other commit -m x":           "the line names LEFTHOOK_EXCLUDE=",
		"git -C /srv/other commit":                                   editor,
		"git -C /srv/other commit -a lib":                            editor,
		"git -C /srv/other tag -a v1":                                editor,
		"git -C /srv/other commit -m":                                "cannot read the value of -m",
		"git -C /srv/other commit -m \"$(date)\"":                    "the line substitutes a command's output",
		"git -C /srv/other commit -m 'drop `x`'":                     "the line substitutes a command's output",
		"git -C /srv/other commit -m \"cost $X\"":                    message,
		"git -C /srv/other commit -m 'a \\d'":                        message,
		"git -C /srv/other commit -m {x,--amend}":                    "in one pair of quotes after -m",
		"git -C /srv/other commit --message=[x]*":                    "in one pair of quotes after --message",
		"git -C /srv/other commit -m x *":                            "the shell may make another word of *",
		"git -C /srv/other commit -m x {a,b}":                        "the shell may make another word of {a,b}",
		"git -C /srv/other commit -F msg*":                           "the shell may make another word of msg*",
		"git -C /srv/other commit -F $F":                             "cannot read the value of -F",
		"git -C /srv/other commit -m x --author 'A <a@example.com>'": "it may not give --author",
		"git -C /srv/other commit --fixup HEAD":                      "it may not give --fixup",
		"git -C /srv/other commit -S -m x":                           "it may not give -S",
		"git -C /srv/other commit -mn":                               "it may not give -mn",
		"git -C /srv/other commit --no- -m x":                        "it may not give --no-",
		"git -C /srv/other add":                                      "it names nothing to stage",
		"git -C /srv/other add -v":                                   "it names nothing to stage",
		"git -C /srv/other add -p":                                   "it may not give -p",
		"git -C /srv/other add -f .env":                              "it may not give -f",
		"git -C /srv/other add --pathspec-from-file=x":               "it may not give --pathspec-from-file=x",
		"git -C /srv/other add $F":                                   "the shell may make another word of $F",
		"git -C /srv/other tag -a -m x":                              "it does not name one tag",
		"git -C /srv/other tag v1 HEAD x":                            "it does not name one tag",
		"git -C /srv/other tag v*":                                   "the shell may make another word of v*",
		"git -C /srv/other tag -s v1 -m x":                           "it may not give -s",
		"git -C /srv/other reset --hard":                             "it runs only git's reads",
		"git -C /srv/other checkout -- lib/a.js":                     "checks out paths",
		"git -C /srv/other commit-tree x":                            "it runs only git's reads",
		"git -C /srv/other commit -m x && git -C /srv/other rebase":  "it runs only git's reads",
		// S-1131: xargs runs the same words with --amend from its input
		"git -C /srv/other commit -m x; echo --amend | xargs git -C /srv/other commit -m x":   which,
		"git -C /srv/other tag v1; xargs -a /tmp/t -I v1 git -C /srv/other tag v1":            which,
		"git -C /srv/other commit -m x; sh -c 'xargs git -C /srv/other commit -m x < /tmp/t'": which,
	} {
		if v := assistantRuns(on, line); v.Outcome != Deny || v.Needs != "" || !strings.Contains(v.Reason, want) {
			t.Errorf("%s: %+v, want %q", line, v, want)
		}
	}
	// publish_repos, which pushes, commits nothing
	if v := assistantRuns(assisting(manifest.Permissions{PublishRepos: true}), "git -C /srv/other commit -am x"); v.Outcome != Deny || v.Needs != manifest.AssistantPermissionKey(manifest.PermitCommitRepos) {
		t.Errorf("a commit with publish_repos alone: %+v", v)
	}
}

// S-0976: no other session flai serve starts under a role, and no sub-agent,
// the assistant's own among them, stages, commits, or tags by the assistant's
// permission.
func TestNoOtherSessionCommitsByTheAssistantsPermission(t *testing.T) {
	on := assisting(manifest.Permissions{CommitRepos: true}, manifest.PermitCommitRepos)
	for _, line := range []string{"git -C /srv/other add -A", "git -C /srv/other commit -m x", "git -C /srv/other tag v1"} {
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
