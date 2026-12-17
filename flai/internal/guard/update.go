package guard

import (
	"fmt"
	"slices"
	"strings"
)

// The operator's assistant brings another repository's clone up to date on
// the host while commit_repos is on, or allowed for the message (S-0981,
// ADR-0388), so that a fix it commits there lands on the branch the package
// releases from, at its newest commit: git fetch and git ls-remote, git
// switch, git checkout of a new or detached branch, and a fast-forward git
// merge or git pull. Whatever its permissions, it runs none of them in this
// project's main checkout or a story's worktree, whose branches flai moves,
// and none that forces, prunes, throws away or merges local changes, resets
// a branch, checks out paths, or merges other than by a fast-forward. As
// with a commit (commit.go), each passes only in a form the guard can read
// whole, the repository by its full path with git's -C.

// updateFlags are the flags the assistant may give each command, each true
// for one that takes a value. Those left out force, prune, throw away or
// merge local changes, merge other than by a fast-forward, name a program,
// or reach further than the clone, as into its submodules.
var updateFlags = map[string]map[string]bool{
	"fetch":     {"--all": false, "--tags": false, "--no-tags": false, "--dry-run": false, "--quiet": false, "--verbose": false, "--progress": false},
	"ls-remote": {"--branches": false, "--heads": false, "--tags": false, "--refs": false, "--symref": false, "--quiet": false},
	"switch":    {"--create": true, "-c": true, "--detach": false, "--track": false, "--no-track": false, "--guess": false, "--no-guess": false, "--quiet": false, "--progress": false},
	"checkout":  {"-b": true, "--detach": false, "--track": false, "--no-track": false, "--quiet": false, "--progress": false},
	"merge":     {"--ff-only": false, "--quiet": false, "--verbose": false, "--progress": false, "--stat": false, "--no-stat": false},
	"pull":      {"--ff-only": false, "--tags": false, "--no-tags": false, "--quiet": false, "--verbose": false, "--progress": false},
}

// updateForms are the forms of each command the guard reads, as a refusal
// says them.
var updateForms = map[string]string{
	"fetch":     "write it as git -C <folder> fetch <remote> [<refspec>...], or git -C <folder> fetch --all, a command of its own, with the folder's full path, refspecs with no + and no :, and no flag but --all, --tags, --no-tags, --dry-run, --quiet, --verbose, and --progress",
	"ls-remote": "write it as git -C <folder> ls-remote <remote> [<pattern>...], a command of its own, with the folder's full path and no flag but --branches, --heads, --tags, --refs, --symref, and --quiet",
	"switch":    "write it as git -C <folder> switch <branch>, git -C <folder> switch --detach <commit>, or git -C <folder> switch -c <new> [<start>], a command of its own, with the folder's full path and no flag but --create, -c, --detach, --track, --no-track, --guess, --no-guess, --quiet, and --progress",
	"checkout":  "write it as git -C <folder> checkout -b <new> [<start>], or git -C <folder> checkout --detach <commit>, a command of its own, with the folder's full path and no flag but -b, --detach, --track, --no-track, --quiet, and --progress; for a branch there is, git -C <folder> switch <branch>",
	"merge":     "write it as git -C <folder> merge --ff-only <commit>, a command of its own, with the folder's full path and no flag but --ff-only, --quiet, --verbose, --progress, --stat, and --no-stat",
	"pull":      "write it as git -C <folder> pull --ff-only [<remote> [<branch>]], a command of its own, with the folder's full path, a branch with no + and no :, and no flag but --ff-only, --tags, --no-tags, --quiet, --verbose, and --progress",
}

// movesHere says how this project's checkouts are moved.
const movesHere = "this project's checkouts are flai's to move, with flai stream sync and an acceptance"

// What each command's flags that no setting allows do, as a refusal says it.
const (
	forcesFetch     = "forces the fetch, which moves a remote-tracking ref off commits it held"
	prunesRefs      = "prunes refs the remote no longer has"
	runsProgram     = "has git run a program of the caller's choosing for the remote"
	discardsChanges = "throws away the clone's local changes"
	mergesChanges   = "merges the clone's local changes into what it checks out"
	resetsBranch    = "resets a branch, which may hold commits of its own"
	makesOrphan     = "makes a branch with none of the clone's history"
	checksOutPaths  = "checks out paths, which throws away their changes"
	notFastForward  = "merges other than by a fast-forward, which makes a commit nobody asked for"
	rebasesCommits  = "rebases the clone's own commits, which rewrites them"
	abortsMerge     = "throws away a merge in progress"
	quitsMerge      = "leaves a merge in progress half done"
	continuesMerge  = "makes the commit of a merge in progress"
)

// programUndoings are the flags no setting allows a command that reaches a
// remote, fetchUndoings those of a fetch, and fastForwardUndoings those of a
// merge that keep it from being a fast-forward; a pull takes the last two.
var (
	programUndoings = []undoing{
		{"--upload-pack", len("--upl"), "", runsProgram},
		{"--exec", len("--ex"), "", runsProgram},
	}

	fetchUndoings = slices.Concat([]undoing{
		{"--force", len("--fo"), "f", forcesFetch},
		{"--prune", len("--pru"), "p", prunesRefs},
		{"--prune-tags", len("--prune-"), "P", prunesRefs},
	}, programUndoings)

	fastForwardUndoings = []undoing{
		{"--no-ff", len("--no-f"), "", notFastForward},
		{"--ff", len("--ff"), "", notFastForward},
		{"--squash", len("--sq"), "", notFastForward},
		{"--strategy", len("--str"), "s", notFastForward},
		{"--strategy-option", len("--strategy-"), "X", notFastForward},
	}
)

// updateUndoes are the flags no setting allows the commands that bring a
// clone up to date, by git's command, as undoes are a commit's and a tag's. A
// short flag left out of values is read, in a cluster, as one that takes no
// value, so that a letter after it is read as a flag rather than its value:
// the guard refuses more than git would rather than less.
var updateUndoes = map[string]undoings{
	"fetch": {
		flags:  fetchUndoings,
		takes:  []string{"--depth", "--deepen", "--jobs", "--negotiation-tip", "--refmap", "--server-option", "--shallow-exclude", "--shallow-since"},
		values: "jo",
	},
	"ls-remote": {
		flags:  programUndoings,
		takes:  []string{"--server-option", "--sort"},
		values: "o",
	},
	"switch": {
		flags: []undoing{
			{"--force", len("--fo"), "f", discardsChanges},
			{"--discard-changes", len("--di"), "", discardsChanges},
			{"--merge", len("--m"), "m", mergesChanges},
			{"--conflict", len("--co"), "", mergesChanges},
			{"--force-create", len("--force-"), "C", resetsBranch},
			{"--orphan", len("--or"), "", makesOrphan},
		},
		takes:  []string{"--create"},
		values: "c",
	},
	"checkout": {
		flags: []undoing{
			{"--force", len("--f"), "f", discardsChanges},
			{"--merge", len("--m"), "m", mergesChanges},
			{"--conflict", len("--c"), "", mergesChanges},
			{"-B", len("-B"), "B", resetsBranch},
			{"--orphan", len("--or"), "", makesOrphan},
			{"--patch", len("--pa"), "p", checksOutPaths},
			{"--pathspec-from-file", len("--path"), "", checksOutPaths},
			{"--ours", len("--ou"), "2", checksOutPaths},
			{"--theirs", len("--th"), "3", checksOutPaths},
		},
		values: "b",
	},
	"merge": {
		flags: slices.Concat(fastForwardUndoings, []undoing{
			{"--abort", len("--ab"), "", abortsMerge},
			{"--quit", len("--qui"), "", quitsMerge},
			{"--continue", len("--con"), "", continuesMerge},
		}),
		takes:  []string{"--cleanup", "--file", "--into-name", "--message"},
		values: "mF",
	},
	"pull": {
		flags:  slices.Concat([]undoing{{"--rebase", len("--reb"), "r", rebasesCommits}}, fetchUndoings, fastForwardUndoings),
		takes:  []string{"--depth", "--deepen", "--jobs", "--negotiation-tip", "--server-option", "--shallow-exclude", "--shallow-since"},
		values: "o",
	},
}

// losesWork says why git's command cmd, which brings a clone up to date, is
// one no setting allows: args, the words after it, force or prune a fetch,
// name a program for the remote, throw away or merge local changes, reset a
// branch, check out paths, or merge other than by a fast-forward. Git takes
// an abbreviated flag and a cluster of short ones, so each is read as what it
// may stand for, and a word that is not a flag's as a refspec. It is "" for
// any other.
func losesWork(cmd string, args []string) string {
	if why := undone(updateUndoes[cmd], args); why != "" {
		return why
	}
	operands := false
	for _, w := range args {
		switch {
		case w == "--" && (cmd == "switch" || cmd == "checkout"):
			return neverAllowed(w, checksOutPaths)
		case w == "--":
			operands = true
		case (cmd == "fetch" || cmd == "pull") && (operands || !strings.HasPrefix(w, "-")) && strings.HasPrefix(w, "+"):
			return neverAllowed(w, forcesFetch)
		}
	}
	return ""
}

// updates says why the simple command words, git's command cmd, is not a
// fetch, an ls-remote, a switch, a checkout, a merge, or a pull
// outside-project allows, inProject for one in this project's own
// repository, or "" when it is one.
func (h held) updates(cmd string, words []string) string {
	form := updateForms[cmd]
	if !h.alone(words, gitSettings) || len(words) < 4 || words[1] != "-C" || words[3] != cmd {
		return "the guard cannot tell which repository this is for; git " + cmd + " with no -C runs in this project, and " + movesHere + "; for another repository, " + form
	}
	if place := h.g.otherRepository(words[2]); place != "" {
		return place
	}
	args := words[4:]
	ops, odd := importOperands(args, updateFlags[cmd])
	if odd != "" {
		return odd + "; " + form
	}
	if i := slices.IndexFunc(ops, func(w string) bool { return strings.ContainsAny(w, globs) }); i >= 0 {
		return fmt.Sprintf("the shell may make another word of %s; write it out", ops[i])
	}
	gives := func(flags ...string) bool {
		return slices.ContainsFunc(args, func(w string) bool { return slices.Contains(flags, w) })
	}
	switch cmd {
	case "fetch":
		switch {
		case gives("--all") && len(ops) > 0:
			return "it fetches --all and names a remote too; " + form
		case !gives("--all") && len(ops) == 0:
			return "it names no remote; " + form
		case len(ops) > 0:
			return fetched(ops[0], ops[1:], form)
		}
	case "ls-remote":
		if len(ops) == 0 {
			return "it names no remote; " + form
		}
		return reachable(ops[0])
	case "switch":
		creates, detaches := gives("-c", "--create") || slices.ContainsFunc(args, func(w string) bool { return strings.HasPrefix(w, "--create=") }), gives("--detach")
		switch {
		case creates && detaches:
			return "it both makes a branch and detaches; " + form
		case creates && len(ops) > 1, !creates && len(ops) != 1:
			return "it does not name one branch, or a new one and where it starts; " + form
		}
	case "checkout":
		creates, detaches := gives("-b"), gives("--detach")
		switch {
		case !creates && !detaches && len(ops) == 1:
			return fmt.Sprintf("git checkout %s checks out a file of that name when no branch has it, which throws away the file's changes; write it as git -C <folder> switch %s, which never reads a name as a path", ops[0], ops[0])
		case !creates && !detaches:
			return "it makes no branch and does not detach; " + form
		case creates && detaches:
			return "it both makes a branch and detaches; " + form
		case creates && len(ops) > 1, detaches && len(ops) != 1:
			return "it does not name a new branch and where it starts, or the commit it detaches at; " + form
		}
	case "merge":
		switch {
		case !gives("--ff-only"):
			return "it does not give --ff-only, so git may make a merge commit nobody asked for; " + form
		case len(ops) != 1:
			return "it does not name one commit; " + form
		}
	case "pull":
		switch {
		case !gives("--ff-only"):
			return "it does not give --ff-only, so git may make a merge commit nobody asked for, or rebase as the clone's configuration says; " + form
		case len(ops) > 2:
			return "it names more than a remote and a branch; " + form
		case len(ops) > 0:
			return fetched(ops[0], ops[1:], form)
		}
	}
	return ""
}

// fetched says why a fetch or a pull from remote of refspecs is not one the
// assistant may run, or "" when it is: the remote is one the guard cannot
// read, or a refspec names where it goes, which may be one of the clone's own
// branches.
func fetched(remote string, refspecs []string, form string) string {
	if why := reachable(remote); why != "" {
		return why
	}
	if i := slices.IndexFunc(refspecs, func(r string) bool { return strings.Contains(r, ":") }); i >= 0 {
		return fmt.Sprintf("%s names where it fetches to, which may be one of the clone's own branches; name only what it fetches, which goes to the remote-tracking refs; %s", refspecs[i], form)
	}
	return ""
}

// reachable says why the assistant may not fetch from, or list, remote, a
// name, a URL, or a path, or "" when it may: one git reads through a helper
// program, or one the shell or git may read as more than its words. A path
// into this project passes, unlike a push's (Guard.remote): a fetch only
// reads there, and git runs none of the project's hooks and moves none of
// its refs to answer one.
func reachable(remote string) string {
	if helperURL.MatchString(remote) || strings.ContainsAny(remote, globs) || strings.HasPrefix(remote, "~") || strings.HasPrefix(remote, "-") {
		return fmt.Sprintf("the guard cannot tell what git reaches %s with; give the remote's name, its URL, or its path", remote)
	}
	return ""
}

// updatesInProject says why the assistant runs git's command cmd, one that
// brings a clone up to date, in no checkout of this project's, whatever its
// settings.
func updatesInProject(cmd string) string {
	does := map[string]string{"fetch": "fetches", "ls-remote": "lists a remote's refs", "switch": "switches branch", "checkout": "checks out a branch", "merge": "merges", "pull": "pulls"}[cmd]
	return "it " + does + " in this project's main checkout or a story's worktree, and " + movesHere + ", whatever the settings"
}
