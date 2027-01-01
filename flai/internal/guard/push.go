package guard

import (
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/roles"
)

// The operator's assistant publishes while publish_repos is on, or allowed
// for the message (S-0974, ADR-0383): this project with flai release
// --pending or release_publish, which the push host action still holds, and
// any other repository on the host with git push, its remotes named with git
// remote add. Whatever its permissions, it never forces a push, deletes a
// ref, or runs git push in this project's main checkout or a story's
// worktree. As with a clone (import.go), each passes only in a form the guard
// can read whole, the repository by its full path with git's -C, so that the
// guard follows no cd.

// pushFlags are the flags the assistant may give git push, none of which
// takes a value. Those left out force, delete, skip the repository's own
// checks, or name a program or a second remote.
var pushFlags = map[string]bool{"--all": false, "--atomic": false, "--branches": false, "--dry-run": false, "-n": false, "--follow-tags": false, "--porcelain": false,
	"--progress": false, "--quiet": false, "-q": false, "--set-upstream": false, "-u": false, "--tags": false, "--verbose": false, "-v": false}

// releaseFlags are the flags pending-only allows flai release.
var releaseFlags = map[string]bool{"--dry-run": false, "--json": false, "--pending": false, "--require-pending": false}

// The forms of a push and of a remote's naming the guard reads, as a refusal
// says them.
const (
	pushForm   = "write it as git -C <folder> push <remote> <refspec>, a command of its own, with the folder's full path and no flag but --all, --atomic, --branches, --dry-run, --follow-tags, --porcelain, --progress, --quiet, --set-upstream, --tags, and --verbose"
	remoteForm = "write it as git -C <folder> remote add <name> <url>, a command of its own, with the folder's full path and no flag"
)

// releasesHere says how this project reaches its remote.
const releasesHere = "this project reaches its remote only with flai release --pending, or release_publish, which release what is accepted and push it"

var (
	// gitSettings matches what a line may set to have git read another
	// repository, configuration, or program than its words say.
	gitSettings = regexp.MustCompile(`\b(GIT_\w+|(HOME|XDG_CONFIG_HOME)=)`)
	// flaiSettings matches the variables that tell flai who runs it and on
	// which configuration, by which the push host action holds a release.
	flaiSettings = regexp.MustCompile(`\bFLAI_\w+`)
	// substitutes matches a command or process substitution, whose output
	// the shell puts in the words of the command around it, where the guard's
	// reading of the line leaves nothing to show for it.
	substitutes = regexp.MustCompile("\\$\\(|`|[<>]\\(")
)

// gitWrite says why the role's file refuses git's command cmd, not a read,
// with git the word at i of words, and the setting that would allow it: each
// git command a role file may name (roles.GitGrants) is judged by its entries
// and by what the line itself must be, and every other is refused.
func (h held) gitWrite(es []entry, cmd string, words []string, i int) (why, needs string) {
	_, args := gitSubcommand(words[i+1:])
	call, when := "git "+cmd, roles.CondOutsideProject
	if cmd == "remote" && len(args) > 0 && args[0] == "add" {
		call = roles.GitRemoteAdd
	}
	names := func(named string) bool { return named == call }
	if !slices.Contains(roles.GitGrants, call) || !slices.ContainsFunc(es, func(e entry) bool { return names(e.call.Call) }) {
		return onlyGitReads, ""
	}
	var place string
	switch call {
	case roles.GitClone:
		when, place = roles.CondUnderImportRoot, h.g.clones(words, i)
	case roles.GitPush:
		if why := rewrites(args); why != "" {
			return why, ""
		}
		if place = h.pushes(words); place == inProject {
			return "it pushes from this project's main checkout or a story's worktree, and " + releasesHere + ", whatever the settings", ""
		}
	case roles.GitRemoteAdd:
		if place = h.namesRemote(words); place == inProject {
			return "it names a remote for this project's own repository, and the assistant names one only for another", ""
		}
	case roles.GitAdd, roles.GitCommit, roles.GitTag:
		if why := undoesWork(cmd, words[i+1:len(words)-len(args)-1], args); why != "" {
			return why, ""
		}
		if place = h.commits(cmd, words); place == inProject {
			return commitsInProject(cmd), ""
		}
	case roles.GitFetch, roles.GitLsRemote, roles.GitSwitch, roles.GitCheckout, roles.GitMerge, roles.GitPull:
		if why := losesWork(cmd, args); why != "" {
			return why, ""
		}
		if place = h.updates(cmd, words); place == inProject {
			return updatesInProject(cmd), ""
		}
	}
	return h.placed(es, names, when, place)
}

// rewrites says why git push with args changes what the remote holds other
// than by adding to it, which no setting allows: it forces, or it deletes a
// ref. Git takes an abbreviated flag, so one is read as what it may stand
// for. It is "" for any other push.
func rewrites(args []string) string {
	force := func(w string) string {
		return fmt.Sprintf("%s forces the push, which overwrites what the remote and everyone who pulls from it hold, and no setting allows the assistant that", w)
	}
	drop := func(w string) string {
		return fmt.Sprintf("%s deletes a branch or a tag on the remote, and no setting allows the assistant that", w)
	}
	// short is whether w abbreviates flag to at least n characters
	short := func(w, flag string, n int) bool { return len(w) >= n && strings.HasPrefix(flag, w) }
	operands := false
	for _, w := range args {
		name, _, _ := strings.Cut(w, "=")
		switch {
		case w == "--":
			operands = true
		case operands || !strings.HasPrefix(w, "-"):
			if strings.HasPrefix(w, "+") {
				return force(w)
			}
			if strings.HasPrefix(w, ":") {
				return drop(w)
			}
		case strings.HasPrefix(name, "--force") || short(name, "--force", len("--for")) || short(name, "--mirror", len("--m")):
			return force(w)
		case short(name, "--delete", len("--de")) || short(name, "--prune", len("--pru")):
			return drop(w)
		case !strings.HasPrefix(w, "--"):
			// a cluster of short flags; what follows -o is its value
			flags, _, _ := strings.Cut(w[1:], "o")
			if strings.Contains(flags, "f") {
				return force(w)
			}
			if strings.Contains(flags, "d") {
				return drop(w)
			}
		}
	}
	return ""
}

// inProject is otherRepository's answer for a folder of this project's own
// repository, which gitWrite words for the command.
const inProject = "this project"

// pushes says why the simple command words is not a push outside-project
// allows, inProject for one in this project's own repository, or "" when it
// is one. A push says what it pushes, by a refspec, --tags, or --all, since
// git reads a push that does not from the repository's configuration, where
// a remote's mirror or push may have it force or delete.
func (h held) pushes(words []string) string {
	if !h.alone(words, gitSettings) || len(words) < 4 || words[1] != "-C" || words[3] != "push" {
		return "the guard cannot tell which repository this pushes; one with no -C runs in this project, and " + releasesHere + "; for another repository, " + pushForm
	}
	ops, odd := importOperands(words[4:], pushFlags)
	if odd != "" {
		return odd + "; " + pushForm
	}
	if place := h.g.otherRepository(words[2]); place != "" {
		return place
	}
	all := slices.ContainsFunc(words[4:], func(w string) bool { return w == "--tags" || w == "--all" || w == "--branches" })
	if len(ops) == 0 || len(ops) == 1 && !all {
		return "it does not name the remote and what it pushes there; " + pushForm
	}
	if i := slices.IndexFunc(ops[1:], func(w string) bool { return strings.ContainsAny(w, globs) }); i >= 0 {
		return fmt.Sprintf("the shell may make another word of %s; name each branch or tag", ops[i+1])
	}
	return h.g.remote(words[2], ops[0])
}

// namesRemote says why the simple command words is not a git remote add
// outside-project allows, inProject for one in this project's own repository,
// or "" when it is one.
func (h held) namesRemote(words []string) string {
	if !h.alone(words, gitSettings) || len(words) < 5 || words[1] != "-C" || words[3] != "remote" || words[4] != "add" {
		return "the guard cannot tell which repository this names a remote for; " + remoteForm
	}
	ops, odd := importOperands(words[5:], nil)
	if odd != "" {
		return odd + "; " + remoteForm
	}
	if place := h.g.otherRepository(words[2]); place != "" {
		return place
	}
	if len(ops) != 2 {
		return "it does not name one remote and its URL; " + remoteForm
	}
	return h.g.remote(words[2], ops[1])
}

// releasesPending says whether flai, with the words rest after it, is the
// release pending-only allows: flai release --pending, with no flag but
// releaseFlags, a command of its own on the line, where nothing sets or
// clears one of flai's variables, such as the one by which the push host
// action holds an agent flai started.
func (h held) releasesPending(rest []string) bool {
	if len(rest) == 0 || rest[0] != "release" || !slices.Contains(rest, "--pending") {
		return false
	}
	ops, odd := importOperands(rest[1:], releaseFlags)
	if odd != "" || len(ops) != 0 {
		return false
	}
	return h.alone(append([]string{"flai"}, rest...), flaiSettings) || h.alone(append([]string{"flai.sh"}, rest...), flaiSettings)
}

// alone says whether words are a simple command of the line the role runs,
// its program first, by its name or its path, and not one a wrapper, a
// script, or another program runs, and the line names no variable settings
// matches and substitutes no command's output. Nor is it alone on a line on
// which something else may run the same words as well (again), since what
// runs is then not what the line shows.
func (h held) alone(words []string, settings *regexp.Regexp) bool {
	if len(words) == 0 || settings.MatchString(h.line) || substitutes.MatchString(h.line) {
		return false
	}
	cmds := arguments(h.line)
	return !again(cmds, words) && slices.ContainsFunc(cmds, func(c []string) bool {
		return len(c) > 0 && path.Base(c[0]) == words[0] && slices.Equal(c[1:], words[1:])
	})
}

// feeders are the words that have a program run a command with words the
// line does not show: xargs and parallel add those of their input, or put
// them in place of one, and find those of the files it finds.
var feeders = []string{"xargs", "parallel", "-exec", "-execdir", "-ok", "-okdir"}

// again says whether one of cmds, other than one of words's own program, may
// run words as well (S-1131): it names one of feeders, whatever it runs; it
// gives words to another program, in whole or with more after them, as
// timeout and env do; or a script it gives a shell or eval does either, or
// runs words. flai and flai.sh, which runs it, are one program.
func again(cmds [][]string, words []string) bool {
	name := func(w string) string { return strings.TrimSuffix(path.Base(w), ".sh") }
	runs := func(c []string) bool {
		return len(c) >= len(words) && name(c[0]) == name(words[0]) && slices.Equal(c[1:len(words)], words[1:])
	}
	return slices.ContainsFunc(cmds, func(c []string) bool {
		if len(c) == 0 || name(c[0]) == name(words[0]) {
			return false
		}
		for i, w := range c {
			var script string
			switch base := path.Base(w); {
			case slices.Contains(feeders, base), runs(c[i:]):
				return true
			case slices.Contains(shells, base):
				script, _ = commandScript(c[i+1:])
			case base == "eval":
				script = strings.Join(c[i+1:], " ")
			}
			if script == "" {
				continue
			}
			if given := arguments(script); again(given, words) || slices.ContainsFunc(given, runs) {
				return true
			}
		}
		return false
	})
}

// otherRepository says why the repository at folder is not one the assistant
// may push or commit in: inProject when the folder is this project's main
// checkout or in it, or the repository is the project's, as a worktree's is
// wherever it stands. It is "" for a repository of its own.
func (g Guard) otherRepository(folder string) string {
	why, repository := g.outside(folder)
	if why == "" && !repository {
		return fmt.Sprintf("git finds no repository at %s", folder)
	}
	return why
}

// outside says why folder is not one outside this project, inProject when it
// is this project's, as otherRepository says, and whether git finds a
// repository there.
func (g Guard) outside(folder string) (why string, repository bool) {
	if !filepath.IsAbs(folder) || strings.ContainsAny(folder, expands+globs) {
		return fmt.Sprintf("the guard cannot tell which folder %s is; give the folder's full path", folder), false
	}
	if g.Root == "" {
		return "the guard cannot tell where this project is, and so not that the folder is outside it", false
	}
	if g.within(folder) {
		return inProject, true
	}
	own, err := g.gitDir(g.Root)
	if err != nil {
		return "the guard cannot tell which repository is this project's, and so not that the folder's is another", false
	}
	its, err := g.gitDir(folder)
	switch {
	case err != nil:
		return "", false
	case its == own || inside(own, its):
		return inProject, true
	}
	return "", true
}

// within says whether the absolute path p is this project's root or below it,
// as the words give it or as the file system follows it.
func (g Guard) within(p string) bool {
	root := resolved(filepath.Clean(g.Root))
	return slices.ContainsFunc([]string{resolved(filepath.Clean(p)), resolved(p)}, func(f string) bool { return f == root || inside(root, f) })
}

// remote says why the assistant may not push from the repository at folder to
// remote, a name, a URL, or a path, or give it as a remote's URL: one git
// reads through a helper program, or a path into this project.
func (g Guard) remote(folder, remote string) string {
	if helperURL.MatchString(remote) || strings.ContainsAny(remote, globs) || strings.HasPrefix(remote, "~") {
		return fmt.Sprintf("the guard cannot tell what git reaches %s with; give the remote's name, its URL, or its path", remote)
	}
	p := strings.TrimPrefix(remote, "file://")
	if !filepath.IsAbs(p) {
		p = folder + string(filepath.Separator) + p
	}
	if g.within(p) {
		return fmt.Sprintf("%s is in this project, and %s", remote, releasesHere)
	}
	return ""
}

// gitDir is the folder git keeps the repository at folder in, its worktrees'
// own among them, with its links resolved: GitDir's, or, while it is nil,
// what git says.
func (g Guard) gitDir(folder string) (string, error) {
	read := g.GitDir
	if read == nil {
		read = commonGitDir
	}
	dir, err := read(folder)
	if err != nil {
		return "", err
	}
	return resolved(filepath.Clean(dir)), nil
}

// commonGitDir is the git folder the checkout at folder shares with its
// repository's other worktrees, as git names it.
func commonGitDir(folder string) (string, error) {
	out, err := execx.System{}.Run(folder, "git", "rev-parse", "--path-format=absolute", "--git-common-dir")
	return strings.TrimSpace(out), err
}

// placed says why the role's file refuses a command that names matches, and
// the setting that would allow it; both "" when an entry under the condition
// when names it, its setting is on, and place, why the command itself is not
// one the condition allows, is "". A line that substitutes a command's output
// is one the guard cannot read whole, so it allows none. With the setting off
// and the place wrong too, it says both.
func (h held) placed(es []entry, names func(string) bool, when, place string) (why, needs string) {
	if place == "" && substitutes.MatchString(h.line) {
		place = "the line substitutes a command's output, which may make other words of it than the guard reads; write each word out"
	}
	why, needs = h.judge(es, names, func(e roles.Call, _ string, _ manifest.Permissions) bool { return e.When == when })
	switch {
	case place == "":
	case why == "":
		return place, ""
	case needs != "":
		return why + ", and " + place, needs
	}
	return why, needs
}
