package guard

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
)

// assistantRuns decides on a command line of the assistant's under g.
func assistantRuns(g Guard, line string) Verdict {
	return Decide(g, Call{Role: RoleAssist, Kind: Shell, Command: line})
}

// S-0974: whatever its permissions, the assistant is refused every push that
// forces or deletes a ref, in any form git takes, through a wrapper or a
// script of its own line too; the refusal says which and asks for no
// permission, since none allows it.
func TestTheAssistantNeverForcesAPushOrDeletesARef(t *testing.T) {
	on, off := assisting(manifest.Permissions{PublishRepos: true}), assisting(manifest.Permissions{})
	const forces, deletes = "forces the push", "deletes a branch or a tag on the remote"
	for push, want := range map[string]string{
		"--force origin main":                             forces,
		"-f origin main":                                  forces,
		"-uf origin main":                                 forces,
		"-fu origin main":                                 forces,
		"origin main --force":                             forces,
		"--force-with-lease origin main":                  forces,
		"--force-with-lease=main:abc123 origin main":      forces,
		"--force-if-includes --force-with-lease origin x": forces,
		"--forc origin main":                              forces,
		"--mirror origin":                                 forces,
		"--mir origin":                                    forces,
		"origin +main":                                    forces,
		"origin '+main:main'":                             forces,
		"origin feature +main":                            forces,
		"-- origin +main":                                 forces,
		"-o ci.skip origin +main":                         forces,
		"--delete origin old":                             deletes,
		"--del origin old":                                deletes,
		"-d origin old":                                   deletes,
		"-qd origin old":                                  deletes,
		"--prune origin main":                             deletes,
		"origin :old":                                     deletes,
		"origin main :refs/tags/v1":                       deletes,
		"origin :":                                        deletes,
	} {
		for _, line := range []string{"git -C /srv/other push " + push, "git push " + push, "git -C /srv/demo push " + push, "cd /srv/other && sudo git push " + push, "bash -c \"git -C /srv/other push " + push + "\""} {
			for name, g := range map[string]Guard{"on": on, "off": off} {
				if v := assistantRuns(g, line); v.Outcome != Deny || v.Needs != "" || !strings.Contains(v.Reason, want+", ") && !strings.Contains(v.Reason, want+" ") || !strings.Contains(v.Reason, "no setting allows the assistant that") {
					t.Errorf("%s with publish_repos %s: %+v, want %q", line, name, v, want)
				}
			}
		}
	}
	for _, line := range []string{`git $(echo push) --force`, `git -C /srv/other "$(echo push)" --force origin main`, "echo push | xargs git -C /srv/other", `c=$X; git $c --force`, `p() { git "$@"; }; p push --force origin main`} {
		if v := assistantRuns(on, line); v.Outcome != Deny || !strings.Contains(v.Reason, "the guard cannot tell what git does") {
			t.Errorf("%s: %+v", line, v)
		}
	}
}

// S-0974: git push in this project's main checkout, in a folder of it, or in
// a story's worktree, wherever it stands, is refused with publish_repos on
// or off, naming flai release --pending as the way to the remote, and so is
// a remote named there.
func TestTheAssistantNeverPushesFromThisProject(t *testing.T) {
	on, off := assisting(manifest.Permissions{PublishRepos: true}), assisting(manifest.Permissions{})
	for _, folder := range []string{"/srv/demo", "/srv/demo/", "/srv/demo/flai", "/srv/demo/.flai-cache/worktrees/S-0007", "/srv/other/../demo", "/srv/wt", "/srv/module"} {
		for _, g := range []Guard{on, off} {
			if v := assistantRuns(g, "git -C "+folder+" push origin main"); v.Outcome != Deny || v.Needs != "" || !strings.Contains(v.Reason, "it pushes from this project's main checkout or a story's worktree, and this project reaches its remote only with flai release --pending") {
				t.Errorf("a push in %s: %+v", folder, v)
			}
			if v := assistantRuns(g, "git -C "+folder+" remote add x https://example.com/x.git"); v.Outcome != Deny || v.Needs != "" || !strings.Contains(v.Reason, "it names a remote for this project's own repository") {
				t.Errorf("a remote in %s: %+v", folder, v)
			}
		}
	}
	for _, line := range []string{"git push", "git push origin main", "cd .flai-cache/worktrees/S-0007 && git push origin story/S-0007"} {
		if v := assistantRuns(on, line); v.Outcome != Deny || v.Needs != "" || !strings.Contains(v.Reason, "one with no -C runs in this project, and this project reaches its remote only with flai release --pending") {
			t.Errorf("%s: %+v", line, v)
		}
		setting := manifest.AssistantPermissionKey(manifest.PermitPublishRepos)
		if v := assistantRuns(off, line); v.Outcome != Deny || v.Needs != setting || !strings.Contains(v.Reason, "flai release --pending") {
			t.Errorf("%s while publish_repos is off: %+v", line, v)
		}
	}
	for what, change := range map[string]func(*Guard){
		"where this project is":              func(g *Guard) { g.Root = "" },
		"which repository is this project's": func(g *Guard) { g.Root = "/opt/none" },
	} {
		g := on
		change(&g)
		if v := assistantRuns(g, "git -C /srv/other push origin main"); v.Outcome != Deny || !strings.Contains(v.Reason, "the guard cannot tell "+what) {
			t.Errorf("%s unknown: %+v", what, v)
		}
	}
}

// S-0974: a push or a remote the guard cannot read whole is refused while
// publish_repos is on, saying the form that passes, and so is every other
// command on remotes and a flai release in another form.
func TestTheAssistantsPushesAreReadWhole(t *testing.T) {
	on := assisting(manifest.Permissions{PublishRepos: true})
	for line, want := range map[string]string{
		"cd /srv/other && git push origin main":                              "write it as git -C <folder> push <remote> <refspec>",
		"git -C ../other push origin main":                                   "give the folder's full path",
		"git -C ~/other push origin main":                                    "give the folder's full path",
		"git -C $X push origin main":                                         "give the folder's full path",
		"git -C /srv/* push origin main":                                     "give the folder's full path",
		"git -C /srv/plain push origin main":                                 "git finds no repository at /srv/plain",
		"git -C /srv/other push":                                             "it does not name the remote and what it pushes there",
		"git -C /srv/other push origin":                                      "it does not name the remote and what it pushes there",
		"git -C /srv/other push --tags":                                      "it does not name the remote and what it pushes there",
		"git -C /srv/other push origin $B":                                   "the shell may make another word of $B",
		"git -C /srv/other push origin {a,+b}":                               "the shell may make another word of",
		"git -C /srv/other push origin v1 $(echo +main)":                     "cannot tell which repository this pushes",
		"git -C /srv/other push origin v1 \"`echo +main`\"":                  "cannot tell which repository this pushes",
		"git -C /srv/other push origin [+]main":                              "the shell may make another word of [+]main",
		"git -C /srv/other remote add x https://example.com/x$(date)":        "cannot tell which repository this names a remote for",
		"flai release --pending $(echo --apply)":                             "only under pending-only",
		"git -C /srv/other push --no-verify origin main":                     "it may not give --no-verify",
		"git -C /srv/other push --receive-pack=/tmp/x origin main":           "it may not give --receive-pack=/tmp/x",
		"git -C /srv/other push --repo=/srv/demo main":                       "it may not give --repo=/srv/demo",
		"git -C /srv/other push 'ext::sh -c date' main":                      "cannot tell what git reaches ext::sh -c date with",
		"git -C /srv/other push ~/demo main":                                 "cannot tell what git reaches ~/demo with",
		"git -C /srv/other push /srv/demo main":                              "/srv/demo is in this project",
		"git -C /srv/other push file:///srv/demo/.git main":                  "file:///srv/demo/.git is in this project",
		"git -C /srv/other push ../demo main":                                "../demo is in this project",
		"git -C /srv/other -c remote.origin.mirror=true push origin main":    "cannot tell which repository this pushes",
		"git --git-dir=/srv/demo/.git push origin main":                      "cannot tell which repository this pushes",
		"GIT_DIR=/srv/demo/.git git -C /srv/other push origin main":          "cannot tell which repository this pushes",
		"export GIT_DIR=/srv/demo/.git; git -C /srv/other push origin main":  "cannot tell which repository this pushes",
		"export HOME=/tmp/h && git -C /srv/other push origin main":           "cannot tell which repository this pushes",
		"echo main | xargs git -C /srv/other push origin":                    "cannot tell which repository this pushes",
		"bash -c 'git -C /srv/other push origin main'":                       "cannot tell which repository this pushes",
		"cd /srv/other && git remote add x https://example.com/x":            "write it as git -C <folder> remote add <name> <url>",
		"git -C /srv/other remote add x":                                     "it does not name one remote and its URL",
		"git -C /srv/other remote add --mirror=push x https://example.com/x": "it may not give --mirror=push",
		"git -C /srv/other remote add x /srv/demo":                           "/srv/demo is in this project",
		"git -C /srv/other remote add x ext::date":                           "cannot tell what git reaches ext::date with",
		"git -C /srv/other remote set-url origin https://example.com/x":      "it runs only git's reads",
		"git -C /srv/other remote -v add x https://example.com/x":            "it runs only git's reads",
		"git -C /srv/other stash":                                            "it runs only git's reads",
		"flai release --pending --apply":                                     "only under pending-only",
		"flai release --pending S-0007":                                      "only under pending-only",
		"flai release --pending=false":                                       "only under pending-only",
		"flai --config /tmp/c.json release --pending":                        "only under pending-only",
		"FLAI_STARTED_BY= flai release --pending":                            "only under pending-only",
		"unset FLAI_STARTED_BY; flai release --pending":                      "only under pending-only",
		"env -i flai release --pending":                                      "only under pending-only",
		// S-1131: xargs runs the same words with --force from its input
		"git -C /srv/other push origin main; echo --force | xargs git -C /srv/other push origin main":              "cannot tell which repository this pushes",
		"flai release --pending; echo --apply | xargs flai release --pending":                                      "only under pending-only",
		"git -C /srv/other push origin main; sh -c 'xargs git -C /srv/other push origin main < /tmp/t'":            "cannot tell which repository this pushes",
		"git -C /srv/other push origin main; xargs -a /tmp/t -I origin sh -c 'git -C /srv/other push origin main'": "cannot tell which repository this pushes",
	} {
		if v := assistantRuns(on, line); v.Outcome != Deny || v.Needs != "" || !strings.Contains(v.Reason, want) {
			t.Errorf("%s: %+v, want %q", line, v, want)
		}
	}
}

// S-0974: no other session flai serve starts, and no sub-agent, the
// assistant's own among them, publishes or pushes by the assistant's
// permission.
func TestNoOtherSessionPublishesByTheAssistantsPermission(t *testing.T) {
	on := assisting(manifest.Permissions{PublishRepos: true}, manifest.PermitPublishRepos)
	for _, c := range []Call{{Kind: FlaiTool, Tool: ReleasePublish}, {Kind: Shell, Command: "flai release --pending"}, {Kind: Shell, Command: "git -C /srv/other push origin main"}, {Kind: Shell, Command: "git -C /srv/other remote add x https://example.com/x"}} {
		sub := c
		sub.Role, sub.Subagent, sub.Agent = RoleAssist, true, "general-purpose"
		if v := Decide(on, sub); v.Outcome != Deny {
			t.Errorf("the assistant's sub-agent: %s%s passes", c.Tool, c.Command)
		}
		for _, role := range []string{RolePlan, RoleOrchestrate, RoleAnalyze, RoleCurate} {
			other, c := on, c
			other.Role, c.Role = role, role
			if v := Decide(other, c); v.Outcome != Deny {
				t.Errorf("%s: %s%s passes", role, c.Tool, c.Command)
			}
		}
	}
}

// S-0974: with no GitDir, git says which repository a folder is in: a
// worktree of the project outside its folder is the project's, and a
// repository beside it is not.
func TestGitTellsThisProjectsRepositoryFromAnother(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	top := t.TempDir()
	project, other, worktree := filepath.Join(top, "project"), filepath.Join(top, "other"), filepath.Join(top, "worktree")
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null", "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
		}
	}
	for _, d := range []string{project, other} {
		run("init", "-q", "-b", "main", d)
	}
	run("-C", project, "commit", "-q", "--allow-empty", "-m", "x")
	run("-C", project, "worktree", "add", "-q", worktree)
	if err := os.Symlink(project, filepath.Join(top, "link")); err != nil {
		t.Fatal(err)
	}
	g := assisting(manifest.Permissions{PublishRepos: true})
	g.Root, g.GitDir = project, nil
	if v := assistantRuns(g, "git -C "+other+" push origin main"); v.Outcome != Allow {
		t.Errorf("a push in another repository: %s", v.Reason)
	}
	for _, folder := range []string{project, worktree, filepath.Join(top, "link")} {
		if v := assistantRuns(g, "git -C "+folder+" push origin main"); v.Outcome != Deny || !strings.Contains(v.Reason, "it pushes from this project's main checkout or a story's worktree") {
			t.Errorf("a push in %s: %+v", folder, v)
		}
	}
	if v := assistantRuns(g, "git -C "+top+" push origin main"); v.Outcome != Deny || !strings.Contains(v.Reason, "git finds no repository at "+top) {
		t.Errorf("a push in no repository: %+v", v)
	}
}
