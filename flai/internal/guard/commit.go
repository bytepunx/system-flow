package guard

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// The operator's assistant stages, commits, and tags in another repository
// on the host while commit_repos is on, or allowed for the message (S-0976,
// ADR-0386), so that it can fix a package a story waits on. Whatever its
// permissions, it commits and tags nothing in this project, whose story
// agents commit their own work, amends no commit, skips no hook, and moves
// or deletes no tag. As with a push (push.go), each passes only in a form
// the guard can read whole, the repository by its full path with git's -C.

// addFlags, commitFlags, and tagFlags are the flags the assistant may give
// git add, git commit, and git tag, each true for one that takes a value.
// Those left out ask at the terminal, read more of the command from a file,
// sign with the operator's key, commit as somebody else, or stage a file the
// repository ignores, which may hold a secret.
var (
	addFlags = map[string]bool{"--all": false, "-A": false, "--dry-run": false, "-n": false, "--intent-to-add": false, "-N": false, "--update": false, "-u": false, "--verbose": false, "-v": false}

	commitFlags = map[string]bool{"--all": false, "-a": false, "--allow-empty": false, "--dry-run": false, "--file": true, "-F": true, "--message": true, "-m": true, "-am": true, "-qm": true,
		"--quiet": false, "-q": false, "--signoff": false, "-s": false, "--trailer": true, "--verbose": false, "-v": false}

	tagFlags = map[string]bool{"--annotate": false, "-a": false, "--file": true, "-F": true, "--message": true, "-m": true, "-am": true}
)

// messageFlags are those of commitFlags and tagFlags whose value is the
// message itself.
var messageFlags = []string{"--message", "-m", "-am", "-qm"}

// The forms of a commit, what it stages, and a tag the guard reads, as a
// refusal says them.
const (
	addForm    = "write it as git -C <folder> add <path>, a command of its own, with the folder's full path and no flag but --all, --dry-run, --intent-to-add, --update, and --verbose"
	commitForm = "write it as git -C <folder> commit -m <message>, a command of its own, with the folder's full path and no flag but --all, --allow-empty, --dry-run, --file, --message, --quiet, --signoff, --trailer, --verbose, -am, and -qm"
	tagForm    = "write it as git -C <folder> tag <name>, a command of its own, with the folder's full path and no flag but --annotate, --file, --message, and -am"
)

// commitsHere says how this project is committed and tagged.
const commitsHere = "this project's commits and tags are its stories' agents' and flai's to make"

// commitSettings matches what gitSettings does, and the variables that tell
// the common hook managers, husky, lefthook, pre-commit, overcommit, and
// simple-git-hooks, to skip a hook.
var commitSettings = regexp.MustCompile(gitSettings.String() + `|\b(HUSKY|LEFTHOOK|OVERCOMMIT|PRE_COMMIT|SKIP)\w*\+?=`)

// undoing is a flag of a git command no setting allows the assistant:
// its name, the shortest abbreviation of it the guard reads as it, its short
// letter, "" for none, and what it does.
type undoing struct {
	flag   string
	least  int
	letter string
	does   string
}

// undoings are the flags of one git command no setting allows. takes are the
// command's long flags that take the next word as their value, and values the
// short ones, whose value is the rest of the word or the next one; what
// follows one of optional in a cluster is its value too, but never the next
// word.
type undoings struct {
	flags            []undoing
	takes            []string
	values, optional string
}

// undoes are the flags no setting allows a commit or a tag; updateUndoes
// (update.go) are those of the commands that bring a clone up to date.
var undoes = map[string]undoings{
	"commit": {
		flags: []undoing{
			{"--amend", len("--am"), "", "rewrites the last commit, which others may hold already"},
			{"--no-verify", len("--no-v"), "n", "skips the repository's hooks, which check what it commits"},
		},
		takes:  []string{"--author", "--cleanup", "--date", "--file", "--fixup", "--message", "--pathspec-from-file", "--reedit-message", "--reuse-message", "--squash", "--template", "--trailer"},
		values: "mFCct", optional: "uS",
	},
	"tag": {
		flags: []undoing{
			{"--force", len("--fo"), "f", "moves a tag, which others may hold already"},
			{"--delete", len("--d"), "d", "deletes a tag, which others may hold already"},
		},
		takes:  []string{"--cleanup", "--file", "--format", "--local-user", "--message", "--sort", "--trailer"},
		values: "mFu", optional: "n",
	},
}

// undoesWork says why git's command cmd, a commit, a tag, or what a commit
// stages, is one no setting allows: own, git's own flags before it, put the
// repository's hooks aside, or args, the words after it, amend a commit, skip
// its hooks, or move or delete a tag. Git takes an abbreviated flag and a
// cluster of short ones, so each is read as what it may stand for. It is ""
// for any other.
func undoesWork(cmd string, own, args []string) string {
	for _, w := range own {
		if strings.Contains(strings.ToLower(w), "core.hookspath") {
			return neverAllowed(w, "skips the repository's hooks, which check what it commits")
		}
	}
	return undone(undoes[cmd], args)
}

// neverAllowed says that the word w does what no setting allows the assistant.
func neverAllowed(w, does string) string {
	return fmt.Sprintf("%s %s, and no setting allows the assistant that", w, does)
}

// undone says why args, the words after a git command whose flags no setting
// allows are its, give one of them, read in git's abbreviations and clusters
// of short flags, up to a --; "" when they give none.
func undone(its undoings, args []string) string {
	for i := 0; i < len(args); i++ {
		w := args[i]
		if w == "--" {
			break
		}
		if strings.HasPrefix(w, "--") {
			name, _, _ := strings.Cut(w, "=")
			for _, f := range its.flags {
				if len(name) >= f.least && strings.HasPrefix(f.flag, name) {
					return neverAllowed(w, f.does)
				}
			}
			if slices.Contains(its.takes, w) {
				i++
			}
			continue
		}
		if !strings.HasPrefix(w, "-") {
			continue
		}
		letters := w[1:]
		if at := strings.IndexAny(letters, its.values+its.optional); at >= 0 {
			if at == len(letters)-1 && strings.Contains(its.values, letters[at:]) {
				i++
			}
			letters = letters[:at]
		}
		for _, f := range its.flags {
			if f.letter != "" && strings.Contains(letters, f.letter) {
				return neverAllowed(w, f.does)
			}
		}
	}
	return ""
}

// commits says why the simple command words, git's command cmd, is not an
// add, a commit, or a tag outside-project allows, inProject for one in this
// project's own repository, or "" when it is one.
func (h held) commits(cmd string, words []string) string {
	flags, form := addFlags, addForm
	switch cmd {
	case "commit":
		flags, form = commitFlags, commitForm
	case "tag":
		flags, form = tagFlags, tagForm
	}
	if set := commitSettings.FindString(h.line); set != "" {
		return fmt.Sprintf("the line names %s, which may have git use another repository or skip its hooks; leave it out, from the message too", set)
	}
	if substitutes.MatchString(h.line) {
		return "the line substitutes a command's output, or a message holds a backtick or $(; write each word out, and the message without them, one -m for each of its paragraphs"
	}
	if !h.alone(words, commitSettings) || len(words) < 4 || words[1] != "-C" || words[3] != cmd {
		return "the guard cannot tell which repository this is for; git " + cmd + " with no -C runs in this project, and " + commitsHere + "; for another repository, " + form
	}
	if place := h.g.otherRepository(words[2]); place != "" {
		return place
	}
	args := words[4:]
	if cmd != "add" {
		var odd string
		if args, odd = h.messaged(args); odd != "" {
			return odd
		}
		if i := slices.IndexFunc(args, func(w string) bool { return strings.ContainsAny(w, globs) }); i >= 0 {
			return fmt.Sprintf("the shell may make another word of %s; write it out", args[i])
		}
	}
	ops, odd := importOperands(args, flags)
	if odd != "" {
		return odd + "; " + form
	}
	gives := func(flags ...string) bool {
		return slices.ContainsFunc(args, func(w string) bool {
			name, _, _ := strings.Cut(w, "=")
			return slices.Contains(flags, name)
		})
	}
	const editor = "it gives no message, so git opens an editor, which nobody in this turn can close; give one with -m"
	message := gives(append([]string{"-F", "--file"}, messageFlags...)...)
	switch {
	case cmd == "add" && len(ops) == 0 && !gives("-A", "--all", "-u", "--update"):
		return "it names nothing to stage; " + form
	case cmd == "commit" && !message && !gives("--dry-run"):
		return editor
	case cmd == "tag" && (len(ops) == 0 || len(ops) > 2):
		return "it does not name one tag, and at most the commit it stands for; " + form
	case cmd == "tag" && !message && gives("-a", "--annotate"):
		return editor
	}
	return ""
}

// messaged is args, the words after git commit or git tag, with each message
// made a plain word, and why one cannot be read, "" when all can. A message
// is prose, which may hold a [, a ?, or a { the shell reads as its own when
// it is not quoted, so one that does passes only when it stands in quotes
// after its flag; one that holds a $, a backtick, or a backslash passes in
// no form, since the guard cannot tell what the shell makes of it.
func (h held) messaged(args []string) (read []string, odd string) {
	read = slices.Clone(args)
	for i := 0; i < len(read) && read[i] != "--"; i++ {
		flag, text, valued := strings.Cut(read[i], "=")
		if !slices.Contains(messageFlags, flag) {
			continue
		}
		before := flag + "="
		if !valued {
			if i+1 == len(read) {
				break // importOperands says it has no value
			}
			text, before = read[i+1], flag+" "
		}
		if strings.ContainsAny(text, "$`\\") {
			return nil, "the guard cannot read the message; write it without a $, a backtick, or a backslash"
		}
		if strings.ContainsAny(text, expands+globs) && !strings.Contains(h.line, before+`"`+text+`"`) && !strings.Contains(h.line, before+"'"+text+"'") {
			return nil, "the shell may make other words of the message; give it whole in one pair of quotes after " + flag
		}
		if valued {
			read[i] = flag + "=message"
			continue
		}
		i++
		read[i] = "message"
	}
	return read, ""
}

// commitsInProject says why the assistant runs git's command cmd, an add, a
// commit, or a tag, in no checkout of this project's, whatever its settings.
func commitsInProject(cmd string) string {
	does := map[string]string{"add": "stages changes", "commit": "commits", "tag": "makes a tag"}[cmd]
	return "it " + does + " in this project's main checkout or a story's worktree, and " + commitsHere + ", whatever the settings"
}
